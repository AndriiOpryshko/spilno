package app

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// maxFileNameLen is the width of files.original_name.
const maxFileNameLen = 255

// CaseService serves справи and the document versions in them; every call runs on the transaction in ctx.
type CaseService struct {
	repo      ports.CaseRepository
	documents ports.DocumentRepository
	roster    ports.RosterWriter
	files     ports.FilesResolver // nil until the storage is wired
	hold      ports.StorageHold
	history   *HistoryService
	now       func() time.Time
}

func NewCaseService(repo ports.CaseRepository, documents ports.DocumentRepository, roster ports.RosterWriter, history *HistoryService) *CaseService {
	return &CaseService{repo: repo, documents: documents, roster: roster, history: history, now: time.Now}
}

// SetFiles wires the storage; call it before serving.
func (s *CaseService) SetFiles(files ports.FilesResolver) { s.files = files }

// SetHold wires the lock on the storage connection; call it before serving.
func (s *CaseService) SetHold(hold ports.StorageHold) { s.hold = hold }

// CasePage is one slice of the newest-first справи listing.
type CasePage struct {
	Items []ports.CaseRecord
	// NextCursor resumes the listing after Items; empty on the last page.
	NextCursor string
}

// CaseWithDocuments is a справа, all its document versions and the protocols started from it.
type CaseWithDocuments struct {
	ports.CaseRecord
	Documents []ports.CaseDocumentRecord
	Protocols []uuid.UUID // started from the справа, newest first
}

// Create opens a справа for the signed-in член правління. A bad title is *domain.ValidationError.
func (s *CaseService) Create(ctx context.Context, association uuid.UUID, title string) (ports.CaseRecord, error) {
	if err := domain.ValidateCaseTitle(title); err != nil {
		return ports.CaseRecord{}, err
	}
	by, err := s.member(ctx, association)
	if err != nil {
		return ports.CaseRecord{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ports.CaseRecord{}, fmt.Errorf("case id: %w", err)
	}
	return s.repo.Create(ctx, association, id, title, by)
}

// List returns up to limit справи after cursor, newest first, like the meeting listing.
func (s *CaseService) List(ctx context.Context, association uuid.UUID, limit int, cursor string) (CasePage, error) {
	switch {
	case limit <= 0:
		limit = DefaultPageSize
	case limit > MaxPageSize:
		limit = MaxPageSize
	}
	var after *ports.MeetingKey
	if cursor != "" {
		key, err := decodeCursor(cursor)
		if err != nil {
			return CasePage{}, err
		}
		after = &key
	}
	// One extra row tells whether another page follows.
	items, err := s.repo.List(ctx, association, after, limit+1)
	if err != nil {
		return CasePage{}, err
	}
	page := CasePage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = encodeCursor(ports.MeetingKey{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}

// Get returns the справа with its documents, or domain.ErrCaseNotFound.
func (s *CaseService) Get(ctx context.Context, association, id uuid.UUID) (CaseWithDocuments, error) {
	c, ok, err := s.repo.Get(ctx, association, id)
	if err != nil {
		return CaseWithDocuments{}, err
	}
	if !ok {
		return CaseWithDocuments{}, domain.ErrCaseNotFound
	}
	docs, err := s.repo.Documents(ctx, association, id)
	if err != nil {
		return CaseWithDocuments{}, err
	}
	protocols, err := s.repo.Protocols(ctx, association, id)
	if err != nil {
		return CaseWithDocuments{}, err
	}
	return CaseWithDocuments{CaseRecord: c, Documents: docs, Protocols: protocols}, nil
}

// Upload is a document as the caller sent it.
type Upload struct {
	Name              string
	Data              []byte
	PreviousVersionID *uuid.UUID
	DocumentDate      *time.Time
}

// AddDocument stores the upload as a new version in the справа, after the storage took the bytes.
// An unknown справа is domain.ErrCaseNotFound, a previous version outside the справа
// domain.ErrPreviousVersionInvalid, a replaced one *domain.DomainError{Code: document_superseded}, a file over the limit or not PDF/JPEG/PNG by content
// *domain.CodedFieldsError{Code: file_invalid}, an unwired or unreachable storage
// *domain.DomainError{Code: storage_unavailable}. Everything is checked before the upload, so a refusal
// leaves nothing in the storage.
func (s *CaseService) AddDocument(ctx context.Context, association, caseID uuid.UUID, up Upload) (ports.CaseDocumentRecord, error) {
	var (
		by        uuid.UUID
		mediaType string
		store     ports.Files
		folder    []ports.Folder
		account   string
	)
	err := db.InScope(ctx, func(ctx context.Context) error {
		var err error
		if account, err = holdWritable(ctx, s.hold, association); err != nil {
			return err
		}
		if by, err = s.member(ctx, association); err != nil {
			return err
		}
		c, ok, err := s.repo.Get(ctx, association, caseID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrCaseNotFound
		}
		folder = caseFolder(c)
		if up.PreviousVersionID != nil {
			ok, err := s.repo.HasDocument(ctx, association, caseID, *up.PreviousVersionID)
			if err != nil {
				return err
			}
			if !ok {
				return domain.ErrPreviousVersionInvalid
			}
			if err := notSuperseded(ctx, s.documents, association, *up.PreviousVersionID); err != nil {
				return err
			}
		}
		if mediaType, err = checkUpload(up); err != nil {
			return err
		}
		store, err = resolveFiles(ctx, s.files, association)
		return err
	})
	if err != nil {
		return ports.CaseDocumentRecord{}, err
	}
	stored, err := store.Upload(ctx, folder, up.Name, mediaType, bytes.NewReader(up.Data))
	if errors.Is(err, ports.ErrChecksumMismatch) {
		return ports.CaseDocumentRecord{}, &domain.DomainError{Code: domain.CodeStorageUnavailable}
	}
	if err != nil {
		return ports.CaseDocumentRecord{}, err
	}
	doc, err := s.recordDocument(ctx, association, account, caseID, by, mediaType, stored, up)
	if err != nil {
		removeOrphan(ctx, store, stored.ID, err)
		return ports.CaseDocumentRecord{}, err
	}
	return doc, nil
}

// Delete removes the справа with its documents and then moves its files to the storage's trash. An unknown справа
// is domain.ErrCaseNotFound, one a protocol was started from *domain.DomainError{Code: case_in_use}. The storage
// comes last and best effort: a failure there leaves files behind, never a справа without them.
func (s *CaseService) Delete(ctx context.Context, association, id uuid.UUID) error {
	var (
		stored []string
		folder []ports.Folder
	)
	err := db.InScope(ctx, func(ctx context.Context) error {
		_, moving, err := holdStorage(ctx, s.hold, association)
		if err != nil {
			return err
		}
		c, ok, err := s.repo.Get(ctx, association, id)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrCaseNotFound
		}
		folder = caseFolder(c)
		stored, err = s.repo.Delete(ctx, association, id, s.history.Forget(association))
		if err == nil && moving && len(stored) > 0 {
			err = &domain.DomainError{Code: domain.CodeStorageMoving} // rolls the deletion back
		}
		return err
	})
	if err != nil {
		if errors.Is(err, db.ErrCommitUnknown) {
			slog.ErrorContext(ctx, "keep the files of a case: its deletion may be committed", "case_id", id, "storage_file_ids", stored)
		}
		return err
	}
	if err := trashStored(ctx, s.files, association, folder, stored); err != nil {
		slog.ErrorContext(ctx, "trash the files of a deleted case failed", "case_id", id, "storage_file_ids", stored, "error", err)
	}
	return nil
}

// trashStored moves the folder and the files of committed deletions to the storage's trash.
func trashStored(ctx context.Context, files ports.FilesResolver, association uuid.UUID, folder []ports.Folder, stored []string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storageCleanupTimeout)
	defer cancel()
	return trashWithin(ctx, files, association, folder, stored)
}

// trashWithin is trashStored under the caller's deadline.
func trashWithin(ctx context.Context, files ports.FilesResolver, association uuid.UUID, folder []ports.Folder, stored []string) error {
	var store ports.Files
	err := db.InScope(ctx, func(ctx context.Context) (err error) {
		store, err = resolveFiles(ctx, files, association)
		return err
	})
	if err != nil {
		if len(stored) == 0 {
			return nil // no storage and no files: nothing to clean
		}
		return err
	}
	// With no files too: an upload that failed leaves its folder.
	return store.TrashFolder(ctx, folder, stored)
}

// caseFolder is where the documents of the справа live, named for a person who looks at the storage itself.
func caseFolder(c ports.CaseRecord) []ports.Folder {
	return []ports.Folder{
		{Key: "cases", Name: "Справи"},
		{Key: "case:" + c.ID.String(), Name: kyivday.Today(c.CreatedAt).Format(time.DateOnly) + " " + c.Title},
	}
}

// recordDocument writes the files row, the document row and the copied card in one transaction.
func (s *CaseService) recordDocument(ctx context.Context, association uuid.UUID, account string, caseID, by uuid.UUID, mediaType string, stored ports.StoredFile, up Upload) (doc ports.CaseDocumentRecord, err error) {
	d := newDocument(&caseID, by, mediaType, stored, up)
	err = db.InScope(ctx, func(ctx context.Context) (e error) {
		if e = holdSame(ctx, s.hold, association, account); e != nil {
			return e
		}
		if up.PreviousVersionID != nil {
			// The lock comes first: a concurrent upload or card save has committed when the check below reads.
			ok, e := s.documents.Lock(ctx, association, *up.PreviousVersionID)
			if e != nil {
				return e
			}
			if !ok {
				// Deleted during the upload: the document alone, or the whole справа.
				if _, found, e := s.repo.Get(ctx, association, caseID); e != nil || !found {
					return cmp.Or(e, domain.ErrCaseNotFound)
				}
				return domain.ErrPreviousVersionInvalid
			}
			if e = notSuperseded(ctx, s.documents, association, *up.PreviousVersionID); e != nil {
				return e
			}
		}
		if doc, e = s.repo.AddDocument(ctx, association, d); e != nil {
			return e
		}
		return copyCard(ctx, s.documents, association, d)
	})
	return doc, err
}

// storageCleanupTimeout bounds the storage calls that follow a finished or failed write.
const storageCleanupTimeout = 30 * time.Second

// removeOrphan deletes an uploaded file whose record failed with cause, best effort. When the record may have been
// committed after all, the file stays. Both are logged with the storage id only.
func removeOrphan(ctx context.Context, store ports.Files, id string, cause error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storageCleanupTimeout)
	defer cancel()
	removeOrphanWithin(ctx, store, id, cause)
}

// removeOrphanWithin is removeOrphan under the caller's deadline.
func removeOrphanWithin(ctx context.Context, store ports.Files, id string, cause error) {
	if errors.Is(cause, db.ErrCommitUnknown) {
		slog.ErrorContext(ctx, "keep the uploaded file: its record may be committed", "storage_file_id", id)
		return
	}
	if err := store.Remove(ctx, id); err != nil {
		slog.ErrorContext(ctx, "remove the orphan uploaded file failed", "storage_file_id", id, "error", err)
	}
}

// checkUpload returns the media type of the content, or file_invalid naming /file.
func checkUpload(up Upload) (string, error) {
	invalid := func(detail string) error {
		return &domain.CodedFieldsError{Code: domain.CodeFileInvalid, Fields: []domain.FieldIssue{{Pointer: "/file", Detail: detail}}}
	}
	switch {
	case len(up.Data) == 0:
		return "", invalid("is empty")
	case len(up.Data) > domain.MaxDocumentSize:
		return "", invalid("is over 20 MB")
	case up.Name == "" || utf8.RuneCountInString(up.Name) > maxFileNameLen || !utf8.ValidString(up.Name) || strings.ContainsRune(up.Name, 0):
		return "", invalid("needs a file name of 1 to 255 characters")
	}
	mediaType, ok := domain.SniffDocumentMediaType(up.Data)
	if !ok {
		return "", invalid("must be a PDF, JPEG or PNG")
	}
	return mediaType, nil
}

func (s *CaseService) member(ctx context.Context, association uuid.UUID) (uuid.UUID, error) {
	return currentMember(ctx, s.roster, association, s.now())
}

// currentMember is the roster entry of the signed-in член правління.
func currentMember(ctx context.Context, roster ports.RosterWriter, association uuid.UUID, now time.Time) (uuid.UUID, error) {
	id, ok, err := roster.ActorEntryID(ctx, association, kyivday.Today(now))
	if err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, errors.New("the signed-in person has no current roster entry")
	}
	return id, nil
}

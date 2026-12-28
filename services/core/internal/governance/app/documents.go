package app

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// DocumentService serves the association's document library (ADR-0019); every call runs in the scope of ctx.
type DocumentService struct {
	repo    ports.DocumentRepository
	cases   ports.CaseRepository
	roster  ports.RosterWriter
	files   ports.FilesResolver // nil until the storage is wired
	hold    ports.StorageHold
	catalog ports.FileCatalog
	reader  ports.DocumentReader // nil while reading is off
	pages   ports.PageCutter
	drafts  *DraftService // moves the links of a split document
	history *HistoryService
	now     func() time.Time
}

func NewDocumentService(repo ports.DocumentRepository, cases ports.CaseRepository, roster ports.RosterWriter,
	catalog ports.FileCatalog, pages ports.PageCutter, drafts *DraftService, history *HistoryService,
) *DocumentService {
	return &DocumentService{repo: repo, cases: cases, roster: roster, catalog: catalog, pages: pages, drafts: drafts, history: history, now: time.Now}
}

// SetFiles wires the storage; call it before serving.
func (s *DocumentService) SetFiles(files ports.FilesResolver) { s.files = files }

// SetHold wires the lock on the storage connection; call it before serving.
func (s *DocumentService) SetHold(hold ports.StorageHold) { s.hold = hold }

// DocumentPage is one slice of the newest-first library.
type DocumentPage struct {
	Items []ports.LibraryDocument
	// NextCursor resumes the listing after Items; empty on the last page.
	NextCursor string
}

// DocumentDetail is one version with the history of its document.
type DocumentDetail struct {
	ports.LibraryDocument
	Superseded bool
	Versions   []ports.DocumentVersion
	// ReadingAvailable says whether reading by a model is turned on.
	ReadingAvailable bool
	Reading          *ports.DocumentReading // the latest successful one of this version
	CardReading      *ports.DocumentReading // the one the card was started from
}

// List returns up to limit latest versions after cursor, newest first.
func (s *DocumentService) List(ctx context.Context, association uuid.UUID, filter ports.DocumentFilter, limit int, cursor string) (DocumentPage, error) {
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
			return DocumentPage{}, err
		}
		after = &key
	}
	// One extra row tells whether another page follows.
	items, err := s.repo.List(ctx, association, filter, after, limit+1)
	if err != nil {
		return DocumentPage{}, err
	}
	page := DocumentPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = encodeCursor(ports.MeetingKey{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	ids := make([]uuid.UUID, len(page.Items))
	for i, d := range page.Items {
		ids[i] = d.ID
	}
	uses, err := s.repo.Uses(ctx, association, ids)
	if err != nil {
		return DocumentPage{}, err
	}
	for i := range page.Items {
		page.Items[i].UsedIn = uses[page.Items[i].ID]
	}
	return page, nil
}

// Get returns the version with its history, or domain.ErrDocumentNotFound.
func (s *DocumentService) Get(ctx context.Context, association, id uuid.UUID) (out DocumentDetail, err error) {
	err = db.InScope(ctx, func(ctx context.Context) error {
		var (
			ok  bool
			err error
		)
		if out.LibraryDocument, ok, err = s.repo.Get(ctx, association, id); err != nil {
			return err
		}
		if !ok {
			return domain.ErrDocumentNotFound
		}
		if out.Superseded, err = s.repo.Superseded(ctx, association, id); err != nil {
			return err
		}
		uses, err := s.repo.Uses(ctx, association, []uuid.UUID{id})
		if err != nil {
			return err
		}
		out.UsedIn = uses[id]
		if out.Versions, err = s.repo.Versions(ctx, association, id); err != nil {
			return err
		}
		out.ReadingAvailable = s.reader != nil
		if out.Reading, err = s.reading(ctx, association, out, nil); err != nil || out.Card.ReadingID == nil {
			return err
		}
		named := uuid.UUID(*out.Card.ReadingID)
		out.CardReading, err = s.reading(ctx, association, out, &named)
		return err
	})
	return out, err
}

// reading is the successful reading of d with the id, or the latest one when id is nil; nil when there is none.
func (s *DocumentService) reading(ctx context.Context, association uuid.UUID, d DocumentDetail, id *uuid.UUID) (*ports.DocumentReading, error) {
	r, ok, err := s.repo.Reading(ctx, association, d.ID, id)
	if err != nil || !ok {
		return nil, err
	}
	r.Unsaved = r.Unsaved && !d.Superseded
	return &r, nil
}

// Upload stores a new document, or a new version of the one up.PreviousVersionID names. A previous version the
// association does not have is domain.ErrPreviousVersionInvalid, a replaced one
// *domain.DomainError{Code: document_superseded}; the other refusals are those of CaseService.AddDocument.
func (s *DocumentService) Upload(ctx context.Context, association uuid.UUID, up Upload) (DocumentDetail, error) {
	var (
		by        uuid.UUID
		mediaType string
		store     ports.Files
		caseID    *uuid.UUID
		folder    = []ports.Folder{{Key: "documents", Name: "Документи"}}
		account   string
	)
	err := db.InScope(ctx, func(ctx context.Context) error {
		var err error
		if account, err = holdWritable(ctx, s.hold, association); err != nil {
			return err
		}
		if by, err = currentMember(ctx, s.roster, association, s.now()); err != nil {
			return err
		}
		if up.PreviousVersionID != nil {
			previous, ok, err := s.repo.Get(ctx, association, *up.PreviousVersionID)
			if err != nil {
				return err
			}
			if !ok {
				return domain.ErrPreviousVersionInvalid
			}
			if err := notSuperseded(ctx, s.repo, association, previous.ID); err != nil {
				return err
			}
			if caseID = previous.CaseID; caseID != nil {
				c, ok, err := s.cases.Get(ctx, association, *caseID)
				if err != nil {
					return err
				}
				if !ok {
					return domain.ErrPreviousVersionInvalid // the справа is being deleted
				}
				folder = caseFolder(c)
			}
		}
		if mediaType, err = checkUpload(up); err != nil {
			return err
		}
		store, err = resolveFiles(ctx, s.files, association)
		return err
	})
	if err != nil {
		return DocumentDetail{}, err
	}
	stored, err := store.Upload(ctx, folder, up.Name, mediaType, bytes.NewReader(up.Data))
	if errors.Is(err, ports.ErrChecksumMismatch) {
		return DocumentDetail{}, &domain.DomainError{Code: domain.CodeStorageUnavailable}
	}
	if err != nil {
		return DocumentDetail{}, err
	}
	out, err := s.record(ctx, association, account, caseID, by, mediaType, stored, up)
	if err != nil {
		removeOrphan(ctx, store, stored.ID, err)
		return DocumentDetail{}, err
	}
	return out, nil
}

// record writes the file, the document and the copied card in one transaction.
func (s *DocumentService) record(ctx context.Context, association uuid.UUID, account string, caseID *uuid.UUID, by uuid.UUID, mediaType string, stored ports.StoredFile, up Upload) (out DocumentDetail, err error) {
	d := newDocument(caseID, by, mediaType, stored, up)
	err = db.InScope(ctx, func(ctx context.Context) error {
		if err := holdSame(ctx, s.hold, association, account); err != nil {
			return err
		}
		if previous := up.PreviousVersionID; previous != nil {
			// The lock comes first: a concurrent upload or card save has committed when the checks below read.
			ok, err := s.repo.Lock(ctx, association, *previous)
			if err != nil {
				return err
			}
			if !ok {
				return domain.ErrPreviousVersionInvalid
			}
			if err := notSuperseded(ctx, s.repo, association, *previous); err != nil {
				return err
			}
		}
		if _, err := s.cases.AddDocument(ctx, association, d); err != nil {
			return err
		}
		if err := copyCard(ctx, s.repo, association, d); err != nil {
			return err
		}
		out, err = s.Get(ctx, association, d.ID)
		return err
	})
	return out, err
}

// Delete removes the document with all its versions, whichever one id names, then moves their files to the
// storage's trash. An unknown id is domain.ErrDocumentNotFound, a document something rests on
// *domain.DomainError{Code: document_in_use}. The storage comes last and best effort, as with a справа.
func (s *DocumentService) Delete(ctx context.Context, association, id uuid.UUID) error {
	var stored []string
	err := db.InScope(ctx, func(ctx context.Context) error {
		_, moving, err := holdStorage(ctx, s.hold, association)
		if err != nil {
			return err
		}
		if _, err := currentMember(ctx, s.roster, association, s.now()); err != nil {
			return err
		}
		stored, err = s.repo.Delete(ctx, association, id, s.history.Forget(association))
		if err == nil && moving && len(stored) > 0 {
			err = &domain.DomainError{Code: domain.CodeStorageMoving} // rolls the deletion back
		}
		return err
	})
	if err != nil {
		if errors.Is(err, db.ErrCommitUnknown) {
			slog.ErrorContext(ctx, "keep the files of a document: its deletion may be committed", "document_id", id, "storage_file_ids", stored)
		}
		return err
	}
	if err := trashStored(ctx, s.files, association, nil, stored); err != nil {
		slog.ErrorContext(ctx, "trash the files of a deleted document failed", "document_id", id, "storage_file_ids", stored, "error", err)
	}
	return nil
}

// SaveCard stores the next revision of the card of the latest version; revision is the one the person saw.
func (s *DocumentService) SaveCard(ctx context.Context, association, id uuid.UUID, revision int, in domain.DocumentCard) (DocumentDetail, error) {
	return s.changeCard(ctx, association, id, revision, func(ctx context.Context, card domain.DocumentCard, _ uuid.UUID) (domain.DocumentCard, bool, error) {
		next, err := card.Save(in)
		if in.ReadingID == nil {
			return next, true, err
		}
		named := uuid.UUID(*in.ReadingID)
		r, ok, lookup := s.repo.Reading(ctx, association, id, &named)
		// A reading of several documents proposes nothing to one card.
		if lookup != nil || ok && len(r.Parts) == 0 {
			return next, true, cmp.Or(lookup, err)
		}
		// Named together with whatever else is broken.
		fields, broken := errors.AsType[*domain.CodedFieldsError](err)
		if !broken {
			fields = &domain.CodedFieldsError{}
		}
		fields.Fields = append(fields.Fields, domain.FieldIssue{Pointer: "/reading_id", Detail: "is not a reading of this document"})
		return next, false, fields
	})
}

// Confirm confirms one amount of the card revision the person saw.
func (s *DocumentService) Confirm(ctx context.Context, association, id uuid.UUID, revision int, amount domain.AmountName) (DocumentDetail, error) {
	return s.changeCard(ctx, association, id, revision, func(_ context.Context, card domain.DocumentCard, by uuid.UUID) (domain.DocumentCard, bool, error) {
		return card.Confirm(amount, by, s.now().UTC())
	})
}

// changeCard runs one card change under the lock of the version's row; change reports false to store nothing.
func (s *DocumentService) changeCard(ctx context.Context, association, id uuid.UUID, revision int,
	change func(context.Context, domain.DocumentCard, uuid.UUID) (domain.DocumentCard, bool, error),
) (out DocumentDetail, err error) {
	err = db.InScope(ctx, func(ctx context.Context) error {
		by, err := currentMember(ctx, s.roster, association, s.now())
		if err != nil {
			return err
		}
		ok, err := s.repo.Lock(ctx, association, id)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrDocumentNotFound
		}
		if err := notSuperseded(ctx, s.repo, association, id); err != nil {
			return err
		}
		doc, _, err := s.repo.Get(ctx, association, id)
		if err != nil {
			return err
		}
		if doc.Card.Revision != revision {
			return &domain.DomainError{Code: domain.CodeDocumentCardConflict}
		}
		next, changed, err := change(ctx, doc.Card, by)
		if err != nil {
			return err
		}
		if changed {
			if err := s.repo.AddCard(ctx, association, id, next, by); err != nil {
				return err
			}
		}
		out, err = s.Get(ctx, association, id)
		return err
	})
	return out, err
}

// notSuperseded refuses a version a newer one already replaced: a document has one line of versions (AC-47).
func notSuperseded(ctx context.Context, repo ports.DocumentRepository, association, id uuid.UUID) error {
	superseded, err := repo.Superseded(ctx, association, id)
	if err == nil && superseded {
		err = &domain.DomainError{Code: domain.CodeDocumentSuperseded}
	}
	return err
}

// copyCard starts the card of a new version from the previous one's, when that one was saved.
func copyCard(ctx context.Context, repo ports.DocumentRepository, association uuid.UUID, d ports.NewCaseDocument) error {
	if d.PreviousVersionID == nil {
		return nil
	}
	previous, ok, err := repo.Get(ctx, association, *d.PreviousVersionID)
	if err != nil || !ok || previous.Card.Revision == 0 {
		return err
	}
	return repo.AddCard(ctx, association, d.ID, previous.Card.NewVersion(d.DocumentDate), d.ByMemberID)
}

// newDocument is the upload as the rows to write, with fresh ids.
func newDocument(caseID *uuid.UUID, by uuid.UUID, mediaType string, stored ports.StoredFile, up Upload) ports.NewCaseDocument {
	return ports.NewCaseDocument{
		ID: newID(), FileID: newID(), CaseID: caseID,
		PreviousVersionID: up.PreviousVersionID, DocumentDate: up.DocumentDate, ByMemberID: by,
		DriveFileID: stored.ID, DriveRevisionID: stored.Revision,
		SHA256: stored.SHA256, Size: stored.Size, MediaType: mediaType, Name: up.Name,
	}
}

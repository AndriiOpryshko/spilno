package app

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// A split is detached from the request, so a client that leaves does not leave half of it. The person still waits for
// it: the files, then the record, then either the removal of a failed split's files or the trashing of the original
// stay under 60 s together.
const (
	// splitFilesTimeout bounds the download, the cutting and the uploads.
	splitFilesTimeout = 43 * time.Second
	// splitRecordTimeout bounds the transaction that follows, its waits for locks included.
	splitRecordTimeout = 5 * time.Second
	// splitCleanupTimeout bounds the removal of all the parts of a failed split; what is left is logged.
	splitCleanupTimeout = 10 * time.Second
	// splitTrashTimeout bounds the trashing of the original; a file left is logged.
	splitTrashTimeout = 5 * time.Second
)

// Split is a split of one file as the person asked for it (ADR-0022).
type Split struct {
	ReadingID    uuid.UUID
	CardRevision int // the revision the person saw; the split deletes the card
	Parts        []domain.PageRange
}

// splitPlan is what a split that may go ahead was found to be.
type splitPlan struct {
	by      uuid.UUID
	doc     ports.LibraryDocument
	reading ports.DocumentReading
	drafts  []ports.ProtocolRecord // the чернетки with an item linked to the document
}

// splitPart is one stored file of a split, not yet recorded.
type splitPart struct {
	name   string
	stored ports.StoredFile
}

// Split cuts the PDF into one document per part and deletes the original, all or nothing (AC-79, AC-80). The new files
// are stored first; one transaction then records them, moves the links and deletes the original, whose file goes to
// the storage's trash last. The refusals are domain.ErrDocumentNotFound, *domain.CodedFieldsError at /reading_id or
// /parts and *domain.DomainError.
func (s *DocumentService) Split(ctx context.Context, association, id uuid.UUID, in Split) ([]DocumentDetail, error) {
	began := time.Now()
	var (
		plan    splitPlan
		record  ports.FileRecord
		store   ports.Files
		folder  = []ports.Folder{{Key: "documents", Name: "Документи"}}
		account string
	)
	// Everything is checked before the download, so a refusal stores nothing.
	err := db.InScope(ctx, func(ctx context.Context) (err error) {
		if account, err = holdWritable(ctx, s.hold, association); err != nil {
			return err
		}
		if plan, err = s.splittable(ctx, association, id, in); err != nil {
			return err
		}
		if caseID := plan.doc.CaseID; caseID != nil {
			c, ok, err := s.cases.Get(ctx, association, *caseID)
			if err != nil || !ok {
				return cmp.Or(err, domain.ErrDocumentNotFound) // the справа is being deleted
			}
			folder = caseFolder(c)
		}
		if record, err = s.catalog.Find(ctx, association, plan.doc.File.ID); err != nil {
			return err
		}
		store, err = resolveFiles(ctx, s.files, association)
		return err
	})
	if err != nil {
		return nil, err
	}

	detached := context.WithoutCancel(ctx)
	var parts []splitPart
	remove := func(cause error) {
		ctx, cancel := context.WithTimeout(detached, splitCleanupTimeout)
		defer cancel()
		for _, p := range parts {
			removeOrphanWithin(ctx, store, p.stored.ID, cause)
		}
	}
	files, cancel := context.WithTimeout(detached, splitFilesTimeout)
	defer cancel()
	if parts, err = s.storeParts(files, store, folder, association, id, plan.doc.File.ID, record, in.Parts); err != nil {
		remove(err)
		return nil, err
	}

	rows, cancelRows := context.WithTimeout(detached, splitRecordTimeout)
	defer cancelRows()
	out, original, err := s.recordSplit(rows, association, account, id, in, parts)
	if err != nil {
		if errors.Is(err, db.ErrCommitUnknown) {
			slog.ErrorContext(ctx, "keep the files of a document: its deletion may be committed", "document_id", id, "storage_file_ids", original)
		}
		remove(err)
		return nil, err
	}
	trash, cancelTrash := context.WithTimeout(detached, splitTrashTimeout)
	defer cancelTrash()
	if err := trashWithin(trash, s.files, association, nil, original); err != nil {
		slog.ErrorContext(ctx, "trash the file of a split document failed", "document_id", id, "storage_file_ids", original)
	}
	slog.InfoContext(ctx, "document split", "document_id", id, "association_id", association, "parts", len(out),
		"duration_ms", time.Since(began).Milliseconds())
	return out, nil
}

// splittable locks the document and reports whether the split may go ahead. It runs before the files are touched and
// again in the transaction that records them.
//
// Lock order: the document, then its protocols in id order, as every writer of a link or a value takes them
// (LinkDocuments and humanValue lock the document before the protocol is saved), so their foreign keys on the document
// never wait for a protocol held here.
func (s *DocumentService) splittable(ctx context.Context, association, id uuid.UUID, in Split) (plan splitPlan, err error) {
	refuse := func(code string) (splitPlan, error) { return splitPlan{}, &domain.DomainError{Code: code} }
	if plan.by, err = currentMember(ctx, s.roster, association, s.now()); err != nil {
		return plan, err
	}
	ok, err := s.repo.Lock(ctx, association, id)
	if err != nil {
		return plan, err
	}
	if !ok {
		return plan, domain.ErrDocumentNotFound
	}
	if err := notSuperseded(ctx, s.repo, association, id); err != nil {
		return plan, err
	}
	if plan.doc, _, err = s.repo.Get(ctx, association, id); err != nil {
		return plan, err
	}
	versions, err := s.repo.Versions(ctx, association, id)
	if err != nil {
		return plan, err
	}
	// A photo has no pages to cut, and a history belongs to one document.
	if plan.doc.File.MediaType != "application/pdf" || len(versions) > 1 {
		return refuse(domain.CodeDocumentNotSplittable)
	}
	if plan.doc.Card.Revision != in.CardRevision {
		return refuse(domain.CodeDocumentCardConflict)
	}
	if plan.reading, ok, err = s.repo.Reading(ctx, association, id, nil); err != nil {
		return plan, err
	}
	if !ok || plan.reading.ID != in.ReadingID || len(plan.reading.Parts) == 0 {
		return plan, &domain.CodedFieldsError{Fields: []domain.FieldIssue{
			{Pointer: "/reading_id", Detail: "is not the latest reading of several documents of this file"},
		}}
	}
	if plan.reading.PageCount == nil {
		return refuse(domain.CodeDocumentNotSplittable)
	}
	if err := domain.CheckPageRanges(in.Parts, *plan.reading.PageCount); err != nil {
		return plan, err
	}
	held, err := s.repo.Held(ctx, association, id)
	if err != nil {
		return plan, err
	}
	if held {
		return refuse(domain.CodeDocumentInUse)
	}
	protocols, err := s.repo.LockLinkingProtocols(ctx, association, id)
	if err != nil {
		return plan, err
	}
	plan.drafts, err = s.drafts.draftsMayMove(ctx, association, protocols, id)
	return plan, err
}

// storeParts cuts the original and stores each part. On an error it returns what was stored already, to be removed.
//
// One part is held at a time: the ranges may overlap, and 20 copies of a 20 MB file would not fit.
func (s *DocumentService) storeParts(ctx context.Context, store ports.Files, folder []ports.Folder,
	association, document, fileID uuid.UUID, record ports.FileRecord, ranges []domain.PageRange,
) (parts []splitPart, err error) {
	unavailable := &domain.DomainError{Code: domain.CodeStorageUnavailable}
	unreadable := func(err error) error {
		if errors.Is(err, ports.ErrUnreadablePDF) && ctx.Err() == nil {
			return &domain.DomainError{Code: domain.CodeDocumentUnreadable}
		}
		return unavailable // out of time, or the cutter was busy
	}
	data, err := readStored(ctx, store, fileID, record)
	if err != nil {
		logUnreadFile(ctx, association, document, fileID, err)
		return nil, unavailable
	}
	// The file itself decides, not the number the reading recorded.
	pages, err := s.pages.Count(ctx, data)
	if err != nil {
		return nil, unreadable(err)
	}
	if err := domain.CheckPageRanges(ranges, pages); err != nil {
		return nil, err
	}
	for _, r := range ranges {
		cut, err := s.pages.Cut(ctx, data, r.First, r.Last)
		if err != nil {
			return parts, unreadable(err)
		}
		name := partName(record.Name, r)
		stored, err := store.Upload(ctx, folder, name, record.MediaType, bytes.NewReader(cut))
		if errors.Is(err, ports.ErrChecksumMismatch) || err != nil && ctx.Err() != nil {
			return parts, unavailable
		}
		if err != nil {
			return parts, err
		}
		parts = append(parts, splitPart{name: name, stored: stored})
	}
	return parts, nil
}

// partName is «<name>, с. 2–3.pdf», the name cut to fit the column.
func partName(original string, r domain.PageRange) string {
	base := original
	if ext := path.Ext(base); strings.EqualFold(ext, ".pdf") {
		base = strings.TrimSuffix(base, ext)
	}
	pages := fmt.Sprint(r.First)
	if r.Last > r.First {
		pages = fmt.Sprintf("%d–%d", r.First, r.Last)
	}
	suffix := []rune(", с. " + pages + ".pdf")
	runes := []rune(base)
	return string(runes[:min(len(runes), maxFileNameLen-len(suffix))]) + string(suffix)
}

// recordSplit writes the new documents, moves the links to them and deletes the original in one transaction. It returns
// them in the order of the parts, with the storage ids of the original's file.
func (s *DocumentService) recordSplit(ctx context.Context, association uuid.UUID, account string, id uuid.UUID, in Split, parts []splitPart,
) (out []DocumentDetail, original []string, err error) {
	err = db.InScope(ctx, func(ctx context.Context) error {
		if err := holdSame(ctx, s.hold, association, account); err != nil {
			return err
		}
		plan, err := s.splittable(ctx, association, id, in)
		if err != nil {
			return err
		}
		proposed := domain.ProposedFor(in.Parts, plan.reading.Parts)
		ids := make([]uuid.UUID, len(parts))
		for i, p := range parts {
			d := newDocument(plan.doc.CaseID, plan.by, plan.doc.File.MediaType, p.stored,
				Upload{Name: p.name, DocumentDate: plan.doc.DocumentDate})
			ids[i] = d.ID
			if _, err := s.cases.AddDocument(ctx, association, d); err != nil {
				return err
			}
			if proposed[i] != nil {
				r := ports.NewReading{ID: newID(), DocumentID: d.ID, ByMemberID: plan.by}
				if err := s.repo.CopyReading(ctx, association, plan.reading.ID, r, *proposed[i]); err != nil {
					return err
				}
			}
		}
		for _, draft := range plan.drafts {
			if err := s.drafts.replaceDocument(ctx, association, draft, id, ids); err != nil {
				return err
			}
		}
		// Refuses what still rests on the original, then removes it with its card, readings and files rows.
		names := make([]string, len(parts))
		for i, p := range parts {
			names[i] = p.name
		}
		if original, err = s.repo.Delete(ctx, association, id, s.history.Forget(association, names...)); err != nil {
			return err
		}
		out = make([]DocumentDetail, len(ids))
		for i, part := range ids {
			if out[i], err = s.Get(ctx, association, part); err != nil {
				return err
			}
		}
		return nil
	})
	return out, original, err
}

// draftsMayMove reads the protocols that link the document, which the caller has locked, and refuses one out of draft
// (withdrawn included) or one whose text holds a value of the document.
func (s *DraftService) draftsMayMove(ctx context.Context, association uuid.UUID, protocols []uuid.UUID, document uuid.UUID) ([]ports.ProtocolRecord, error) {
	out := make([]ports.ProtocolRecord, 0, len(protocols))
	used := false
	for _, id := range protocols {
		rec, err := s.record(ctx, association, id)
		if errors.Is(err, ErrProtocolNotFound) {
			continue // deleted while the lock was waited for
		}
		if err != nil {
			return nil, err
		}
		if domain.ProtocolState(rec.State) != domain.ProtocolDraft {
			return nil, &domain.DomainError{Code: domain.CodeDocumentInUse}
		}
		linked := false
		for _, item := range rec.Items {
			for _, l := range item.Links {
				if l.DocumentID != document {
					continue
				}
				linked = true
				_, texts, err := currentWording(item)
				if err != nil {
					return nil, err
				}
				used = used || domain.UsesDocument(texts.All(), l.ID.String())
			}
		}
		if linked {
			out = append(out, rec)
		}
	}
	if used {
		return nil, &domain.DomainError{Code: domain.CodeDocumentInText}
	}
	return out, nil
}

// replaceDocument rests every item of the draft that links the document on all of with instead, as one change of the
// protocol.
func (s *DraftService) replaceDocument(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord, document uuid.UUID, with []uuid.UUID) error {
	var unlink []func() error
	for _, item := range rec.Items {
		for _, l := range item.Links {
			if l.DocumentID == document {
				unlink = append(unlink, func() error { return s.protocols.Unlink(ctx, association, item.ID, l.ID) })
			}
		}
	}
	_, err := s.change(ctx, association, &rec, rec.Revision, func(c draftChange) error {
		for i := range rec.Items {
			item := &rec.Items[i]
			if !slices.ContainsFunc(item.Links, func(l ports.ItemDocumentRecord) bool { return l.DocumentID == document }) {
				continue
			}
			for _, id := range with {
				item.Links = append(item.Links, ports.ItemDocumentRecord{ID: newID(), DocumentID: id, CreatedByMemberID: c.by})
			}
		}
		return nil
	}, unlink...)
	return err
}

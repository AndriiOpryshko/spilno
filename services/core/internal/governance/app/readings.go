package app

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

const (
	// readTimeout bounds the whole reading, so that the answer fits in 60 s (AC-74).
	readTimeout = 55 * time.Second
	// recordTimeout is apart from readTimeout: a reading that ran out of time is still recorded.
	recordTimeout = 4 * time.Second
	// readingsPerDay is the limit of one association in any 24 hours (AC-75).
	readingsPerDay = 100
	// readStorage is the class of a reading whose file could not be taken from the storage.
	readStorage ports.ReadErrorClass = "storage"
)

// SetReader wires the model that reads documents, nil turns reading off; call it before serving.
func (s *DocumentService) SetReader(reader ports.DocumentReader) { s.reader = reader }

// readingJob is one reading the first step let through.
type readingJob struct {
	id, association, document uuid.UUID
	fileID                    uuid.UUID
	file                      ports.FileRecord
	store                     ports.Files
}

// Read asks the model what the document version says and keeps the answer as a reading; the card is never written
// (ADR-0021). It goes on when the client is gone, so a paid answer is not lost.
func (s *DocumentService) Read(ctx context.Context, association, id uuid.UUID) (DocumentDetail, error) {
	if s.reader == nil {
		return DocumentDetail{}, &domain.DomainError{Code: domain.CodeReadingUnavailable}
	}
	detached := context.WithoutCancel(ctx)
	ctx, cancel := context.WithTimeout(detached, readTimeout)
	defer cancel()

	job, err := s.startReading(ctx, association, id)
	if err != nil {
		return DocumentDetail{}, err
	}
	began := time.Now()
	outcome := s.ask(ctx, job)
	outcome.Duration = time.Since(began)

	ctx, cancelRecord := context.WithTimeout(detached, recordTimeout)
	defer cancelRecord()
	err = s.finishReading(ctx, job, outcome)
	if err != nil {
		return DocumentDetail{}, err
	}
	switch outcome.ErrorClass {
	case "":
		return s.Get(ctx, association, id)
	case ports.ReadUnreadable:
		return DocumentDetail{}, &domain.DomainError{Code: domain.CodeDocumentUnreadable}
	case ports.ReadRefused, ports.ReadRequest:
		return DocumentDetail{}, &domain.DomainError{Code: domain.CodeReadingRefused}
	case readStorage:
		return DocumentDetail{}, &domain.DomainError{Code: domain.CodeStorageUnavailable}
	}
	return DocumentDetail{}, &domain.DomainError{Code: domain.CodeReadingUnavailable}
}

// startReading checks the member, the version and the limits and records the reading as started.
func (s *DocumentService) startReading(ctx context.Context, association, document uuid.UUID) (job readingJob, err error) {
	job = readingJob{id: newID(), association: association, document: document}
	err = db.InScope(ctx, func(ctx context.Context) error {
		by, err := currentMember(ctx, s.roster, association, s.now())
		if err != nil {
			return err
		}
		ok, err := s.repo.Lock(ctx, association, document)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrDocumentNotFound
		}
		if err := notSuperseded(ctx, s.repo, association, document); err != nil {
			return err
		}
		running, err := s.repo.ReadingRunning(ctx, association, document)
		if err != nil {
			return err
		}
		if running {
			return &domain.DomainError{Code: domain.CodeReadingInProgress}
		}
		doc, _, err := s.repo.Get(ctx, association, document)
		if err != nil {
			return err
		}
		job.fileID = doc.File.ID
		if job.file, err = s.catalog.Find(ctx, association, job.fileID); err != nil {
			return err
		}
		if job.store, err = resolveFiles(ctx, s.files, association); err != nil {
			return err
		}
		// Counted under a lock: two readings of different documents cannot both be the hundredth.
		count, err := s.repo.LockAndCountReadings(ctx, association)
		if err != nil {
			return err
		}
		if count >= readingsPerDay {
			return &domain.DomainError{Code: domain.CodeReadingLimitReached}
		}
		return s.repo.StartReading(ctx, association, ports.NewReading{ID: job.id, DocumentID: document, Model: s.reader.Model(), ByMemberID: by})
	})
	return job, err
}

// ask downloads the file and reads it, outside any transaction. No error text leaves it.
func (s *DocumentService) ask(ctx context.Context, job readingJob) ports.ReadingOutcome {
	data, err := readStored(ctx, job.store, job.fileID, job.file)
	if err != nil {
		logUnreadFile(ctx, job.association, job.document, job.fileID, err)
		return ports.ReadingOutcome{ErrorClass: readStorage}
	}
	answer, err := s.reader.Read(ctx, job.file.MediaType, data)
	if err != nil {
		failed, ok := errors.AsType[*ports.ReadError](err)
		if !ok {
			return ports.ReadingOutcome{ErrorClass: ports.ReadProvider}
		}
		return ports.ReadingOutcome{ErrorClass: failed.Class, InputTokens: tokens(failed.InputTokens), OutputTokens: tokens(failed.OutputTokens)}
	}
	out := ports.ReadingOutcome{InputTokens: tokens(answer.InputTokens), OutputTokens: tokens(answer.OutputTokens)}
	switch parts := domain.PartsOf(answer.Documents); {
	case len(parts) == 0:
		out.ErrorClass = ports.ReadUnreadable
	case len(parts) == 1:
		out.Proposal = parts[0].ReadingProposal
	case len(parts) > domain.MaxDocumentsInFile:
		out.ErrorClass = ports.ReadMalformed
	default:
		out.PageCount = s.countPages(ctx, job, data)
		domain.PlaceParts(parts, out.PageCount)
		out.Parts = parts
	}
	return out
}

// countPages is the number of pages of a PDF, 0 for a photo or a file that cannot be counted.
func (s *DocumentService) countPages(ctx context.Context, job readingJob, data []byte) int {
	if job.file.MediaType != "application/pdf" {
		return 0
	}
	n, err := s.pages.Count(ctx, data)
	if err != nil {
		slog.WarnContext(ctx, "count the pages of a document failed", "reading_id", job.id, "document_id", job.document)
		return 0
	}
	return n
}

// tokens fits a count into its column.
func tokens(n int) int32 { return int32(min(max(n, 0), math.MaxInt32)) }

// finishReading records the outcome. A document deleted meanwhile took the row with it
// (domain.ErrDocumentNotFound); of a replaced one the result is kept but refused.
func (s *DocumentService) finishReading(ctx context.Context, job readingJob, outcome ports.ReadingOutcome) error {
	superseded := false
	err := db.InScope(ctx, func(ctx context.Context) error {
		ok, err := s.repo.Lock(ctx, job.association, job.document)
		if err != nil {
			return err
		}
		if ok {
			ok, err = s.repo.FinishReading(ctx, job.association, job.id, outcome)
		}
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrDocumentNotFound
		}
		superseded, err = s.repo.Superseded(ctx, job.association, job.document)
		return err
	})
	class := string(outcome.ErrorClass)
	if class == "" {
		class = "succeeded"
	}
	ids := []any{"reading_id", job.id, "document_id", job.document, "association_id", job.association}
	slog.InfoContext(ctx, "document reading finished", append(ids,
		"class", class, "duration_ms", outcome.Duration.Milliseconds(),
		"input_tokens", outcome.InputTokens, "output_tokens", outcome.OutputTokens, "model", s.reader.Model())...)
	if err != nil && !errors.Is(err, domain.ErrDocumentNotFound) {
		slog.ErrorContext(ctx, "record a document reading failed", ids...)
	}
	if err == nil && superseded {
		err = &domain.DomainError{Code: domain.CodeDocumentSuperseded}
	}
	return err
}

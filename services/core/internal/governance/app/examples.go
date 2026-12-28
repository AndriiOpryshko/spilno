package app

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

const docxMediaType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

// Originals keeps the files the samples and layouts were made from (AC-134, ADR-0025): several may name one, and it
// goes to the storage's trash with the last of them.
type Originals struct {
	repo  ports.ExampleFiles
	files ports.FilesResolver // nil until the storage is wired
	hold  ports.StorageHold
}

func NewOriginals(repo ports.ExampleFiles) *Originals { return &Originals{repo: repo} }

// SetFiles wires the storage; call it before serving.
func (o *Originals) SetFiles(files ports.FilesResolver) { o.files = files }

// SetHold wires the lock on the storage connection; call it before serving.
func (o *Originals) SetHold(hold ports.StorageHold) { o.hold = hold }

// drop takes the original off the held sample or layout, if it has one: its name for the history, and the storage id
// when nothing names the file any more. It runs on the transaction in ctx.
func (o *Originals) drop(ctx context.Context, association uuid.UUID, section string, id uuid.UUID) (name string, released []string, err error) {
	all, err := o.repo.Originals(ctx, association, section)
	if err != nil {
		return "", nil, err
	}
	f, ok := all[id]
	if !ok {
		return "", nil, nil
	}
	if err := o.repo.SetOriginal(ctx, association, section, id, nil); err != nil {
		return "", nil, err
	}
	released, err = o.release(ctx, association, f.ID)
	return f.Name, released, err
}

// release forgets those of the files nothing names any more and returns their storage ids, on the transaction in ctx.
func (o *Originals) release(ctx context.Context, association uuid.UUID, files ...uuid.UUID) ([]string, error) {
	slices.SortFunc(files, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) }) // one order of locks
	var out []string
	for _, id := range slices.Compact(files) {
		stored, err := o.repo.Release(ctx, association, id)
		if err != nil {
			return nil, err
		}
		if stored != "" {
			out = append(out, stored)
		}
	}
	return out, nil
}

// after runs write in a transaction and, once it is committed, moves the files it released to the storage's trash,
// best effort. As with a document, a write that releases a file while the files are moved is rolled back as
// storage_moving; one that releases none goes through.
func (o *Originals) after(ctx context.Context, association uuid.UUID, write func(context.Context) (released []string, err error)) error {
	var released []string
	err := db.InScope(ctx, func(ctx context.Context) error {
		_, moving, err := holdStorage(ctx, o.hold, association)
		if err != nil {
			return err
		}
		released, err = write(ctx)
		if err == nil && moving && len(released) > 0 {
			err = &domain.DomainError{Code: domain.CodeStorageMoving} // rolls the release back
		}
		return err
	})
	if err != nil {
		if errors.Is(err, db.ErrCommitUnknown) && len(released) > 0 {
			slog.ErrorContext(ctx, "keep a released original: its release may be committed", "association_id", association, "storage_file_ids", released)
		}
		return err
	}
	if len(released) == 0 {
		return nil
	}
	if err := trashStored(ctx, o.files, association, nil, released); err != nil {
		slog.ErrorContext(ctx, "trash a released original failed", "association_id", association, "storage_file_ids", released, "error", err)
	}
	return nil
}

// ExampleService makes samples and layouts from an example and keeps the example (ADR-0025).
type ExampleService struct {
	drafts    *DraftService // its writer is the model, nil while it is off
	text      ports.ExampleText
	originals *Originals
	history   *HistoryService
}

// ComposingAvailable says a model is configured, so composing does not answer 503 for the want of one.
func (s *ExampleService) ComposingAvailable() bool { return s.drafts.writer != nil }

func NewExampleService(drafts *DraftService, text ports.ExampleText, originals *Originals, history *HistoryService) *ExampleService {
	return &ExampleService{drafts: drafts, text: text, originals: originals, history: history}
}

// Read takes an example apart without a model (AC-124): exactly one of a .docx and a text. Nothing is stored or sent.
// A refusal is a *domain.CodedFieldsError governance.example_invalid with a fixed word.
func (s *ExampleService) Read(file []byte, text *string) (domain.ExampleReading, error) {
	switch {
	case (file == nil) == (text == nil):
		return domain.ExampleReading{}, &domain.CodedFieldsError{Code: domain.CodeExampleInvalid, Fields: []domain.FieldIssue{
			{Pointer: "/file", Detail: "one_of_file_or_text"},
		}}
	case file != nil:
		extracted, err := s.text.Text(file)
		if err != nil {
			return domain.ExampleReading{}, err
		}
		return domain.ReadExample(extracted)
	}
	return domain.ReadExample(*text)
}

// Compose lets the model finish samples from the texts the person has seen: exactly they are sent (AC-125).
func (s *ExampleService) Compose(ctx context.Context, association uuid.UUID, layout *string, questions []domain.ExampleQuestion,
) (domain.Composition, error) {
	if layout == nil && len(questions) == 0 {
		return domain.Composition{}, &domain.CodedFieldsError{Fields: []domain.FieldIssue{
			{Pointer: "/questions", Detail: "a layout or a question is required"},
		}}
	}
	sent := []string{}
	add := func(t *string) {
		if t != nil {
			sent = append(sent, *t)
		}
	}
	add(layout)
	for _, q := range questions {
		add(&q.Name)
		add(q.Report)
		add(q.Motion)
		add(q.Decision)
	}
	return s.compose(ctx, association, ports.ComposeRequest{Layout: layout, Questions: questions}, sent)
}

// ComposeScan lets the model make samples from a whole scan or photo the person agreed to send (AC-133). The refusals
// of the file are *domain.CodedFieldsError governance.file_invalid.
func (s *ExampleService) ComposeScan(ctx context.Context, association uuid.UUID, up Upload) (domain.Composition, error) {
	mediaType, err := checkUpload(up)
	if err != nil {
		return domain.Composition{}, err
	}
	return s.compose(ctx, association, ports.ComposeRequest{Scan: &ports.WriteFile{MediaType: mediaType, Data: up.Data}}, nil)
}

// compose is one counted request to the model, recorded before and after it as a proposal is; it goes on when the
// client is gone.
func (s *ExampleService) compose(ctx context.Context, association uuid.UUID, request ports.ComposeRequest, sent []string,
) (domain.Composition, error) {
	writer := s.drafts.writer
	if writer == nil {
		return domain.Composition{}, &domain.DomainError{Code: domain.CodeReadingUnavailable}
	}
	detached := context.WithoutCancel(ctx)
	ctx, cancel := context.WithTimeout(detached, readTimeout)
	defer cancel()

	id := newID()
	err := db.InScope(ctx, func(ctx context.Context) error {
		by, err := s.drafts.member(ctx, association)
		if err != nil {
			return err
		}
		count, err := s.drafts.documents.LockAndCountReadings(ctx, association)
		if err != nil {
			return err
		}
		if count >= readingsPerDay {
			return &domain.DomainError{Code: domain.CodeReadingLimitReached}
		}
		return s.drafts.documents.StartComposition(ctx, association, ports.NewComposition{ID: id, Model: writer.Model(), ByMemberID: by})
	})
	if err != nil {
		return domain.Composition{}, err
	}

	began := time.Now()
	out, outcome := ask(ctx, writer, request, sent)
	outcome.Duration = time.Since(began)

	ctx, cancelRecord := context.WithTimeout(detached, recordTimeout)
	defer cancelRecord()
	err = db.InScope(ctx, func(ctx context.Context) error {
		return s.drafts.documents.FinishComposition(ctx, association, id, outcome)
	})
	class := cmp.Or(string(outcome.ErrorClass), "succeeded")
	ids := []any{"composition_id", id, "association_id", association}
	slog.InfoContext(ctx, "sample composition finished", append(ids,
		"class", class, "duration_ms", outcome.Duration.Milliseconds(),
		"input_tokens", outcome.InputTokens, "output_tokens", outcome.OutputTokens, "model", writer.Model(),
		"scan", request.Scan != nil, "questions", len(out.Questions))...)
	if err != nil {
		slog.ErrorContext(ctx, "record a sample composition failed", ids...)
		return domain.Composition{}, err
	}
	if outcome.ErrorClass != "" {
		return domain.Composition{}, modelFailed(outcome.ErrorClass)
	}
	return out, nil
}

// ask asks the model and checks its answer, outside any transaction. No error text leaves it.
func ask(ctx context.Context, writer ports.DecisionWriter, request ports.ComposeRequest, sent []string,
) (domain.Composition, ports.CompositionOutcome) {
	composed, err := writer.Compose(ctx, request)
	if err != nil {
		failed, ok := errors.AsType[*ports.ReadError](err)
		if !ok {
			return domain.Composition{}, ports.CompositionOutcome{ErrorClass: ports.ReadProvider}
		}
		return domain.Composition{}, ports.CompositionOutcome{
			ErrorClass: failed.Class, InputTokens: tokens(failed.InputTokens), OutputTokens: tokens(failed.OutputTokens),
		}
	}
	outcome := ports.CompositionOutcome{InputTokens: tokens(composed.InputTokens), OutputTokens: tokens(composed.OutputTokens)}
	out, ok := domain.CheckComposed(composed.Answer, sent)
	if !ok {
		outcome.ErrorClass = ports.ReadMalformed
	}
	return out, outcome
}

// KeepInput is the original with the samples and the layout made from it.
type KeepInput struct {
	Upload           Upload
	Templates        []uuid.UUID
	Layout           *uuid.UUID
	StorageConnected bool
}

type keptOwner struct {
	section, pointer string
	id               uuid.UUID
}

// Keep stores the original and names it on the samples and the layout, replacing the one they had (AC-134). The file
// is uploaded outside any transaction; on any failure nothing of it is left and the samples stay as they were.
func (s *ExampleService) Keep(ctx context.Context, association uuid.UUID, in KeepInput) (ports.StoredDocumentFile, error) {
	var (
		by        uuid.UUID
		mediaType string
		store     ports.Files
		none      ports.StoredDocumentFile
		account   string
	)
	owners := make([]keptOwner, 0, len(in.Templates)+1)
	for i, id := range in.Templates {
		owners = append(owners, keptOwner{domain.SectionTemplate, fmt.Sprintf("/template_ids/%d", i), id})
	}
	if in.Layout != nil {
		owners = append(owners, keptOwner{domain.SectionLayout, "/layout_id", *in.Layout})
	}
	// One order of locks, so that two keeps never wait for each other in a circle.
	slices.SortStableFunc(owners, func(a, b keptOwner) int {
		return cmp.Or(strings.Compare(a.section, b.section), bytes.Compare(a.id[:], b.id[:]))
	})

	err := db.InScope(ctx, func(ctx context.Context) error {
		var err error
		if account, err = holdWritable(ctx, s.originals.hold, association); err != nil {
			return err
		}
		if by, err = s.drafts.member(ctx, association); err != nil {
			return err
		}
		if _, err := s.hold(ctx, association, owners); err != nil {
			return err
		}
		if mediaType, err = s.checkOriginal(in.Upload); err != nil {
			return err
		}
		if !in.StorageConnected {
			return &domain.DomainError{Code: domain.CodeDriveNotConnected}
		}
		store, err = resolveFiles(ctx, s.originals.files, association)
		return err
	})
	if err != nil {
		return none, err
	}
	stored, err := store.Upload(ctx, []ports.Folder{{Key: "examples", Name: "Зразки"}}, in.Upload.Name, mediaType, bytes.NewReader(in.Upload.Data))
	if errors.Is(err, ports.ErrChecksumMismatch) {
		return none, &domain.DomainError{Code: domain.CodeStorageUnavailable}
	}
	if err != nil {
		return none, err
	}
	file := ports.ExampleFile{
		StoredDocumentFile: ports.StoredDocumentFile{
			ID: newID(), Name: in.Upload.Name, MediaType: mediaType, Size: stored.Size, SHA256: stored.SHA256,
			UploadedByMemberID: &by, CreatedAt: time.Now(),
		},
		DriveFileID: stored.ID, DriveRevisionID: stored.Revision,
	}
	err = s.originals.after(ctx, association, func(ctx context.Context) ([]string, error) {
		if err := holdSame(ctx, s.originals.hold, association, account); err != nil {
			return nil, err
		}
		names, err := s.hold(ctx, association, owners)
		if err != nil {
			return nil, err
		}
		if err := s.originals.repo.Add(ctx, association, file); err != nil {
			return nil, err
		}
		var replaced []uuid.UUID
		for i, o := range owners {
			had, err := s.originals.repo.Originals(ctx, association, o.section)
			if err != nil {
				return nil, err
			}
			before := map[string]any{}
			if old, ok := had[o.id]; ok {
				before["example_file"], replaced = old.Name, append(replaced, old.ID)
			}
			if err := s.originals.repo.SetOriginal(ctx, association, o.section, o.id, &file.ID); err != nil {
				return nil, err
			}
			if err := s.history.Record(ctx, association, o.section, domain.ActionChanged, names[i],
				before, map[string]any{"example_file": file.Name}); err != nil {
				return nil, err
			}
		}
		return s.originals.release(ctx, association, replaced...)
	})
	if err != nil {
		removeOrphan(ctx, store, stored.ID, err)
		return none, err
	}
	return file.StoredDocumentFile, nil
}

// hold holds every owner until the transaction ends and returns their names; one the association does not have is
// named in a *domain.CodedFieldsError.
func (s *ExampleService) hold(ctx context.Context, association uuid.UUID, owners []keptOwner) ([]string, error) {
	if len(owners) == 0 {
		return nil, &domain.CodedFieldsError{Fields: []domain.FieldIssue{{Pointer: "/template_ids", Detail: "a sample or a layout is required"}}}
	}
	names := make([]string, len(owners))
	var issues []domain.FieldIssue
	for i, o := range owners {
		name, ok, err := s.originals.repo.Hold(ctx, association, o.section, o.id)
		if err != nil {
			return nil, err
		}
		if !ok {
			issues = append(issues, domain.FieldIssue{Pointer: o.pointer, Detail: "is not one of this association"})
		}
		names[i] = name
	}
	if len(issues) > 0 {
		return nil, &domain.CodedFieldsError{Fields: issues}
	}
	return names, nil
}

// checkOriginal is the media type of an original by its content: a .docx the reader can read, or what a document may
// be.
func (s *ExampleService) checkOriginal(up Upload) (string, error) {
	// A zip is a .docx or nothing.
	if bytes.HasPrefix(up.Data, []byte("PK")) && len(up.Data) <= domain.MaxDocumentSize &&
		up.Name != "" && utf8.RuneCountInString(up.Name) <= maxFileNameLen && utf8.ValidString(up.Name) && !strings.ContainsRune(up.Name, 0) {
		if _, err := s.text.Text(up.Data); err == nil {
			return docxMediaType, nil
		}
	}
	return checkUpload(up)
}

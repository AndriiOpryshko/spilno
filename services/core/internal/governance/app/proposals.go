package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

const (
	// maxProposalFiles and maxProposalBytes bound what one request sends, and so what it holds in memory.
	maxProposalFiles = 10
	maxProposalBytes = 40 << 20
	// proposalDownloads is how many files are taken from the storage at once.
	proposalDownloads = 4
)

// ErrProposalNotFound is returned when the agenda item has no proposal with the id.
var ErrProposalNotFound = errors.New("proposal not found")

// ProposalService asks a model for the texts of an agenda item and takes or rejects what it proposed (ADR-0023).
type ProposalService struct {
	drafts    *DraftService
	templates *TemplateService
	catalog   ports.FileCatalog
	files     ports.FilesResolver
	hold      ports.StorageHold
}

func NewProposalService(drafts *DraftService, templates *TemplateService, catalog ports.FileCatalog) *ProposalService {
	return &ProposalService{drafts: drafts, templates: templates, catalog: catalog}
}

// SetWriter wires the model, nil turns proposing off; call it before serving.
func (s *ProposalService) SetWriter(writer ports.DecisionWriter) { s.drafts.writer = writer }

// SetFiles wires the storage the files are taken from; call it before serving.
func (s *ProposalService) SetFiles(files ports.FilesResolver) { s.files = files }

// SetHold wires the lock on the storage connection; call it before serving.
func (s *ProposalService) SetHold(hold ports.StorageHold) { s.hold = hold }

// ProposalInput is what a person sent with «Запропонувати текст».
type ProposalInput struct {
	Description *string // «Ваш опис» as it stands in the form
	TemplateID  *uuid.UUID
	Refine      *Refinement
	// StorageConnected says whether the association has a document storage; it is needed only with files.
	StorageConnected bool
}

// Refinement is what «Оновити пропозицію» adds (AC-97).
type Refinement struct {
	ProposalID uuid.UUID
	Answers    []RefinementAnswer
	Change     *string
}

// RefinementAnswer answers the clarification at the index.
type RefinementAnswer struct {
	Clarification int
	Text          string
}

type proposalFile struct {
	label    string
	document uuid.UUID
	fileID   uuid.UUID
	record   ports.FileRecord
}

// proposalJob is one proposal the first step let through.
type proposalJob struct {
	id, association, item uuid.UUID
	writer                ports.DecisionWriter
	store                 ports.Files
	files                 []proposalFile
	request               ports.WriteRequest
	source                domain.ProposalSource
}

// Propose asks the model for the texts of the item and keeps the checked answer; no wording and no revision changes
// (AC-84). As a reading it goes on when the client is gone, so a paid answer is not lost.
func (s *ProposalService) Propose(ctx context.Context, association, protocolID, itemID uuid.UUID, in ProposalInput) (ports.ItemProposal, error) {
	writer := s.drafts.writer
	if writer == nil {
		return ports.ItemProposal{}, &domain.DomainError{Code: domain.CodeReadingUnavailable}
	}
	detached := context.WithoutCancel(ctx)
	ctx, cancel := context.WithTimeout(detached, readTimeout)
	defer cancel()

	job, err := s.start(ctx, writer, association, protocolID, itemID, in)
	if err != nil {
		return ports.ItemProposal{}, err
	}
	began := time.Now()
	outcome := s.ask(ctx, job)
	outcome.Duration = time.Since(began)

	ctx, cancelRecord := context.WithTimeout(detached, recordTimeout)
	defer cancelRecord()
	out, err := s.finish(ctx, job, outcome)
	if err != nil {
		return ports.ItemProposal{}, err
	}
	if outcome.ErrorClass != "" {
		return ports.ItemProposal{}, modelFailed(outcome.ErrorClass)
	}
	return out, nil
}

// modelFailed is the answer to a request the model or the storage failed (AC-74).
func modelFailed(class ports.ReadErrorClass) error {
	switch class {
	case ports.ReadRefused, ports.ReadRequest:
		return &domain.DomainError{Code: domain.CodeReadingRefused}
	case readStorage:
		return &domain.DomainError{Code: domain.CodeStorageUnavailable}
	case ports.ReadTimeout:
		return &domain.DomainError{Code: domain.CodeReadingTimeout}
	}
	return &domain.DomainError{Code: domain.CodeReadingUnavailable}
}

// start checks the member, the item, the input and the limits and records the proposal as started.
func (s *ProposalService) start(ctx context.Context, writer ports.DecisionWriter, association, protocolID, itemID uuid.UUID,
	in ProposalInput,
) (job proposalJob, err error) {
	job = proposalJob{id: newID(), association: association, item: itemID, writer: writer}
	d := s.drafts
	err = db.InScope(ctx, func(ctx context.Context) error {
		if _, _, err := holdStorage(ctx, s.hold, association); err != nil {
			return err
		}
		by, err := d.member(ctx, association)
		if err != nil {
			return err
		}
		rec, i, err := d.item(ctx, association, protocolID, itemID)
		if err != nil {
			return err
		}
		if domain.ProtocolState(rec.State) != domain.ProtocolDraft {
			return errOutOfDraft()
		}
		item := rec.Items[i]
		cur, texts, err := currentWording(item)
		if err != nil {
			return err
		}

		comment, issues := typedLine("/description", in.Description, nil)
		var (
			earlier *ports.EarlierProposal
			rounds  []domain.PersonRound
			refined *uuid.UUID // the template of the proposal being refined
		)
		// A refinement keeps the template, and so the share, of what it refines unless the person picks one.
		picked, noTemplate := in.TemplateID, false
		labels := map[string]string{} // link id to D1, D2
		for n, l := range item.Links {
			labels[l.ID.String()] = fmt.Sprintf("D%d", n+1)
		}
		if r := in.Refine; r != nil {
			offered, err := d.protocols.OfferedProposals(ctx, association, protocolID)
			if err != nil {
				return err
			}
			p, ok := offered[itemID]
			if !ok || p.ID != r.ProposalID || !restsOnLinks(p, item) {
				return &domain.DomainError{Code: domain.CodeProposalOutdated}
			}
			var round domain.PersonRound
			round.Change, issues = typedLine("/refine/change", r.Change, issues)
			for n, a := range r.Answers {
				if a.Clarification < 0 || a.Clarification >= len(p.Clarifications) {
					issues = append(issues, domain.FieldIssue{
						Pointer: fmt.Sprintf("/refine/answers/%d/clarification", n), Detail: "is not a question of the proposal",
					})
					continue
				}
				var text string
				text, issues = typedLine(fmt.Sprintf("/refine/answers/%d/text", n), &a.Text, issues)
				if text != "" {
					round.Answers = append(round.Answers, domain.PersonAnswer{Question: p.Clarifications[a.Clarification], Answer: text})
				}
			}
			if round.Change == "" && len(round.Answers) == 0 && len(issues) == 0 {
				issues = append(issues, domain.FieldIssue{Pointer: "/refine/change", Detail: "an answer or a wish is required"})
			}
			earlier, rounds, refined = earlierOf(p, labels), domain.AddRound(p.Rounds, round), p.TemplateID
			if picked == nil {
				// None stays none: it may be of a deleted one, and another building's areas must not replace it.
				picked, noTemplate = p.TemplateID, p.TemplateID == nil
			}
		}
		var templates []domain.LabelledTemplate
		if !noTemplate {
			if templates, err = s.labelledTemplates(ctx, association, picked); err != nil {
				return err
			}
		}
		if in.TemplateID != nil && len(templates) == 0 {
			issues = append(issues, domain.FieldIssue{Pointer: "/template_id", Detail: "is not a template of this association"})
		}
		for _, t := range templates {
			if refined != nil && t.Template.ID == *refined {
				earlier.Template = t.Label
			}
		}
		if len(issues) > 0 {
			return &domain.CodedFieldsError{Fields: issues}
		}

		invalid := &domain.DomainError{Code: domain.CodeProposalInputInvalid}
		if len(item.Links) == 0 && comment == "" || len(item.Links) > maxProposalFiles {
			return invalid
		}
		var (
			documents []domain.LabelledDocument
			bytes     int64
		)
		for _, l := range item.Links {
			versions, err := d.documents.Versions(ctx, association, l.DocumentID)
			if err != nil {
				return err
			}
			if len(versions) == 0 {
				return domain.ErrDocumentNotFound // unlinked and deleted since the protocol was read
			}
			doc, record, err := s.withFile(ctx, association, versions[len(versions)-1].ID) // oldest first
			if err != nil {
				return err
			}
			bytes += record.Size
			label := labels[l.ID.String()]
			documents = append(documents, domain.LabelledDocument{Label: label, Link: l.ID.String(), Card: doc.Card})
			job.files = append(job.files, proposalFile{label: label, document: doc.ID, fileID: doc.File.ID, record: record})
		}
		if bytes > maxProposalBytes {
			return invalid
		}
		if len(job.files) > 0 {
			if !in.StorageConnected {
				return &domain.DomainError{Code: domain.CodeDriveNotConnected}
			}
			if job.store, err = resolveFiles(ctx, s.files, association); err != nil {
				return err
			}
		}
		meeting, err := d.meetings.Get(ctx, association, rec.MeetingID)
		if err != nil {
			return err
		}
		name := ""
		if cur.Subject != nil {
			name = strings.TrimSpace(*cur.Subject)
		}
		date := kyivday.Today(meeting.HeldAt)
		job.source = domain.ProposalSource{
			Documents: documents, Templates: templates, HasName: name != "", Comment: comment, Rounds: rounds,
		}
		job.request = ports.WriteRequest{
			Documents: withoutIDs(documents), Name: name, Comment: comment,
			Report: domain.PiecesOf(texts.Report, labels), Motion: domain.PiecesOf(texts.Motion, labels),
			Decision: domain.PiecesOf(texts.Decision, labels), MeetingDate: &date,
			Templates: withoutTemplateIDs(templates), Earlier: earlier, Rounds: rounds,
		}

		// Counted under the lock of readings: neither two proposals of an item nor the hundredth request can pass twice.
		count, err := d.documents.LockAndCountReadings(ctx, association)
		if err != nil {
			return err
		}
		running, err := d.protocols.ProposalRunning(ctx, association, itemID)
		if err != nil {
			return err
		}
		if running {
			return &domain.DomainError{Code: domain.CodeProposalInProgress}
		}
		if count >= readingsPerDay {
			return &domain.DomainError{Code: domain.CodeReadingLimitReached}
		}
		return d.protocols.StartProposal(ctx, association, ports.NewProposal{
			ID: job.id, ItemID: itemID, TemplateID: in.TemplateID, Model: writer.Model(), Rounds: rounds, ByMemberID: by,
		})
	})
	return job, err
}

// withFile is the document and the record of its file.
func (s *ProposalService) withFile(ctx context.Context, association, id uuid.UUID) (ports.LibraryDocument, ports.FileRecord, error) {
	doc, ok, err := s.drafts.documents.Get(ctx, association, id)
	if err != nil {
		return doc, ports.FileRecord{}, err
	}
	if !ok {
		return doc, ports.FileRecord{}, domain.ErrDocumentNotFound
	}
	record, err := s.catalog.Find(ctx, association, doc.File.ID)
	if errors.Is(err, ports.ErrFileNotFound) { // deleted with its file since it was read
		err = domain.ErrDocumentNotFound
	}
	return doc, record, err
}

// typedLine is what a person typed, trimmed; "" for nil.
func typedLine(pointer string, v *string, issues []domain.FieldIssue) (string, []domain.FieldIssue) {
	if v == nil {
		return "", issues
	}
	if strings.ContainsRune(*v, 0) {
		issues = append(issues, domain.FieldIssue{Pointer: pointer, Detail: "must not contain the NUL character"})
	}
	return strings.TrimSpace(*v), issues
}

// labelledTemplates are the picked template, none when the association has no such one, or all of them (AC-91).
func (s *ProposalService) labelledTemplates(ctx context.Context, association uuid.UUID, picked *uuid.UUID) ([]domain.LabelledTemplate, error) {
	templates, err := s.templates.List(ctx, association)
	if err != nil {
		return nil, err
	}
	var out []domain.LabelledTemplate
	for _, t := range templates {
		if picked != nil && t.ID != *picked {
			continue
		}
		l := domain.LabelledTemplate{Label: fmt.Sprintf("T%d", len(out)+1), Template: t.DecisionTemplate}
		if t.Basis != nil {
			l.BasisNumber, l.BasisDate = t.Basis.Card.Number, t.Basis.Card.DocumentDate
		}
		out = append(out, l)
	}
	return out, nil
}

// withoutIDs keeps of the documents what a model is told: the label and the values of the card.
func withoutIDs(documents []domain.LabelledDocument) []domain.LabelledDocument {
	out := make([]domain.LabelledDocument, len(documents))
	for i, d := range documents {
		c := d.Card
		c.ReadingID = nil
		for _, a := range []*domain.Amount{&c.Net, &c.VAT, &c.Total} {
			a.ConfirmedBy, a.ConfirmedAt = nil, nil
		}
		out[i] = domain.LabelledDocument{Label: d.Label, Card: c}
	}
	return out
}

func withoutTemplateIDs(templates []domain.LabelledTemplate) []domain.LabelledTemplate {
	out := slices.Clone(templates)
	for i := range out {
		t := &out[i].Template
		t.ID, t.ChangedByMemberID, t.BasisDocumentID = [16]byte{}, [16]byte{}, nil
	}
	return out
}

// earlierOf writes the proposal being refined the way the model wrote it.
func earlierOf(p ports.ItemProposal, labels map[string]string) *ports.EarlierProposal {
	out := &ports.EarlierProposal{Clarifications: p.Clarifications}
	for _, q := range p.Questions {
		raw := domain.RawQuestion{
			Documents: []string{}, Report: domain.WithoutOpening(domain.PiecesOf(q.Texts.Report, labels)),
			Motion: domain.PiecesOf(q.Texts.Motion, labels), Decision: domain.PiecesOf(q.Texts.Decision, labels),
		}
		for _, link := range q.Documents {
			raw.Documents = append(raw.Documents, labels[link])
		}
		if q.Name != nil {
			raw.Name = *q.Name
		}
		out.Questions = append(out.Questions, raw)
	}
	return out
}

// restsOnLinks reports whether the item still has every document the proposal rests on (AC-93).
func restsOnLinks(p ports.ItemProposal, item ports.AgendaItemRecord) bool {
	for _, q := range p.Questions {
		for _, id := range q.Documents {
			if !slices.ContainsFunc(item.Links, func(l ports.ItemDocumentRecord) bool { return l.ID.String() == id }) {
				return false
			}
		}
	}
	return true
}

// ask takes the files, asks the model and checks its answer, outside any transaction. No error text leaves it.
func (s *ProposalService) ask(ctx context.Context, job proposalJob) ports.ProposalOutcome {
	request := job.request
	request.Files = make([]ports.WriteFile, len(job.files))
	var g errgroup.Group
	g.SetLimit(proposalDownloads)
	for i, f := range job.files {
		g.Go(func() error {
			data, err := readStored(ctx, job.store, f.fileID, f.record)
			if err != nil {
				logUnreadFile(ctx, job.association, f.document, f.fileID, err)
				return err
			}
			request.Files[i] = ports.WriteFile{Label: f.label, MediaType: f.record.MediaType, Data: data}
			return nil
		})
	}
	if g.Wait() != nil {
		return ports.ProposalOutcome{ErrorClass: readStorage}
	}
	written, err := job.writer.Write(ctx, request)
	if err != nil {
		failed, ok := errors.AsType[*ports.ReadError](err)
		if !ok {
			return ports.ProposalOutcome{ErrorClass: ports.ReadProvider}
		}
		return ports.ProposalOutcome{ErrorClass: failed.Class, InputTokens: tokens(failed.InputTokens), OutputTokens: tokens(failed.OutputTokens)}
	}
	out := ports.ProposalOutcome{InputTokens: tokens(written.InputTokens), OutputTokens: tokens(written.OutputTokens)}
	p, err := domain.CheckAnswer(written.Answer, job.source)
	if err != nil {
		out.ErrorClass = ports.ReadMalformed
		return out
	}
	if p.TemplateID != nil {
		out.TemplateID = new(uuid.UUID(*p.TemplateID))
	}
	out.Questions, out.Clarifications = p.Questions, p.Clarifications
	return out
}

// finish records the outcome. An item deleted meanwhile took the row with it: ErrAgendaItemNotFound.
func (s *ProposalService) finish(ctx context.Context, job proposalJob, outcome ports.ProposalOutcome) (out ports.ItemProposal, err error) {
	err = db.InScope(ctx, func(ctx context.Context) error {
		finished, template, ok, err := s.drafts.protocols.FinishProposal(ctx, job.association, job.id, outcome)
		if err != nil {
			return err
		}
		if !ok {
			return ErrAgendaItemNotFound
		}
		out = ports.ItemProposal{
			ID: job.id, TemplateID: template, Questions: outcome.Questions, Clarifications: outcome.Clarifications, FinishedAt: finished,
		}
		return nil
	})
	class := string(outcome.ErrorClass)
	if class == "" {
		class = "succeeded"
	}
	ids := []any{"proposal_id", job.id, "agenda_item_id", job.item, "association_id", job.association}
	slog.InfoContext(ctx, "item text proposal finished", append(ids,
		"class", class, "duration_ms", outcome.Duration.Milliseconds(),
		"input_tokens", outcome.InputTokens, "output_tokens", outcome.OutputTokens, "model", job.writer.Model(),
		"files", len(job.files), "questions", len(outcome.Questions))...)
	if err != nil && !errors.Is(err, ErrAgendaItemNotFound) {
		slog.ErrorContext(ctx, "record an item text proposal failed", ids...)
	}
	return out, err
}

// Reject stops offering the proposal; rejecting it again changes nothing (AC-84).
func (s *ProposalService) Reject(ctx context.Context, association, protocolID, itemID, proposalID uuid.UUID) error {
	if _, err := s.drafts.member(ctx, association); err != nil {
		return err
	}
	rec, _, err := s.drafts.item(ctx, association, protocolID, itemID)
	if err != nil {
		return err
	}
	// Only a чернетка offers proposals: out of it there is none to reject, and nothing changes (AC-103).
	if domain.ProtocolState(rec.State) != domain.ProtocolDraft {
		return ErrProposalNotFound
	}
	ok, err := s.drafts.protocols.RejectProposal(ctx, association, itemID, proposalID)
	if err == nil && !ok {
		err = ErrProposalNotFound
	}
	return err
}

// Apply takes a proposal of several questions, all or nothing (AC-89): the first becomes the wording of the item, the
// others new items right after it, with their documents moved. It runs on the transaction in ctx.
//
// Lock order: the documents in id order, then the protocol, as LinkDocuments takes them.
func (s *ProposalService) Apply(ctx context.Context, association, protocolID, itemID, proposalID uuid.UUID, revision int) (ProtocolView, error) {
	d := s.drafts
	rec, i, err := d.item(ctx, association, protocolID, itemID)
	if err != nil {
		return ProtocolView{}, err
	}
	var moved []uuid.UUID // links of the item that now belong to the new items alone
	unlink := func() error {
		for _, link := range moved {
			if err := d.protocols.Unlink(ctx, association, itemID, link); err != nil {
				return err
			}
		}
		return nil
	}
	return d.change(ctx, association, &rec, revision, func(c draftChange) error {
		item := rec.Items[i]
		documents := make([]uuid.UUID, len(item.Links))
		for n, l := range item.Links {
			documents[n] = l.DocumentID
		}
		slices.SortFunc(documents, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
		for _, id := range documents {
			if _, err := d.documents.Lock(ctx, association, id); err != nil {
				return err
			}
		}
		offered, err := d.protocols.OfferedProposals(ctx, association, protocolID)
		if err != nil {
			return err
		}
		p, ok := offered[itemID]
		if !ok || p.ID != proposalID || len(p.Questions) < 2 || !restsOnLinks(p, item) {
			return &domain.DomainError{Code: domain.CodeProposalOutdated}
		}
		added := len(p.Questions) - 1
		if nextPosition(rec)+added-1 > math.MaxInt16 {
			return errOutOfDraft() // the positions are full
		}
		// The new items keep the sample of the one they came from, unless it is gone.
		sample := item.TemplateID
		if sample != nil {
			_, held, err := d.templates.Hold(ctx, association, *sample)
			if err != nil {
				return err
			}
			if !held {
				sample = nil
			}
		}
		// The protocol's row is locked here, before the items are written: a stale revision changes nothing.
		if err := d.protocols.MakeRoom(ctx, association, protocolID, revision, item.Position, added); err != nil {
			return err
		}
		cur, _, err := currentWording(item)
		if err != nil {
			return err
		}

		first := p.Questions[0]
		subject := cur.Subject
		if subject == nil || strings.TrimSpace(*subject) == "" {
			subject = first.Name
		}
		version, err := newWording(c, subject, cur.Description, first.Texts, &p.ID)
		if err != nil {
			return err
		}
		rec.Items[i].Versions = append(rec.Items[i].Versions, version)

		for n, q := range p.Questions[1:] {
			next := ports.AgendaItemRecord{ID: newID(), TemplateID: sample, Position: item.Position + n + 1, CreatedByMemberID: &c.by}
			links := map[string]string{} // the item's link to the new item's
			for _, l := range item.Links {
				old := l.ID.String()
				if !slices.Contains(q.Documents, old) {
					continue
				}
				link := ports.ItemDocumentRecord{ID: newID(), DocumentID: l.DocumentID, CreatedByMemberID: c.by}
				next.Links = append(next.Links, link)
				links[old] = link.ID.String()
				if !slices.Contains(first.Documents, old) && !slices.Contains(moved, l.ID) {
					moved = append(moved, l.ID)
				}
			}
			texts := domain.Texts{
				Report: relinked(q.Texts.Report, links), Motion: relinked(q.Texts.Motion, links),
				Decision: relinked(q.Texts.Decision, links),
			}
			version, err := newWording(c, q.Name, nil, texts, &p.ID)
			if err != nil {
				return err
			}
			next.Versions = []ports.AgendaItemVersionRecord{version}
			rec.Items = append(rec.Items, next)
		}
		return nil
	}, unlink)
}

// relinked is the fragments with the links of the documents renamed, in values and in the terms of sums.
func relinked(fragments []domain.Fragment, links map[string]string) []domain.Fragment {
	out := slices.Clone(fragments)
	for i := range out {
		f := &out[i]
		if f.Document != "" {
			f.Document = links[strings.ToLower(f.Document)]
		}
		if f.Computed != nil {
			c := *f.Computed
			c.Terms = slices.Clone(c.Terms)
			for n := range c.Terms {
				c.Terms[n].Document = links[strings.ToLower(c.Terms[n].Document)]
			}
			f.Computed = &c
		}
	}
	return out
}

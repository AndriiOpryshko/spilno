package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// ErrProtocolNotFound is returned when the association has no protocol with the id.
var ErrProtocolNotFound = errors.New("protocol not found")

// DraftService opens protocol drafts from справи and reads protocols (sad Flow 1); every call runs on the
// transaction in ctx.
type DraftService struct {
	protocols ports.ProtocolRepository
	meetings  ports.MeetingRepository
	cases     ports.CaseRepository
	documents ports.DocumentRepository
	settings  *SettingsService
	roster    ports.RosterReader
	actor     ports.RosterWriter
	now       func() time.Time
	writer    ports.DecisionWriter // nil: proposing is off
}

func NewDraftService(protocols ports.ProtocolRepository, meetings ports.MeetingRepository, cases ports.CaseRepository,
	documents ports.DocumentRepository, settings *SettingsService, roster ports.RosterReader, actor ports.RosterWriter,
) *DraftService {
	return &DraftService{
		protocols: protocols, meetings: meetings, cases: cases, documents: documents, settings: settings, roster: roster, actor: actor,
		now: time.Now,
	}
}

// ProtocolView is a protocol with what the draft shows beside it (AC-03): its meeting and the meeting's
// date, the roster in force on that date and the documents of the справи behind its items.
type ProtocolView struct {
	Protocol    ports.ProtocolRecord
	Meeting     domain.Meeting
	MeetingDate time.Time // midnight UTC of the Europe/Kyiv calendar date of the meeting
	Roster      []ports.RosterEntry
	Documents   []ports.CaseDocumentRecord
	// ItemDocuments are the documents each agenda item rests on, by the item's id (ADR-0020).
	ItemDocuments map[uuid.UUID][]ItemDocument
	BeforePDF     []domain.PDFIssue // empty outside draft
	pdfInput      domain.PDFInput   // what BeforePDF looked at; the PDF is built from it
	// Proposals are those a чернетка offers, by the item's id; Outdated are the items whose proposal lost a document
	// (AC-93). ProposingAvailable says a model is configured.
	Proposals          map[uuid.UUID]ports.ItemProposal
	Outdated           map[uuid.UUID]bool
	ProposingAvailable bool
}

// AddFromCase opens the meeting's draft with the справа as its first agenda item or, when the meeting has
// a draft already, adds the справа to it as a new item (AC-03c); a справа already on it changes nothing.
// It returns domain.ErrMeetingNotFound or domain.ErrCaseNotFound for what the association lacks,
// *domain.CodedFieldsError governance.settings_missing while the settings are incomplete (AC-42) and
// *domain.DomainError governance.protocol_locked when the meeting's protocol is signed,
// governance.transition_not_allowed while it is out of draft and governance.draft_revision_conflict when
// another write changed it meanwhile.
func (s *DraftService) AddFromCase(ctx context.Context, association, meetingID, caseID uuid.UUID) (ProtocolView, error) {
	meeting, err := s.meetings.Get(ctx, association, meetingID)
	if err != nil {
		return ProtocolView{}, err
	}
	c, ok, err := s.cases.Get(ctx, association, caseID)
	if err != nil {
		return ProtocolView{}, err
	}
	if !ok {
		return ProtocolView{}, domain.ErrCaseNotFound
	}
	if _, err := s.settings.Current(ctx, association); err != nil {
		return ProtocolView{}, err
	}
	by, err := s.member(ctx, association)
	if err != nil {
		return ProtocolView{}, err
	}
	at := s.now().UTC()

	rec, found, err := s.protocols.OpenForMeeting(ctx, association, meetingID)
	if err != nil {
		return ProtocolView{}, err
	}
	if !found {
		rec, err = newDraft(meetingID, &c.ID, &c.Title, by, at)
		if err != nil {
			return ProtocolView{}, err
		}
		if err := s.createNumbered(ctx, association, &rec); err != nil {
			return ProtocolView{}, err
		}
		return s.Get(ctx, association, rec.ID)
	}
	expected := rec.Revision
	p, eff, err := edit(rec, expected, by, at)
	if err != nil {
		return ProtocolView{}, err
	}
	for _, it := range rec.Items {
		if it.CaseID != nil && *it.CaseID == caseID {
			return s.view(ctx, association, rec, meeting)
		}
	}
	if eff != (domain.Effects{}) {
		return ProtocolView{}, errOutOfDraft()
	}
	rec.State, rec.Revision = string(p.State()), p.Revision()
	for _, tr := range p.Transitions() {
		from := string(tr.From)
		rec.Transitions = append(rec.Transitions, ports.TransitionRecord{
			ID: newID(), From: &from, To: string(tr.To), Revision: tr.Revision, ActorMemberID: &by, At: tr.At,
		})
	}
	item, err := newItem(&c.ID, &c.Title, nextPosition(rec), rec.Revision, by)
	if err != nil {
		return ProtocolView{}, err
	}
	rec.Items = append(rec.Items, item)
	if err := s.protocols.Save(ctx, association, rec, expected); err != nil {
		return ProtocolView{}, err
	}
	return s.Get(ctx, association, rec.ID)
}

// createNumbered stores the new draft with the next number (AC-100).
func (s *DraftService) createNumbered(ctx context.Context, association uuid.UUID, rec *ports.ProtocolRecord) error {
	number, err := s.takeNumber(ctx, association)
	if err != nil {
		return err
	}
	rec.Number = &number
	return s.protocols.Create(ctx, association, *rec)
}

// edit runs the protocol guard for a content change of rec made by a writer who read it at expectedRevision.
// A non-zero Effects means the change would take the protocol out of the state it is in.
func edit(rec ports.ProtocolRecord, expectedRevision int, by uuid.UUID, at time.Time) (*domain.Protocol, domain.Effects, error) {
	number := 0
	if rec.Number != nil {
		number = *rec.Number
	}
	p := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, number)
	eff, err := p.Edit(expectedRevision, by.String(), at)
	return p, eff, err
}

// errOutOfDraft refuses a change to a protocol out of draft: the way back is «Повернути до формування», which closes
// the poll round and voids the PDF (AC-103).
func errOutOfDraft() error { return &domain.DomainError{Code: domain.CodeTransitionDenied} }

// Get returns the protocol with its meeting, roster in force and documents; ErrProtocolNotFound when the
// association has none with the id.
func (s *DraftService) Get(ctx context.Context, association, id uuid.UUID) (ProtocolView, error) {
	rec, ok, err := s.protocols.Get(ctx, association, id)
	if err != nil {
		return ProtocolView{}, err
	}
	if !ok {
		return ProtocolView{}, ErrProtocolNotFound
	}
	meeting, err := s.meetings.Get(ctx, association, rec.MeetingID)
	if err != nil {
		return ProtocolView{}, err
	}
	return s.view(ctx, association, rec, meeting)
}

// Delete removes a чернетка for good (AC-44); its meeting and справи stay. ErrProtocolNotFound when the association
// has none with the id, *domain.DomainError governance.protocol_not_deletable when it is not a draft or ever had a PDF
// or a poll round, governance.draft_revision_conflict when it changed since expectedRevision. The last number given
// is given back.
func (s *DraftService) Delete(ctx context.Context, association, id uuid.UUID, expectedRevision int) error {
	rec, ok, err := s.protocols.Get(ctx, association, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrProtocolNotFound
	}
	if domain.ProtocolState(rec.State) != domain.ProtocolDraft {
		return &domain.DomainError{Code: domain.CodeProtocolNotDeletable}
	}
	by, err := s.member(ctx, association)
	if err != nil {
		return err
	}
	// The register before the protocol, as everywhere. A number that changed meanwhile raised the revision.
	_, next, err := s.lockRegister(ctx, association)
	if err != nil {
		return err
	}
	if err := s.protocols.DeleteDraft(ctx, association, id, expectedRevision); err != nil {
		return err
	}
	if rec.Number != nil && *rec.Number == next-1 {
		if err := s.settings.repo.SetRegister(ctx, association, next-1); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "protocol draft deleted", "protocol_id", id, "member_id", by)
	return nil
}

func (s *DraftService) view(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord, meeting domain.Meeting) (ProtocolView, error) {
	v := ProtocolView{Protocol: rec, Meeting: meeting, MeetingDate: kyivday.Today(meeting.HeldAt)}
	var after *ports.EntryKey
	for {
		page, err := s.roster.ListEntries(ctx, association, &v.MeetingDate, after, MaxPageSize)
		if err != nil {
			return ProtocolView{}, err
		}
		v.Roster = append(v.Roster, page...)
		if len(page) < MaxPageSize {
			break
		}
		last := page[len(page)-1]
		after = &ports.EntryKey{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	// The ревізор is on the roster, not on the board.
	v.Roster = slices.DeleteFunc(v.Roster, func(e ports.RosterEntry) bool { return e.Entry.Position == domain.PositionAuditor })
	for _, it := range rec.Items {
		if it.CaseID == nil {
			continue
		}
		docs, err := s.cases.Documents(ctx, association, *it.CaseID)
		if err != nil {
			return ProtocolView{}, err
		}
		v.Documents = append(v.Documents, docs...)
	}
	if err := s.pageOf(ctx, association, &v); err != nil {
		return ProtocolView{}, err
	}
	v.ProposingAvailable = s.writer != nil
	if domain.ProtocolState(rec.State) != domain.ProtocolDraft {
		return v, nil
	}
	offered, err := s.protocols.OfferedProposals(ctx, association, rec.ID)
	if err != nil {
		return ProtocolView{}, err
	}
	v.Proposals, v.Outdated = map[uuid.UUID]ports.ItemProposal{}, map[uuid.UUID]bool{}
	for _, it := range rec.Items {
		p, ok := offered[it.ID]
		switch {
		case !ok:
		case restsOnLinks(p, it):
			v.Proposals[it.ID] = p
		default:
			v.Outdated[it.ID] = true
		}
	}
	return v, nil
}

// ProtocolPage is one slice of the newest-first protocol listing.
type ProtocolPage struct {
	Items []ports.ProtocolSummary
	// NextCursor resumes the listing after Items; empty on the last page.
	NextCursor string
}

// List returns up to limit protocols after cursor, newest first, in state when it is set. A limit outside
// 1..MaxPageSize falls back like the meeting listing; a cursor not issued here is ErrInvalidCursor.
func (s *DraftService) List(ctx context.Context, association uuid.UUID, state *string, limit int, cursor string) (ProtocolPage, error) {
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
			return ProtocolPage{}, err
		}
		after = &key
	}
	// One extra row tells whether another page follows.
	items, err := s.protocols.List(ctx, association, state, after, limit+1)
	if err != nil {
		return ProtocolPage{}, err
	}
	page := ProtocolPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = encodeCursor(ports.MeetingKey{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}

// member is the roster entry of the signed-in член правління.
func (s *DraftService) member(ctx context.Context, association uuid.UUID) (uuid.UUID, error) {
	id, ok, err := s.actor.ActorEntryID(ctx, association, kyivday.Today(s.now()))
	if err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, errors.New("the signed-in person has no current roster entry")
	}
	return id, nil
}

// newDraft is a draft at revision 1 with one item, and its creation transition.
func newDraft(meetingID uuid.UUID, caseID *uuid.UUID, subject *string, by uuid.UUID, at time.Time) (ports.ProtocolRecord, error) {
	p := domain.NewProtocol(by.String(), at)
	item, err := newItem(caseID, subject, 1, p.Revision(), by)
	if err != nil {
		return ports.ProtocolRecord{}, err
	}
	return ports.ProtocolRecord{
		ID: newID(), MeetingID: meetingID, State: string(p.State()), Revision: p.Revision(),
		CreatedByMemberID: by, CreatedAt: at,
		Transitions: []ports.TransitionRecord{{
			ID: newID(), To: string(p.State()), Revision: p.Revision(), ActorMemberID: &by, At: at,
		}},
		Items: []ports.AgendaItemRecord{item},
	}, nil
}

// newItem is an agenda item whose first wording has the subject, nil for an empty item, and no text; caseID is the
// справа it came from, if any.
func newItem(caseID *uuid.UUID, subject *string, position, revision int, by uuid.UUID) (ports.AgendaItemRecord, error) {
	fragments, err := json.Marshal([]any{})
	if err != nil {
		return ports.AgendaItemRecord{}, err
	}
	return ports.AgendaItemRecord{
		ID: newID(), CaseID: caseID, Position: position, CreatedByMemberID: &by,
		Versions: []ports.AgendaItemVersionRecord{{
			// A zero At is Postgres now(): wordings are ordered and compared with card revisions on that clock.
			ID: newID(), ProtocolRevision: revision, Subject: subject, Fragments: fragments, AuthorMemberID: &by,
		}},
	}, nil
}

// nextPosition is the position after the last agenda item.
func nextPosition(rec ports.ProtocolRecord) int {
	position := 0
	for _, it := range rec.Items {
		position = max(position, it.Position)
	}
	return position + 1
}

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

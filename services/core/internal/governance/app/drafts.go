package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	templates ports.TemplateRepository
	settings  *SettingsService
	roster    ports.RosterReader
	actor     ports.RosterWriter
	now       func() time.Time
	writer    ports.DecisionWriter // nil: proposing is off
}

func NewDraftService(protocols ports.ProtocolRepository, meetings ports.MeetingRepository, cases ports.CaseRepository,
	documents ports.DocumentRepository, templates ports.TemplateRepository, settings *SettingsService, roster ports.RosterReader,
	actor ports.RosterWriter,
) *DraftService {
	return &DraftService{
		protocols: protocols, meetings: meetings, cases: cases, documents: documents, templates: templates, settings: settings, roster: roster, actor: actor,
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
	// MembersNotVoted is of the open round; nil when there is none.
	MembersNotVoted *int
	Documents       []ports.CaseDocumentRecord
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
		if err := s.protocols.Create(ctx, association, rec); err != nil {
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
// or a poll round, governance.draft_revision_conflict when it changed since expectedRevision.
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
	if err := s.protocols.DeleteDraft(ctx, association, id, expectedRevision); err != nil {
		return err
	}
	slog.InfoContext(ctx, "protocol draft deleted", "protocol_id", id, "member_id", by)
	return nil
}

// membersNotVoted counts the members of the board in force today, who alone may vote, without a vote on some item of
// the open round; nil when no round is open.
func (s *DraftService) membersNotVoted(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord) (*int, error) {
	i := slices.IndexFunc(rec.PollRounds, func(r ports.PollRoundRecord) bool { return r.ClosedAt == nil })
	if i < 0 {
		return nil, nil
	}
	board, err := s.board(ctx, association, kyivday.Today(s.now()))
	if err != nil {
		return nil, err
	}
	voted := map[[2]string]bool{}
	for _, v := range rec.PollRounds[i].Votes {
		voted[[2]string{v.MemberID, v.ItemID}] = true
	}
	n := 0
	for _, e := range board {
		if slices.ContainsFunc(rec.Items, func(it ports.AgendaItemRecord) bool { return !voted[[2]string{e.ID.String(), it.ID.String()}] }) {
			n++
		}
	}
	return &n, nil
}

// votedBoard is the board as voted, with the names frozen then: a later date or edit of the roster changes neither
// what the PDF says nor what the page shows (AC-116).
func (s *DraftService) votedBoard(ctx context.Context, association, protocol uuid.UUID) ([]ports.RosterEntry, error) {
	raw, err := s.protocols.Frozen(ctx, association, protocol)
	if err != nil {
		return nil, fmt.Errorf("protocol %s: frozen content: %w", protocol, err)
	}
	var voted domain.Printed
	if err := json.Unmarshal(raw, &voted); err != nil {
		return nil, fmt.Errorf("protocol %s: frozen content: %w", protocol, err)
	}
	out := make([]ports.RosterEntry, 0, len(voted.Board))
	for _, m := range voted.Board {
		e, ok, err := s.roster.Entry(ctx, association, m.ID)
		if err != nil {
			return nil, err
		}
		if ok {
			e.Entry.FullName = m.FullName
			out = append(out, e)
		}
	}
	return out, nil
}

// board is the board in force on date; the ревізор is on the roster, not on the board.
func (s *DraftService) board(ctx context.Context, association uuid.UUID, date time.Time) ([]ports.RosterEntry, error) {
	var (
		out   []ports.RosterEntry
		after *ports.EntryKey
	)
	for {
		page, err := s.roster.ListEntries(ctx, association, &date, after, MaxPageSize)
		if err != nil {
			return nil, err
		}
		out = append(out, page...)
		if len(page) < MaxPageSize {
			break
		}
		last := page[len(page)-1]
		after = &ports.EntryKey{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return slices.DeleteFunc(out, func(e ports.RosterEntry) bool { return e.Entry.Position == domain.PositionAuditor }), nil
}

func (s *DraftService) view(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord, meeting domain.Meeting) (ProtocolView, error) {
	v := ProtocolView{Protocol: rec, Meeting: meeting, MeetingDate: kyivday.Today(meeting.HeldAt)}
	var err error
	state := domain.ProtocolState(rec.State)
	if (state == domain.ProtocolReadyForVote || state == domain.ProtocolReadyForSigning) && len(rec.PollRounds) > 0 {
		v.Roster, err = s.votedBoard(ctx, association, rec.ID)
	} else {
		v.Roster, err = s.board(ctx, association, v.MeetingDate)
	}
	if err != nil {
		return ProtocolView{}, err
	}
	if v.MembersNotVoted, err = s.membersNotVoted(ctx, association, rec); err != nil {
		return ProtocolView{}, err
	}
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

// List returns up to limit protocols after cursor, newest first, in state when it is set and matching the
// filter. A limit outside 1..MaxPageSize falls back like the meeting listing; a cursor not issued here is
// ErrInvalidCursor, a broken filter *domain.CodedFieldsError.
func (s *DraftService) List(ctx context.Context, association uuid.UUID, state *string, f ports.RegistryFilter, limit int, cursor string) (ProtocolPage, error) {
	if err := validateFilter(f); err != nil {
		return ProtocolPage{}, err
	}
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
	items, err := s.protocols.List(ctx, association, state, f, after, limit+1)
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

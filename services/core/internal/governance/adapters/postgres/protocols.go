package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// Protocols stores protocol aggregates on the transaction in ctx (ADR-0009, ADR-0015).
type Protocols struct{}

var _ ports.ProtocolRepository = Protocols{}

func NewProtocols() Protocols { return Protocols{} }

func (Protocols) Create(ctx context.Context, association uuid.UUID, p ports.ProtocolRecord) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	if err := q.InsertProtocol(ctx, sqlcgen.InsertProtocolParams{
		ID: uuidOf(p.ID), AssociationID: uuidOf(association), MeetingID: uuidOf(p.MeetingID),
		State: p.State, Revision: int32(p.Revision), Number: int4Of(p.Number),
		CopiedFromProtocolID: optUUIDOf(p.CopiedFromProtocolID), CreatedByMemberID: uuidOf(p.CreatedByMemberID),
		CreatedAt: atOf(p.CreatedAt),
	}); err != nil {
		return numberTaken(err)
	}
	return appendRows(ctx, q, association, p)
}

func (Protocols) SetLayout(ctx context.Context, association, id uuid.UUID, layout *uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.SetProtocolLayout(ctx, sqlcgen.SetProtocolLayoutParams{AssociationID: uuidOf(association), ID: uuidOf(id), LayoutID: optUUIDOf(layout)})
}

func (Protocols) HasProposal(ctx context.Context, association, item, proposal uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	return q.ProposalOfItem(ctx, sqlcgen.ProposalOfItemParams{
		AssociationID: uuidOf(association), AgendaItemID: uuidOf(item), ID: uuidOf(proposal),
	})
}

func (Protocols) Save(ctx context.Context, association uuid.UUID, p ports.ProtocolRecord, expectedRevision int) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return save(ctx, q, association, p, expectedRevision, string(domain.ProtocolDraft))
}

// save writes p over the protocol stored at expectedRevision in state from.
func save(ctx context.Context, q *sqlcgen.Queries, association uuid.UUID, p ports.ProtocolRecord, expectedRevision int, from string) error {
	n, err := q.UpdateProtocolAtRevision(ctx, sqlcgen.UpdateProtocolAtRevisionParams{
		State: p.State, Revision: int32(p.Revision), Number: int4Of(p.Number),
		AssociationID: uuidOf(association), ID: uuidOf(p.ID), ExpectedRevision: int32(expectedRevision), ExpectedState: from,
	})
	if err != nil {
		return numberTaken(err)
	}
	if n == 0 {
		return &domain.DomainError{Code: domain.CodeRevisionConflict}
	}
	return appendRows(ctx, q, association, p)
}

// numberTaken turns a second protocol with one number into its refusal.
func numberTaken(err error) error {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.ConstraintName == "uq_protocols_association_number" {
		return &domain.DomainError{Code: domain.CodeProtocolNumberTaken}
	}
	return err
}

// appendRows inserts the rows of p not stored yet (an existing id is left as it is) and sets every slot's status.
func appendRows(ctx context.Context, q *sqlcgen.Queries, association uuid.UUID, p ports.ProtocolRecord) error {
	a := uuidOf(association)
	for _, tr := range p.Transitions {
		if err := q.InsertProtocolTransition(ctx, sqlcgen.InsertProtocolTransitionParams{
			ID: uuidOf(tr.ID), AssociationID: a, ProtocolID: uuidOf(p.ID), FromState: textOf(tr.From), ToState: tr.To,
			Revision: int32(tr.Revision), ActorMemberID: optUUIDOf(tr.ActorMemberID), CreatedAt: atOf(tr.At),
		}); err != nil {
			return err
		}
	}
	for _, it := range p.Items {
		if err := q.InsertAgendaItem(ctx, sqlcgen.InsertAgendaItemParams{
			ID: uuidOf(it.ID), AssociationID: a, ProtocolID: uuidOf(p.ID), CaseID: optUUIDOf(it.CaseID),
			Position: int16(it.Position), CreatedByMemberID: optUUIDOf(it.CreatedByMemberID), TemplateID: optUUIDOf(it.TemplateID),
		}); err != nil {
			return referenced(err, domain.ErrCaseNotFound) // the only row here that may go meanwhile
		}
		for _, v := range it.Versions {
			if err := q.InsertAgendaItemVersion(ctx, sqlcgen.InsertAgendaItemVersionParams{
				ID: uuidOf(v.ID), AssociationID: a, AgendaItemID: uuidOf(it.ID), ProtocolRevision: int32(v.ProtocolRevision),
				Subject: textOf(v.Subject), Fragments: v.Fragments, AuthorMemberID: optUUIDOf(v.AuthorMemberID),
				CreatedAt: atOf(v.At), Description: textOf(v.Description),
				ReportFragments: v.Report, MotionFragments: v.Motion, ProposalID: optUUIDOf(v.ProposalID),
			}); err != nil {
				return err
			}
		}
		for _, l := range it.Links {
			if err := q.InsertAgendaItemDocument(ctx, sqlcgen.InsertAgendaItemDocumentParams{
				ID: uuidOf(l.ID), AssociationID: a, AgendaItemID: uuidOf(it.ID), DocumentID: uuidOf(l.DocumentID),
				CreatedByMemberID: uuidOf(l.CreatedByMemberID),
			}); err != nil {
				return err
			}
		}
		for _, s := range it.Slots {
			if err := appendSlot(ctx, q, a, it.ID, s); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendSlot(ctx context.Context, q *sqlcgen.Queries, a pgtype.UUID, item uuid.UUID, s ports.SlotRecord) error {
	if err := q.InsertDecisionSlot(ctx, sqlcgen.InsertDecisionSlotParams{
		ID: uuidOf(s.ID), AssociationID: a, AgendaItemID: uuidOf(item), Kind: s.Kind, Status: s.Status,
	}); err != nil {
		return err
	}
	if err := q.SetDecisionSlotStatus(ctx, sqlcgen.SetDecisionSlotStatusParams{
		Status: s.Status, AssociationID: a, ID: uuidOf(s.ID),
	}); err != nil {
		return err
	}
	for _, v := range s.Values {
		if err := q.InsertSlotValue(ctx, sqlcgen.InsertSlotValueParams{
			ID: uuidOf(v.ID), AssociationID: a, SlotID: uuidOf(s.ID), Origin: v.Origin,
			AmountKopiyky: int8Of(v.AmountKopiyky), Currency: textOf(v.Currency), TextValue: textOf(v.Text),
			DateValue: optDateOf(v.Date), DateEndValue: optDateOf(v.DateEnd), PersonMemberID: optUUIDOf(v.PersonMemberID),
			SourceDocumentID: optUUIDOf(v.SourceDocumentID), SourceFragment: textOf(v.SourceFragment),
			AssistantTurnID: optUUIDOf(v.AssistantTurnID), AuthorMemberID: optUUIDOf(v.AuthorMemberID),
			CreatedAt: atOf(v.At),
		}); err != nil {
			return err
		}
	}
	for _, c := range s.Confirmations {
		if err := q.InsertSlotConfirmation(ctx, sqlcgen.InsertSlotConfirmationParams{
			ID: uuidOf(c.ID), AssociationID: a, SlotID: uuidOf(s.ID), SlotValueID: uuidOf(c.SlotValueID),
			ProtocolRevision: int32(c.ProtocolRevision), ConfirmedByMemberID: uuidOf(c.ConfirmedByMemberID),
			CreatedAt: atOf(c.At),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (Protocols) Get(ctx context.Context, association, id uuid.UUID) (ports.ProtocolRecord, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return ports.ProtocolRecord{}, false, err
	}
	return load(ctx, q, association, func() (sqlcgen.GetOpenProtocolForMeetingRow, error) {
		r, err := q.GetProtocol(ctx, sqlcgen.GetProtocolParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
		return sqlcgen.GetOpenProtocolForMeetingRow(r), err
	})
}

func (Protocols) OpenForMeeting(ctx context.Context, association, meeting uuid.UUID) (ports.ProtocolRecord, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return ports.ProtocolRecord{}, false, err
	}
	if err := q.LockMeetingForDraft(ctx, sqlcgen.LockMeetingForDraftParams{
		AssociationID: uuidOf(association), ID: uuidOf(meeting),
	}); err != nil {
		return ports.ProtocolRecord{}, false, err
	}
	return load(ctx, q, association, func() (sqlcgen.GetOpenProtocolForMeetingRow, error) {
		return q.GetOpenProtocolForMeeting(ctx, sqlcgen.GetOpenProtocolForMeetingParams{
			AssociationID: uuidOf(association), MeetingID: uuidOf(meeting),
		})
	})
}

func (Protocols) LockMeeting(ctx context.Context, association, meeting uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.LockMeetingForDraft(ctx, sqlcgen.LockMeetingForDraftParams{
		AssociationID: uuidOf(association), ID: uuidOf(meeting),
	})
}

func (Protocols) List(ctx context.Context, association uuid.UUID, state *string, f ports.RegistryFilter, after *ports.MeetingKey, limit int) ([]ports.ProtocolSummary, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	// limit is bounded by app.MaxPageSize, so it fits int32.
	arg := sqlcgen.ListProtocolsParams{
		AssociationID: uuidOf(association), State: textOf(state), RowLimit: int32(limit),
		Searching:    f != ports.RegistryFilter{},
		Counterparty: textOf(f.Counterparty), Subject: textOf(f.Subject),
		AmountFrom: int8Of(f.AmountFrom), AmountTo: int8Of(f.AmountTo),
		DateFrom: optDateOf(f.DateFrom), DateTo: optDateOf(f.DateTo),
		HeldFrom: kyivStartOf(f.DateFrom, 0), HeldBefore: kyivStartOf(f.DateTo, 1),
	}
	if after != nil {
		arg.AfterCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}
		arg.AfterID = uuidOf(after.ID)
	}
	if f.Counterparty != nil || f.AmountFrom != nil || f.AmountTo != nil {
		arg.ByCard = true
		arg.MatchedDocumentIds, err = q.MatchDocumentsByCard(ctx, sqlcgen.MatchDocumentsByCardParams{
			AssociationID: arg.AssociationID, Counterparty: arg.Counterparty, AmountFrom: arg.AmountFrom, AmountTo: arg.AmountTo,
		})
		if err != nil {
			return nil, err
		}
	}
	rows, err := q.ListProtocols(ctx, arg)
	if err != nil {
		return nil, err
	}
	out := make([]ports.ProtocolSummary, len(rows))
	for i, r := range rows {
		out[i] = ports.ProtocolSummary{
			ID: uuid.UUID(r.ID.Bytes), MeetingID: uuid.UUID(r.MeetingID.Bytes), MeetingHeldAt: r.MeetingHeldAt.Time,
			State: r.State, Revision: int(r.Revision), Number: intPtr(r.Number), CreatedAt: r.CreatedAt.Time,
			CaseTitles: r.CaseTitles, AgendaSubjects: r.AgendaSubjects,
		}
	}
	return out, nil
}

// kyivStartOf is the instant the Europe/Kyiv day `days` after the calendar date begins; NULL without a date.
func kyivStartOf(date *time.Time, days int) pgtype.Timestamptz {
	if date == nil {
		return pgtype.Timestamptz{}
	}
	y, m, d := date.Date()
	return pgtype.Timestamptz{Time: time.Date(y, m, d+days, 0, 0, 0, 0, kyivday.Zone()), Valid: true}
}

func (Protocols) ProposalRunning(ctx context.Context, association, item uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	return q.ProposalRunning(ctx, sqlcgen.ProposalRunningParams{AssociationID: uuidOf(association), AgendaItemID: uuidOf(item)})
}

func (Protocols) StartProposal(ctx context.Context, association uuid.UUID, p ports.NewProposal) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	var input []byte
	if len(p.Rounds) > 0 {
		if input, err = json.Marshal(p.Rounds); err != nil {
			return err
		}
	}
	return q.InsertProposal(ctx, sqlcgen.InsertProposalParams{
		ID: uuidOf(p.ID), AssociationID: uuidOf(association), AgendaItemID: uuidOf(p.ItemID), TemplateID: optUUIDOf(p.TemplateID),
		Model: p.Model, PersonInput: input, CreatedByMemberID: uuidOf(p.ByMemberID),
	})
}

func (Protocols) FinishProposal(ctx context.Context, association, id uuid.UUID, o ports.ProposalOutcome) (time.Time, *uuid.UUID, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return time.Time{}, nil, false, err
	}
	arg := sqlcgen.FinishProposalParams{
		AssociationID: uuidOf(association), ID: uuidOf(id), State: "succeeded", TemplateID: optUUIDOf(o.TemplateID),
		InputTokens:  pgtype.Int4{Int32: o.InputTokens, Valid: true},
		OutputTokens: pgtype.Int4{Int32: o.OutputTokens, Valid: true},
		DurationMs:   pgtype.Int4{Int32: int32(o.Duration.Milliseconds()), Valid: true}, // under a minute
	}
	if o.ErrorClass != "" {
		arg.State, arg.ErrorClass = "failed", pgtype.Text{String: string(o.ErrorClass), Valid: true}
	} else {
		if arg.Questions, err = json.Marshal(o.Questions); err != nil {
			return time.Time{}, nil, false, err
		}
		if arg.Clarifications, err = json.Marshal(o.Clarifications); err != nil {
			return time.Time{}, nil, false, err
		}
	}
	r, err := q.FinishProposal(ctx, arg)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil, false, nil
	}
	if err != nil {
		return time.Time{}, nil, false, err
	}
	return r.FinishedAt.Time.UTC(), optUUIDPtr(r.TemplateID), true, nil
}

func (Protocols) OfferedProposals(ctx context.Context, association, protocol uuid.UUID) (map[uuid.UUID]ports.ItemProposal, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListOfferedProposals(ctx, sqlcgen.ListOfferedProposalsParams{
		AssociationID: uuidOf(association), ProtocolID: uuidOf(protocol),
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]ports.ItemProposal, len(rows))
	for _, r := range rows {
		p := ports.ItemProposal{
			ID: uuid.UUID(r.ID.Bytes), TemplateID: optUUIDPtr(r.TemplateID), Clarifications: []string{},
			FinishedAt: r.FinishedAt.Time.UTC(),
		}
		for _, stored := range []struct {
			raw []byte
			to  any
		}{{r.Questions, &p.Questions}, {r.Clarifications, &p.Clarifications}, {r.PersonInput, &p.Rounds}} {
			if len(stored.raw) == 0 {
				continue
			}
			if err := json.Unmarshal(stored.raw, stored.to); err != nil {
				return nil, fmt.Errorf("proposal %s: %w", p.ID, err)
			}
		}
		out[uuid.UUID(r.AgendaItemID.Bytes)] = p
	}
	return out, nil
}

func (Protocols) ProposedQuestions(ctx context.Context, association uuid.UUID, ids []uuid.UUID,
) (map[uuid.UUID][]domain.ProposedQuestion, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	params := sqlcgen.ListProposalQuestionsParams{AssociationID: uuidOf(association)}
	for _, id := range ids {
		params.Ids = append(params.Ids, uuidOf(id))
	}
	rows, err := q.ListProposalQuestions(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]domain.ProposedQuestion, len(rows))
	for _, r := range rows {
		var questions []domain.ProposedQuestion
		if err := json.Unmarshal(r.Questions, &questions); err != nil {
			return nil, fmt.Errorf("proposal %s: %w", uuid.UUID(r.ID.Bytes), err)
		}
		out[uuid.UUID(r.ID.Bytes)] = questions
	}
	return out, nil
}

func (Protocols) RejectProposal(ctx context.Context, association, item, proposal uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	n, err := q.RejectProposal(ctx, sqlcgen.RejectProposalParams{
		AssociationID: uuidOf(association), AgendaItemID: uuidOf(item), ID: uuidOf(proposal),
	})
	return n == 1, err
}

func (Protocols) MakeRoom(ctx context.Context, association, protocol uuid.UUID, revision, position, n int) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	a, p := uuidOf(association), uuidOf(protocol)
	locked, err := q.LockProtocolAtRevision(ctx, sqlcgen.LockProtocolAtRevisionParams{
		AssociationID: a, ID: p, Revision: int32(revision), //nolint:gosec // the revision the protocol was read at
	})
	if err != nil {
		return err
	}
	if len(locked) == 0 {
		return &domain.DomainError{Code: domain.CodeRevisionConflict}
	}
	// position and n stay within int16: the caller checks the last position they make.
	if err := q.NegatePositionsAfter(ctx, sqlcgen.NegatePositionsAfterParams{
		AssociationID: a, ProtocolID: p, Position: int16(position), //nolint:gosec
	}); err != nil {
		return err
	}
	return q.RestorePositions(ctx, sqlcgen.RestorePositionsParams{AssociationID: a, ProtocolID: p, Shift: int16(n)}) //nolint:gosec
}

func (Protocols) Unlink(ctx context.Context, association, item, link uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	_, err = q.DeleteAgendaItemDocument(ctx, sqlcgen.DeleteAgendaItemDocumentParams{
		AssociationID: uuidOf(association), AgendaItemID: uuidOf(item), ID: uuidOf(link),
	})
	return err
}

func (Protocols) DeleteItem(ctx context.Context, association, protocol, item uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	// A proposal whose texts another item took (AC-89) stays: the preview marks the old facts it reported there.
	if err := q.KeepSharedProposals(ctx, sqlcgen.KeepSharedProposalsParams{
		AssociationID: uuidOf(association), AgendaItemID: uuidOf(item),
	}); err != nil {
		return err
	}
	_, err = q.DeleteAgendaItem(ctx, sqlcgen.DeleteAgendaItemParams{
		AssociationID: uuidOf(association), ProtocolID: uuidOf(protocol), ID: uuidOf(item),
	})
	return referenced(err, domain.ErrAgendaItemVoted)
}

func (Protocols) DeleteDraft(ctx context.Context, association, id uuid.UUID, expectedRevision int) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	locked, err := q.LockProtocolAtRevision(ctx, sqlcgen.LockProtocolAtRevisionParams{
		AssociationID: uuidOf(association), ID: uuidOf(id), Revision: int32(expectedRevision),
	})
	if err != nil {
		return err
	}
	if len(locked) == 0 {
		return &domain.DomainError{Code: domain.CodeRevisionConflict}
	}
	return referenced(q.DeleteProtocolDraft(ctx, sqlcgen.DeleteProtocolDraftParams{
		AssociationID: uuidOf(association), ID: uuidOf(id),
	}), &domain.DomainError{Code: domain.CodeProtocolNotDeletable})
}

// readAttempts bounds how often load starts over while the protocol keeps changing under it.
const readAttempts = 5

// load reads the aggregate whose root row root reads. At READ COMMITTED every statement sees its own snapshot, so
// it starts over when the revision, which every change of content raises, or the state has moved meanwhile.
func load(ctx context.Context, q *sqlcgen.Queries, association uuid.UUID, root func() (sqlcgen.GetOpenProtocolForMeetingRow, error)) (ports.ProtocolRecord, bool, error) {
	for range readAttempts {
		r, err := root()
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.ProtocolRecord{}, false, nil
		}
		if err != nil {
			return ports.ProtocolRecord{}, false, err
		}
		p, err := loadRows(ctx, q, association, r)
		if err != nil {
			return ports.ProtocolRecord{}, false, err
		}
		now, err := q.GetProtocol(ctx, sqlcgen.GetProtocolParams{AssociationID: uuidOf(association), ID: r.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return ports.ProtocolRecord{}, false, err
		}
		if now.Revision == r.Revision && now.State == r.State {
			return p, true, nil
		}
	}
	return ports.ProtocolRecord{}, false, errors.New("the protocol kept changing while it was read")
}

// loadRows reads the rows under the root row r. A row whose parent was not read is skipped: load reads again.
func loadRows(ctx context.Context, q *sqlcgen.Queries, association uuid.UUID, r sqlcgen.GetOpenProtocolForMeetingRow) (ports.ProtocolRecord, error) {
	p := ports.ProtocolRecord{
		ID: uuid.UUID(r.ID.Bytes), MeetingID: uuid.UUID(r.MeetingID.Bytes), State: r.State, Revision: int(r.Revision),
		Number: intPtr(r.Number), CopiedFromProtocolID: optUUIDPtr(r.CopiedFromProtocolID), LayoutID: optUUIDPtr(r.LayoutID),
		CreatedByMemberID: uuid.UUID(r.CreatedByMemberID.Bytes), CreatedAt: r.CreatedAt.Time.UTC(),
	}
	a, pid := uuidOf(association), r.ID

	transitions, err := q.ListProtocolTransitions(ctx, sqlcgen.ListProtocolTransitionsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return ports.ProtocolRecord{}, err
	}
	for _, t := range transitions {
		p.Transitions = append(p.Transitions, ports.TransitionRecord{
			ID: uuid.UUID(t.ID.Bytes), From: textPtr(t.FromState), To: t.ToState, Revision: int(t.Revision),
			ActorMemberID: optUUIDPtr(t.ActorMemberID), At: t.CreatedAt.Time.UTC(),
		})
	}

	items, err := q.ListAgendaItems(ctx, sqlcgen.ListAgendaItemsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return ports.ProtocolRecord{}, err
	}
	itemAt := make(map[uuid.UUID]*ports.AgendaItemRecord, len(items))
	p.Items = make([]ports.AgendaItemRecord, len(items))
	for i, it := range items {
		p.Items[i] = ports.AgendaItemRecord{
			ID: uuid.UUID(it.ID.Bytes), CaseID: optUUIDPtr(it.CaseID), Position: int(it.Position),
			CreatedByMemberID: optUUIDPtr(it.CreatedByMemberID), TemplateID: optUUIDPtr(it.TemplateID),
		}
		itemAt[p.Items[i].ID] = &p.Items[i]
	}

	versions, err := q.ListAgendaItemVersions(ctx, sqlcgen.ListAgendaItemVersionsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return ports.ProtocolRecord{}, err
	}
	for _, v := range versions {
		it := itemAt[uuid.UUID(v.AgendaItemID.Bytes)]
		if it == nil {
			continue
		}
		it.Versions = append(it.Versions, ports.AgendaItemVersionRecord{
			ID: uuid.UUID(v.ID.Bytes), ProtocolRevision: int(v.ProtocolRevision), Subject: textPtr(v.Subject),
			Fragments: v.Fragments, AuthorMemberID: optUUIDPtr(v.AuthorMemberID), At: v.CreatedAt.Time.UTC(),
			Description: textPtr(v.Description),
			Report:      v.ReportFragments, Motion: v.MotionFragments, ProposalID: optUUIDPtr(v.ProposalID),
		})
	}

	links, err := q.ListAgendaItemDocuments(ctx, sqlcgen.ListAgendaItemDocumentsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return ports.ProtocolRecord{}, err
	}
	for _, l := range links {
		it := itemAt[uuid.UUID(l.AgendaItemID.Bytes)]
		if it == nil {
			continue
		}
		it.Links = append(it.Links, ports.ItemDocumentRecord{
			ID: uuid.UUID(l.ID.Bytes), DocumentID: uuid.UUID(l.DocumentID.Bytes),
			CreatedByMemberID: uuid.UUID(l.CreatedByMemberID.Bytes),
		})
	}

	if err := loadSlots(ctx, q, a, pid, itemAt); err != nil {
		return ports.ProtocolRecord{}, err
	}
	if err := loadPolls(ctx, q, a, pid, &p); err != nil {
		return ports.ProtocolRecord{}, err
	}
	return p, nil
}

func loadSlots(ctx context.Context, q *sqlcgen.Queries, a, pid pgtype.UUID, itemAt map[uuid.UUID]*ports.AgendaItemRecord) error {
	slots, err := q.ListDecisionSlots(ctx, sqlcgen.ListDecisionSlotsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return err
	}
	// A slot is addressed as (item, index) because appending to an item's Slots may move them.
	type at struct {
		item *ports.AgendaItemRecord
		i    int
	}
	slotAt := make(map[uuid.UUID]at, len(slots))
	for _, s := range slots {
		it := itemAt[uuid.UUID(s.AgendaItemID.Bytes)]
		if it == nil {
			continue
		}
		it.Slots = append(it.Slots, ports.SlotRecord{ID: uuid.UUID(s.ID.Bytes), Kind: s.Kind, Status: s.Status})
		slotAt[uuid.UUID(s.ID.Bytes)] = at{it, len(it.Slots) - 1}
	}
	slot := func(id pgtype.UUID) *ports.SlotRecord {
		l, ok := slotAt[uuid.UUID(id.Bytes)]
		if !ok {
			return nil
		}
		return &l.item.Slots[l.i]
	}

	values, err := q.ListSlotValues(ctx, sqlcgen.ListSlotValuesParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return err
	}
	for _, v := range values {
		s := slot(v.SlotID)
		if s == nil {
			continue
		}
		s.Values = append(s.Values, ports.SlotValueRecord{
			ID: uuid.UUID(v.ID.Bytes), Origin: v.Origin, AmountKopiyky: int8Ptr(v.AmountKopiyky),
			Currency: textPtr(v.Currency), Text: textPtr(v.TextValue), Date: datePtr(v.DateValue), DateEnd: datePtr(v.DateEndValue),
			PersonMemberID: optUUIDPtr(v.PersonMemberID), SourceDocumentID: optUUIDPtr(v.SourceDocumentID),
			SourceFragment: textPtr(v.SourceFragment), AssistantTurnID: optUUIDPtr(v.AssistantTurnID),
			AuthorMemberID: optUUIDPtr(v.AuthorMemberID), At: v.CreatedAt.Time.UTC(),
		})
	}

	confirmations, err := q.ListSlotConfirmations(ctx, sqlcgen.ListSlotConfirmationsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return err
	}
	for _, c := range confirmations {
		s := slot(c.SlotID)
		if s == nil {
			continue
		}
		s.Confirmations = append(s.Confirmations, ports.SlotConfirmationRecord{
			ID: uuid.UUID(c.ID.Bytes), SlotValueID: uuid.UUID(c.SlotValueID.Bytes), ProtocolRevision: int(c.ProtocolRevision),
			ConfirmedByMemberID: uuid.UUID(c.ConfirmedByMemberID.Bytes), At: c.CreatedAt.Time.UTC(),
		})
	}
	return nil
}

// atOf is the time a row is written with; the zero time means "now" in the database.
func atOf(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

func optUUIDOf(v *uuid.UUID) pgtype.UUID {
	if v == nil {
		return pgtype.UUID{}
	}
	return uuidOf(*v)
}

func optUUIDPtr(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := uuid.UUID(v.Bytes)
	return &id
}

func int4Of(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

func intPtr(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func datePtr(v pgtype.Date) *time.Time {
	if !v.Valid {
		return nil
	}
	d := v.Time
	return &d
}

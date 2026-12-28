package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

func (h *Handler) AddAgendaItemFromCase(ctx context.Context, req gen.AddAgendaItemFromCaseRequestObject) (gen.AddAgendaItemFromCaseResponseObject, error) {
	v, err := h.drafts.AddFromCase(ctx, req.AssociationId, req.MeetingId, req.Body.CaseId)
	switch {
	case errors.Is(err, domain.ErrMeetingNotFound):
		return gen.AddAgendaItemFromCase404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no meeting with id " + req.MeetingId.String()),
		}, nil
	case errors.Is(err, domain.ErrCaseNotFound):
		return gen.AddAgendaItemFromCase404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no case with id " + req.Body.CaseId.String()),
		}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.AddAgendaItemFromCase409ApplicationProblemPlusJSONResponse(settingsMissingProblem(fields)), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if detail, conflict := draftConflicts[de.Code]; conflict {
			return gen.AddAgendaItemFromCase409ApplicationProblemPlusJSONResponse{
				Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code), Detail: ptr(detail),
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.AddAgendaItemFromCase201JSONResponse(p), nil
}

func (h *Handler) GetProtocol(ctx context.Context, req gen.GetProtocolRequestObject) (gen.GetProtocolResponseObject, error) {
	v, err := h.drafts.Get(ctx, req.AssociationId, req.ProtocolId)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.GetProtocol404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.GetProtocol200JSONResponse(p), nil
}

func (h *Handler) DeleteProtocolDraft(ctx context.Context, req gen.DeleteProtocolDraftRequestObject) (gen.DeleteProtocolDraftResponseObject, error) {
	err := h.drafts.Delete(ctx, req.AssociationId, req.ProtocolId, int(req.Params.ProtocolRevision))
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.DeleteProtocolDraft404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if detail, conflict := draftConflicts[de.Code]; conflict {
			return gen.DeleteProtocolDraft409ApplicationProblemPlusJSONResponse{
				Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code), Detail: ptr(detail),
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.DeleteProtocolDraft204Response{}, nil
}

func (h *Handler) ListProtocols(ctx context.Context, req gen.ListProtocolsRequestObject) (gen.ListProtocolsResponseObject, error) {
	var state *string
	if req.Params.State != nil {
		s := string(*req.Params.State)
		state = &s
	}
	var limit int
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var cursor string
	if req.Params.Cursor != nil {
		cursor = *req.Params.Cursor
	}
	f := ports.RegistryFilter{
		Counterparty: req.Params.Counterparty, Subject: req.Params.Subject,
		AmountFrom: req.Params.AmountFromKopiyky, AmountTo: req.Params.AmountToKopiyky,
		DateFrom: dayOf(req.Params.DateFrom), DateTo: dayOf(req.Params.DateTo),
	}
	page, err := h.drafts.List(ctx, req.AssociationId, state, f, limit, cursor)
	if errors.Is(err, app.ErrInvalidCursor) {
		return gen.ListProtocols422ApplicationProblemPlusJSONResponse(gen.Problem{
			Type:   "about:blank",
			Title:  "Validation failed",
			Status: http.StatusUnprocessableEntity,
			Errors: &[]gen.FieldError{{Pointer: "/query/cursor", Detail: "is not a cursor returned by this endpoint"}},
		}), nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.ListProtocols422ApplicationProblemPlusJSONResponse(fieldsProblem(fields)), nil
	}
	if err != nil {
		return nil, err
	}
	out := gen.ListProtocols200JSONResponse{Items: make([]gen.ProtocolSummary, len(page.Items))}
	for i, p := range page.Items {
		out.Items[i] = gen.ProtocolSummary{
			Id: p.ID, MeetingId: p.MeetingID, MeetingDate: openapi_types.Date{Time: kyivDate(p.MeetingHeldAt)},
			State: gen.ProtocolState(p.State), Revision: int32(p.Revision), Number: shownNumber(p.State, p.Number),
			CreatedAt: p.CreatedAt.UTC(), CaseTitles: p.CaseTitles, AgendaSubjects: p.AgendaSubjects,
		}
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}

// kyivDate is the Europe/Kyiv calendar date of t, the meeting date of a protocol.
func kyivDate(t time.Time) time.Time { return kyivday.Today(t) }

// shownNumber is the number as the answers carry it: a withdrawn protocol shows none.
func shownNumber(state string, number *int) *int32 {
	if state == string(domain.ProtocolWithdrawn) {
		return nil
	}
	return int32Ptr(number)
}

func int32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	n := int32(*v)
	return &n
}

func datePtr(v *time.Time) *openapi_types.Date {
	if v == nil {
		return nil
	}
	return &openapi_types.Date{Time: *v}
}

// draftConflicts are the 409 refusals of a change to the meeting's draft, with their text.
var draftConflicts = map[string]string{
	domain.CodeProtocolLocked:       "Протокол цього засідання вже підписано.",
	domain.CodeTransitionDenied:     "Протокол цього засідання вже не чернетка: поверніть його до чернетки, щоб змінити.",
	domain.CodeProtocolNotDeletable: "Видалити можна лише чернетку, для якої ще не було PDF і голосувань.",
	domain.CodeRevisionConflict:     "Чернетку щойно змінили: відкрийте її знову і повторіть.",
	domain.CodeDocumentInText:       "Спершу приберіть значення цього документа з тексту рішення.",
	domain.CodeProposalOutdated:     "Пункт змінився після пропозиції: попросіть текст ще раз.",
}

func notFound(detail string) gen.NotFoundApplicationProblemPlusJSONResponse {
	return gen.NotFoundApplicationProblemPlusJSONResponse{
		Type: "about:blank", Title: "Not Found", Status: http.StatusNotFound, Detail: ptr(detail),
	}
}

func protocolToAPI(v app.ProtocolView) (gen.Protocol, error) {
	r := v.Protocol
	out := gen.Protocol{
		Id: r.ID, State: gen.ProtocolState(r.State), Revision: int32(r.Revision), Number: shownNumber(r.State, r.Number),
		CopiedFromProtocolId: r.CopiedFromProtocolID, LayoutId: r.LayoutID, CreatedByMemberId: r.CreatedByMemberID, CreatedAt: r.CreatedAt.UTC(),
		Meeting: gen.ProtocolMeeting{
			Id: v.Meeting.ID, HeldAt: v.Meeting.HeldAt.UTC(), MeetingDate: openapi_types.Date{Time: v.MeetingDate},
		},
		RosterInForce:      make([]gen.BoardMember, len(v.Roster)),
		AgendaItems:        make([]gen.AgendaItem, len(r.Items)),
		Documents:          make([]gen.CaseDocument, len(v.Documents)),
		BeforePdf:          beforePDFToAPI(v.BeforePDF),
		ProposingAvailable: v.ProposingAvailable,
		PollRounds:         make([]gen.PollRound, len(r.PollRounds)),
		PrintCopies:        make([]gen.PrintCopy, len(r.PrintCopies)),
		Transitions:        make([]gen.ProtocolTransition, len(r.Transitions)),
	}
	if c := v.Meeting.ChairBoardMemberID; c != nil {
		id := openapi_types.UUID(*c)
		out.Meeting.ChairBoardMemberId = &id
	}
	for i, e := range v.Roster {
		out.RosterInForce[i] = boardMemberToAPI(e)
	}
	for i, d := range v.Documents {
		out.Documents[i] = caseDocumentToAPI(d)
	}
	// The latest round of a finished vote stays counted; rounds are oldest first.
	state := domain.ProtocolState(r.State)
	finished := state == domain.ProtocolReadyForSigning || state == domain.ProtocolSigned
	for i, round := range r.PollRounds {
		out.PollRounds[i] = pollRoundToAPI(round, r.Items, v.MembersNotVoted, finished && i == len(r.PollRounds)-1)
	}
	for i, c := range r.PrintCopies {
		out.PrintCopies[i] = gen.PrintCopy{
			Id: c.ID, ProtocolRevision: int32(c.Revision), Number: int32Ptr(c.Number), File: fileRefToAPI(c.File), //nolint:gosec
			RequestedByMemberId: c.RequestedByMemberID, CreatedAt: c.CreatedAt, VoidedAt: c.VoidedAt,
		}
	}
	// The contract lists both newest first.
	slices.Reverse(out.PollRounds)
	slices.Reverse(out.PrintCopies)
	for i, t := range r.Transitions {
		out.Transitions[i] = gen.ProtocolTransition{
			ToState: gen.ProtocolState(t.To), Revision: int32(t.Revision), ActorMemberId: t.ActorMemberID, CreatedAt: t.At.UTC(),
		}
		if t.From != nil {
			from := gen.ProtocolState(*t.From)
			out.Transitions[i].FromState = &from
		}
	}
	for i, it := range r.Items {
		item, err := agendaItemToAPI(it, v.ItemDocuments[it.ID])
		if err != nil {
			return gen.Protocol{}, err
		}
		if p, ok := v.Proposals[it.ID]; ok {
			proposal, err := proposalToAPI(p)
			if err != nil {
				return gen.Protocol{}, err
			}
			item.Proposal = &proposal
		}
		item.OutdatedProposal = v.Outdated[it.ID]
		out.AgendaItems[i] = item
	}
	return out, nil
}

// agendaItemToAPI shows the item's current (latest) wording.
func agendaItemToAPI(it ports.AgendaItemRecord, documents []app.ItemDocument) (gen.AgendaItem, error) {
	if len(it.Versions) == 0 {
		return gen.AgendaItem{}, fmt.Errorf("agenda item %s has no wording", it.ID)
	}
	cur := it.Versions[len(it.Versions)-1]
	out := gen.AgendaItem{
		Id: it.ID, CaseId: it.CaseID, TemplateId: it.TemplateID, Position: int32(it.Position), Subject: cur.Subject, Description: cur.Description,
		Documents:             itemDocumentsToAPI(documents),
		WordingAuthorMemberId: cur.AuthorMemberID, WordingRevisedAt: cur.At.UTC(),
		Fragments: []gen.TextFragment{}, Slots: make([]gen.DecisionSlot, len(it.Slots)),
		ReportFragments: gen.TextFragments{}, MotionFragments: gen.TextFragments{},
	}
	for _, t := range []struct {
		stored json.RawMessage
		to     any
	}{{cur.Report, &out.ReportFragments}, {cur.Motion, &out.MotionFragments}, {cur.Fragments, &out.Fragments}} {
		if len(t.stored) == 0 { // never written (AC-95)
			continue
		}
		if err := json.Unmarshal(t.stored, t.to); err != nil {
			return gen.AgendaItem{}, fmt.Errorf("agenda item %s fragments: %w", it.ID, err)
		}
	}
	for i, s := range it.Slots {
		out.Slots[i] = slotToAPI(s)
	}
	return out, nil
}

func slotToAPI(s ports.SlotRecord) gen.DecisionSlot {
	out := gen.DecisionSlot{
		Id: s.ID, Kind: gen.SlotKind(s.Kind), Status: gen.SlotStatus(s.Status), Values: make([]gen.SlotValue, len(s.Values)),
	}
	// The record holds the values oldest first; the contract answers them newest first.
	for i, v := range slices.Backward(s.Values) {
		n := len(s.Values) - 1 - i
		out.Values[n] = gen.SlotValue{
			Id: v.ID, Origin: gen.SlotOrigin(v.Origin), AmountKopiyky: v.AmountKopiyky, TextValue: v.Text,
			DateValue: datePtr(v.Date), DateEndValue: datePtr(v.DateEnd), PersonMemberId: v.PersonMemberID,
			SourceDocumentId: v.SourceDocumentID, SourceFragment: v.SourceFragment, AssistantTurnId: v.AssistantTurnID,
			AuthorMemberId: v.AuthorMemberID, CreatedAt: v.At.UTC(),
		}
		if v.Currency != nil {
			c := gen.Currency(*v.Currency)
			out.Values[n].Currency = &c
		}
	}
	if n := len(s.Confirmations); n > 0 {
		c := s.Confirmations[n-1]
		out.Confirmation = &gen.SlotConfirmation{
			SlotValueId: c.SlotValueID, ProtocolRevision: int32(c.ProtocolRevision),
			ConfirmedByMemberId: c.ConfirmedByMemberID, CreatedAt: c.At.UTC(),
		}
	}
	return out
}

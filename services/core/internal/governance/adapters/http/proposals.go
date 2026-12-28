package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (h *Handler) ProposeAgendaItemTexts(ctx context.Context, req gen.ProposeAgendaItemTextsRequestObject) (gen.ProposeAgendaItemTextsResponseObject, error) {
	// As with a reading: the files are fetched and the model asked between the service's own transactions.
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	b := req.Body
	in := app.ProposalInput{Description: b.Description, TemplateID: b.TemplateId, StorageConnected: connected}
	if r := b.Refine; r != nil {
		in.Refine = &app.Refinement{ProposalID: r.ProposalId, Change: r.Change}
		for _, a := range r.Answers {
			in.Refine.Answers = append(in.Refine.Answers, app.RefinementAnswer{Clarification: int(a.Clarification), Text: a.Text})
		}
	}
	p, err := h.proposals.Propose(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, in)
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		return gen.ProposeAgendaItemTexts404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	case errors.Is(err, app.ErrAgendaItemNotFound):
		return gen.ProposeAgendaItemTexts404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no agenda item with id " + req.AgendaItemId.String()),
		}, nil
	case errors.Is(err, domain.ErrDocumentNotFound):
		return gen.ProposeAgendaItemTexts404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("a document of the item was deleted"),
		}, nil
	}
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.ProposeAgendaItemTexts422ApplicationProblemPlusJSONResponse(gen.Problem(validationFailed(e.Fields...))), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		problem := func(status int, detail string) gen.Problem {
			return gen.Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: &de.Code, Detail: &detail}
		}
		conflict := func(detail string) (gen.ProposeAgendaItemTextsResponseObject, error) {
			return gen.ProposeAgendaItemTexts409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, detail)), nil
		}
		unavailable := func(detail string) (gen.ProposeAgendaItemTextsResponseObject, error) {
			return gen.ProposeAgendaItemTexts503ApplicationProblemPlusJSONResponse(problem(http.StatusServiceUnavailable, detail)), nil
		}
		switch de.Code {
		case domain.CodeProposalInProgress:
			return conflict("Модель уже пише текст цього пункту")
		case domain.CodeProposalOutdated, domain.CodeTransitionDenied:
			return conflict(draftConflicts[de.Code])
		case domain.CodeDriveNotConnected:
			return gen.ProposeAgendaItemTexts409ApplicationProblemPlusJSONResponse(driveNotConnectedProblem()), nil
		case domain.CodeProposalInputInvalid:
			return gen.ProposeAgendaItemTexts422ApplicationProblemPlusJSONResponse(problem(http.StatusUnprocessableEntity,
				"Потрібен документ або опис; файлів не більше 10 і не більше 40 МБ разом")), nil
		case domain.CodeReadingLimitReached:
			return gen.ProposeAgendaItemTexts429ApplicationProblemPlusJSONResponse(problem(http.StatusTooManyRequests,
				"За добу вичерпано 100 запитів до моделі. Напишіть текст вручну або спробуйте пізніше")), nil
		case domain.CodeReadingUnavailable:
			return unavailable("Зараз запропонувати текст не вдається. Напишіть його вручну або спробуйте пізніше")
		case domain.CodeReadingTimeout:
			return unavailable("Модель не встигла запропонувати текст. Спробуйте ще раз або напишіть його вручну")
		case domain.CodeReadingRefused:
			return unavailable("Пропозиції тексту зараз не працюють, повторна спроба не допоможе. Напишіть текст вручну")
		case domain.CodeStorageUnavailable:
			return unavailable("Сховище файлів недоступне, спробуйте пізніше")
		}
	}
	if err != nil {
		return nil, err
	}
	out, err := proposalToAPI(p)
	if err != nil {
		return nil, err
	}
	return gen.ProposeAgendaItemTexts200JSONResponse(out), nil
}

func (h *Handler) RejectItemProposal(ctx context.Context, req gen.RejectItemProposalRequestObject) (gen.RejectItemProposalResponseObject, error) {
	err := h.proposals.Reject(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, req.ProposalId)
	var missing string
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		missing = "no protocol with id " + req.ProtocolId.String()
	case errors.Is(err, app.ErrAgendaItemNotFound):
		missing = "no agenda item with id " + req.AgendaItemId.String()
	case errors.Is(err, app.ErrProposalNotFound):
		missing = "no proposal with id " + req.ProposalId.String()
	case err != nil:
		return nil, err
	default:
		return gen.RejectItemProposal204Response{}, nil
	}
	return gen.RejectItemProposal404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: notFound(missing)}, nil
}

func (h *Handler) ApplyItemProposal(ctx context.Context, req gen.ApplyItemProposalRequestObject) (gen.ApplyItemProposalResponseObject, error) {
	v, err := h.proposals.Apply(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, req.ProposalId, int(req.Body.ProtocolRevision))
	r := pageRefusalOf(err, req.ProtocolId, "agenda item with id "+req.AgendaItemId.String())
	switch {
	case r.notFound != nil:
		return gen.ApplyItemProposal404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.conflict != nil:
		return gen.ApplyItemProposal409ApplicationProblemPlusJSONResponse(gen.Problem(*r.conflict)), nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.ApplyItemProposal200JSONResponse(p), nil
}

func proposalToAPI(p ports.ItemProposal) (gen.ItemProposal, error) {
	out := gen.ItemProposal{
		Id: p.ID, TemplateId: p.TemplateID, Clarifications: p.Clarifications, FinishedAt: p.FinishedAt,
		Questions: make([]gen.ProposedQuestion, len(p.Questions)),
	}
	if out.Clarifications == nil {
		out.Clarifications = []string{}
	}
	for i, q := range p.Questions {
		x := gen.ProposedQuestion{
			Subject: q.Name, ItemDocumentIds: make([]uuid.UUID, len(q.Documents)), Remarks: make([]gen.ProposalRemark, len(q.Remarks)),
		}
		for n, id := range q.Documents {
			parsed, err := uuid.Parse(id)
			if err != nil {
				return gen.ItemProposal{}, err
			}
			x.ItemDocumentIds[n] = parsed
		}
		for n, r := range q.Remarks {
			x.Remarks[n] = gen.ProposalRemark{Part: gen.ProposalRemarkPart(r.Part), Kind: gen.ProposalRemarkKind(r.Kind), Text: r.Text}
		}
		for _, t := range []struct {
			from []domain.Fragment
			to   *gen.TextFragments
		}{{q.Texts.Report, &x.ReportFragments}, {q.Texts.Motion, &x.MotionFragments}, {q.Texts.Decision, &x.Fragments}} {
			raw, err := json.Marshal(append([]domain.Fragment{}, t.from...))
			if err != nil {
				return gen.ItemProposal{}, err
			}
			if err := json.Unmarshal(raw, t.to); err != nil {
				return gen.ItemProposal{}, err
			}
		}
		out.Questions[i] = x
	}
	return out, nil
}

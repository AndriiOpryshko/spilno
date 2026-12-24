package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// slotConflicts are the 409 refusals of a change to a слот рішення, with their text.
var slotConflicts = map[string]string{
	domain.CodeProtocolLocked:   "Протокол цього засідання вже підписано.",
	domain.CodeTransitionDenied: "Протокол цього засідання вже не чернетка: поверніть його до чернетки, щоб змінити слот.",
	domain.CodeRevisionConflict: "Чернетку щойно змінили: відкрийте її знову і повторіть.",
}

func (h *Handler) ConfirmDecisionSlot(ctx context.Context, req gen.ConfirmDecisionSlotRequestObject) (gen.ConfirmDecisionSlotResponseObject, error) {
	v, err := h.drafts.ConfirmSlot(ctx, req.AssociationId, req.ProtocolId, req.SlotId, req.Body.SlotValueId, int(req.Body.ProtocolRevision))
	r := slotRefusalOf(err, req.ProtocolId, "slot", req.SlotId)
	switch {
	case r.notFound != nil:
		return gen.ConfirmDecisionSlot404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.ConfirmDecisionSlot422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.ConfirmDecisionSlot409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.ConfirmDecisionSlot200JSONResponse(p), nil
}

func (h *Handler) CorrectDecisionSlot(ctx context.Context, req gen.CorrectDecisionSlotRequestObject) (gen.CorrectDecisionSlotResponseObject, error) {
	v, err := h.drafts.CorrectSlot(ctx, req.AssociationId, req.ProtocolId, req.SlotId, slotValueInput(req.Body.Value), int(req.Body.ProtocolRevision))
	r := slotRefusalOf(err, req.ProtocolId, "slot", req.SlotId)
	switch {
	case r.notFound != nil:
		return gen.CorrectDecisionSlot404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.CorrectDecisionSlot422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.CorrectDecisionSlot409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.CorrectDecisionSlot201JSONResponse(p), nil
}

func (h *Handler) AddDecisionSlot(ctx context.Context, req gen.AddDecisionSlotRequestObject) (gen.AddDecisionSlotResponseObject, error) {
	v, err := h.drafts.AddSlot(ctx, req.AssociationId, req.ProtocolId, req.AgendaItemId, domain.SlotKind(req.Body.Kind),
		slotValueInput(req.Body.Value), int(req.Body.ProtocolRevision))
	r := slotRefusalOf(err, req.ProtocolId, "agenda item", req.AgendaItemId)
	switch {
	case r.notFound != nil:
		return gen.AddDecisionSlot404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: *r.notFound}, nil
	case r.invalid != nil:
		return gen.AddDecisionSlot422ApplicationProblemPlusJSONResponse{ValidationFailedApplicationProblemPlusJSONResponse: *r.invalid}, nil
	case r.conflict != nil:
		return gen.AddDecisionSlot409ApplicationProblemPlusJSONResponse{ProtocolEditConflictApplicationProblemPlusJSONResponse: *r.conflict}, nil
	case err != nil:
		return nil, err
	}
	p, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.AddDecisionSlot201JSONResponse(p), nil
}

// slotRefusal is the answer a refused change of a слот рішення takes; all nil for any other error or none.
type slotRefusal struct {
	notFound *gen.NotFoundApplicationProblemPlusJSONResponse
	conflict *gen.ProtocolEditConflictApplicationProblemPlusJSONResponse
	invalid  *gen.ValidationFailedApplicationProblemPlusJSONResponse
}

// slotRefusalOf maps err of a change addressed to the protocol and, within it, to the target with targetID.
func slotRefusalOf(err error, protocolID openapi_types.UUID, target string, targetID openapi_types.UUID) slotRefusal {
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		return slotRefusal{notFound: ptr(notFound("no protocol with id " + protocolID.String()))}
	case errors.Is(err, domain.ErrSlotNotFound), errors.Is(err, app.ErrAgendaItemNotFound):
		return slotRefusal{notFound: ptr(notFound("no " + target + " with id " + targetID.String()))}
	}
	if e, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return slotRefusal{invalid: ptr(slotValueProblem(e))}
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if detail, conflict := slotConflicts[de.Code]; conflict {
			return slotRefusal{conflict: &gen.ProtocolEditConflictApplicationProblemPlusJSONResponse{
				Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code), Detail: ptr(detail),
			}}
		}
	}
	return slotRefusal{}
}

// slotValueInput is the value of a request as governance/domain checks it.
func slotValueInput(v gen.SlotValueInput) domain.SlotValueInput {
	out := domain.SlotValueInput{AmountKopiyky: v.AmountKopiyky, Text: v.TextValue}
	if v.Currency != nil {
		out.Currency = ptr(string(*v.Currency))
	}
	date := func(d *openapi_types.Date) *time.Time {
		if d == nil {
			return nil
		}
		return &d.Time
	}
	out.Date, out.DateEnd = date(v.DateValue), date(v.DateEndValue)
	if v.PersonMemberId != nil {
		out.PersonMemberID = ptr(v.PersonMemberId.String())
	}
	if v.SourceDocumentId != nil {
		out.SourceDocumentID = ptr(v.SourceDocumentId.String())
	}
	return out
}

// slotValueProblem is the 422 of a refused слот рішення value, naming every broken field.
func slotValueProblem(e *domain.CodedFieldsError) gen.ValidationFailedApplicationProblemPlusJSONResponse {
	fields := make([]gen.FieldError, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = gen.FieldError{Pointer: f.Pointer, Detail: f.Detail}
	}
	return gen.ValidationFailedApplicationProblemPlusJSONResponse{
		Type: "about:blank", Title: "Validation failed", Status: http.StatusUnprocessableEntity,
		Code: ptr(e.Code), Errors: &fields,
	}
}

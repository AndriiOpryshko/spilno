package http

import (
	"context"
	"errors"
	"net/http"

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
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		return gen.ConfirmDecisionSlot404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	case errors.Is(err, domain.ErrSlotNotFound):
		return gen.ConfirmDecisionSlot404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no slot with id " + req.SlotId.String()),
		}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		return gen.ConfirmDecisionSlot422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: slotValueProblem(fields),
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		if detail, conflict := slotConflicts[de.Code]; conflict {
			return gen.ConfirmDecisionSlot409ApplicationProblemPlusJSONResponse{
				ProtocolEditConflictApplicationProblemPlusJSONResponse: gen.ProtocolEditConflictApplicationProblemPlusJSONResponse{
					Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code), Detail: ptr(detail),
				},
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
	return gen.ConfirmDecisionSlot200JSONResponse(p), nil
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

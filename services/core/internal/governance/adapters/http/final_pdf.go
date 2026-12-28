package http

import (
	"context"
	"errors"
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// The operations that make final PDFs (ADR-0024) and the two reads beside them.

// finalConflicts are their 409 refusals, with their text.
var finalConflicts = map[string]string{
	domain.CodeProtocolLocked:      "Протокол уже підписано.",
	domain.CodeTransitionDenied:    "Номер і дату змінюють лише в протоколі, готовому до підпису.",
	domain.CodeRevisionConflict:    "Протокол щойно змінили: відкрийте його знову і повторіть.",
	domain.CodePollNotOpen:         "Це голосування вже не триває.",
	domain.CodeProtocolNumberTaken: "Цей номер зайнятий: його має інший протокол.",
	domain.CodeRenumberingChanged:  "Протоколи щойно змінилися: перегляньте новий список номерів.",
	domain.CodeStorageMoving:       storageMovingDetail,
	domain.CodeDriveNotConnected:   "Спершу підключіть сховище документів ОСББ: це може зробити будь-який член правління.",
}

// refusalOf is the 409 or 503 problem err is answered with; false for any other error.
func refusalOf(err error) (gen.Problem, bool) {
	de, ok := errors.AsType[*domain.DomainError](err)
	if !ok {
		return gen.Problem{}, false
	}
	if de.Code == domain.CodeStorageUnavailable {
		return gen.Problem(storageUnavailable()), true
	}
	detail, ok := finalConflicts[de.Code]
	return gen.Problem{Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: &de.Code, Detail: &detail}, ok
}

func (h *Handler) FinishPollRound(ctx context.Context, req gen.FinishPollRoundRequestObject) (gen.FinishPollRoundResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	v, err := h.polls.Finish(ctx, req.AssociationId, req.ProtocolId, int(req.RoundNumber), int(req.Body.ProtocolRevision), connected)
	missing := ""
	switch {
	case errors.Is(err, app.ErrProtocolNotFound):
		missing = "no protocol with id " + req.ProtocolId.String()
	case errors.Is(err, app.ErrPollRoundNotFound):
		missing = "no poll round with this number"
	}
	if missing != "" {
		return gen.FinishPollRound404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: notFound(missing)}, nil
	}
	if p, ok := refusalOf(err); ok {
		if p.Status == http.StatusServiceUnavailable {
			return gen.FinishPollRound503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		}
		return gen.FinishPollRound409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	out, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.FinishPollRound200JSONResponse(out), nil
}

func (h *Handler) SetProtocolNumber(ctx context.Context, req gen.SetProtocolNumberRequestObject) (gen.SetProtocolNumberResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	v, err := h.polls.SetNumber(ctx, req.AssociationId, req.ProtocolId, int(req.Body.Number), int(req.Body.ProtocolRevision), connected)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.SetProtocolNumber404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if p, ok := refusalOf(err); ok {
		if p.Status == http.StatusServiceUnavailable {
			return gen.SetProtocolNumber503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		}
		return gen.SetProtocolNumber409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	out, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.SetProtocolNumber200JSONResponse(out), nil
}

func (h *Handler) SetProtocolDate(ctx context.Context, req gen.SetProtocolDateRequestObject) (gen.SetProtocolDateResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	v, err := h.polls.SetDate(ctx, req.AssociationId, req.ProtocolId, req.Body.MeetingDate.Time, int(req.Body.ProtocolRevision), connected)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.SetProtocolDate404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if p, ok := refusalOf(err); ok {
		if p.Status == http.StatusServiceUnavailable {
			return gen.SetProtocolDate503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		}
		return gen.SetProtocolDate409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	out, err := protocolToAPI(v)
	if err != nil {
		return nil, err
	}
	return gen.SetProtocolDate200JSONResponse(out), nil
}

func (h *Handler) GetProtocolDateChange(ctx context.Context, req gen.GetProtocolDateChangeRequestObject) (gen.GetProtocolDateChangeResponseObject, error) {
	c, err := h.polls.DateChange(ctx, req.AssociationId, req.ProtocolId, req.Params.MeetingDate.Time)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.GetProtocolDateChange404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if p, ok := refusalOf(err); ok {
		return gen.GetProtocolDateChange409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetProtocolDateChange200JSONResponse{
		BoardDiffers: c.BoardDiffers, DateInTexts: c.DateInTexts, TypedDateInTexts: c.TypedDateInTexts,
	}, nil
}

func (h *Handler) GetProtocolRenumbering(ctx context.Context, req gen.GetProtocolRenumberingRequestObject) (gen.GetProtocolRenumberingResponseObject, error) {
	items, err := h.polls.Renumbering(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.GetProtocolRenumbering200JSONResponse(renumberingToAPI(items)), nil
}

func (h *Handler) RenumberProtocols(ctx context.Context, req gen.RenumberProtocolsRequestObject) (gen.RenumberProtocolsResponseObject, error) {
	connected, err := h.storage(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	accepted := make([]app.AcceptedNumber, len(req.Body.Items))
	for i, it := range req.Body.Items {
		accepted[i] = app.AcceptedNumber{ProtocolID: it.ProtocolId, Revision: int(it.ProtocolRevision), NewNumber: int(it.NewNumber)}
	}
	items, err := h.polls.ApplyRenumbering(ctx, req.AssociationId, accepted, connected)
	if p, ok := refusalOf(err); ok {
		if p.Status == http.StatusServiceUnavailable {
			return gen.RenumberProtocols503ApplicationProblemPlusJSONResponse{StorageUnavailableApplicationProblemPlusJSONResponse: storageUnavailable()}, nil
		}
		return gen.RenumberProtocols409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.RenumberProtocols200JSONResponse(renumberingToAPI(items)), nil
}

func renumberingToAPI(r app.Renumbering) gen.ProtocolRenumbering {
	out := gen.ProtocolRenumbering{Items: make([]gen.ProtocolRenumberingItem, len(r.Items)), OutOfOrder: r.OutOfOrder}
	for i, it := range r.Items {
		out.Items[i] = gen.ProtocolRenumberingItem{
			ProtocolId: it.ProtocolID, ProtocolRevision: int32(it.Revision), //nolint:gosec
			MeetingDate: openapi_types.Date{Time: it.MeetingDate},
			OldNumber:   int32(it.OldNumber), NewNumber: int32(it.NewNumber), //nolint:gosec // the contract caps them
			Signed: it.Signed, PaperNumber: int32Ptr(it.PaperNumber),
		}
	}
	return out
}

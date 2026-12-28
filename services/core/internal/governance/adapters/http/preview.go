package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

func (h *Handler) PreviewProtocol(ctx context.Context, req gen.PreviewProtocolRequestObject) (gen.PreviewProtocolResponseObject, error) {
	pdf, err := h.polls.Preview(ctx, req.AssociationId, req.ProtocolId, req.Params.Proposals != nil && *req.Params.Proposals)
	if errors.Is(err, app.ErrProtocolNotFound) {
		return gen.PreviewProtocol404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: notFound("no protocol with id " + req.ProtocolId.String()),
		}, nil
	}
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok && fields.Code == domain.CodeSettingsMissing {
		return gen.PreviewProtocol409ApplicationProblemPlusJSONResponse(settingsMissingProblem(fields)), nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok && de.Code == domain.CodeTransitionDenied {
		return gen.PreviewProtocol409ApplicationProblemPlusJSONResponse{
			Type: "about:blank", Title: "Conflict", Status: http.StatusConflict, Code: ptr(de.Code),
			Detail: ptr("Перегляд є лише для чернетки."),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.PreviewProtocol200ApplicationpdfResponse{
		Body: bytes.NewReader(pdf), ContentLength: int64(len(pdf)),
		Headers: gen.PreviewProtocol200ResponseHeaders{CacheControl: "no-store"},
	}, nil
}

package http

import (
	"context"
	"errors"
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
)

func (h *Handler) ListChangeHistory(ctx context.Context, req gen.ListChangeHistoryRequestObject) (gen.ListChangeHistoryResponseObject, error) {
	var limit int
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var cursor string
	if req.Params.Cursor != nil {
		cursor = *req.Params.Cursor
	}
	page, err := h.history.List(ctx, req.AssociationId, limit, cursor)
	if errors.Is(err, app.ErrInvalidCursor) {
		return gen.ListChangeHistory422ApplicationProblemPlusJSONResponse{
			ValidationFailedApplicationProblemPlusJSONResponse: gen.ValidationFailedApplicationProblemPlusJSONResponse{
				Type:   "about:blank",
				Title:  "Validation failed",
				Status: http.StatusUnprocessableEntity,
				Errors: &[]gen.FieldError{{Pointer: "/query/cursor", Detail: "is not a cursor returned by this endpoint"}},
			},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	out := gen.ListChangeHistory200JSONResponse{Items: make([]gen.ChangeHistoryEntry, len(page.Items))}
	for i, c := range page.Items {
		entry := gen.ChangeHistoryEntry{
			Id: openapi_types.UUID(c.ID), ChangedAt: c.At,
			Section: gen.ChangeHistoryEntrySection(c.Section), Action: gen.ChangeHistoryEntryAction(c.Action),
			Subject: c.Subject, ChangedByName: c.ByName, ChangedByEmail: c.ByEmail,
			Changes: make([]gen.ChangeHistoryValue, len(c.Changes)),
		}
		for j, v := range c.Changes {
			entry.Changes[j] = gen.ChangeHistoryValue{Field: gen.ChangeHistoryField(v.Field), Old: v.Old, New: v.New}
		}
		out.Items[i] = entry
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}

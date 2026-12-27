package http

import (
	"context"
	"errors"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

// EnableRequisites turns getAssociationRequisites and updateAssociationRequisites on.
func (h *Handler) EnableRequisites(r ports.RequisitesRepository) { h.requisites = r }

// Both run on the guard's transaction, which has decided who may.
func (h *Handler) GetAssociationRequisites(ctx context.Context, req gen.GetAssociationRequisitesRequestObject) (gen.GetAssociationRequisitesResponseObject, error) {
	if h.requisites == nil {
		return nil, httpapi.ErrNotImplemented
	}
	r, err := h.requisites.Requisites(ctx, req.AssociationId)
	if err != nil {
		return nil, err
	}
	return gen.GetAssociationRequisites200JSONResponse(requisitesBody(r)), nil
}

func (h *Handler) UpdateAssociationRequisites(ctx context.Context, req gen.UpdateAssociationRequisitesRequestObject) (gen.UpdateAssociationRequisitesResponseObject, error) {
	if h.requisites == nil {
		return nil, httpapi.ErrNotImplemented
	}
	value := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	// The request validator rejects a missing body before this runs.
	b := req.Body
	r, err := domain.Requisites{Phone: value(b.Phone), Email: value(b.Email), IBAN: value(b.Iban), BankName: value(b.BankName)}.Normalize()
	var fe *domain.CodedFieldsError
	if errors.As(err, &fe) {
		return gen.UpdateAssociationRequisites422ApplicationProblemPlusJSONResponse(codedProblem(fe.Code, "The requisites are not valid.", fieldErrors(fe.Fields))), nil
	}
	if err != nil {
		return nil, err
	}
	if err := h.requisites.SaveRequisites(ctx, req.AssociationId, r); err != nil {
		return nil, err
	}
	return gen.UpdateAssociationRequisites200JSONResponse(requisitesBody(r)), nil
}

func requisitesBody(r domain.Requisites) gen.AssociationRequisites {
	null := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	return gen.AssociationRequisites{Phone: null(r.Phone), Email: null(r.Email), Iban: null(r.IBAN), BankName: null(r.BankName)}
}

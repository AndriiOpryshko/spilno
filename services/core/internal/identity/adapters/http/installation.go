package http

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/identity/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/httpapi"
)

type (
	openAssociationFunc   func(ctx context.Context, name, edrpou, address, operatorEmail string) (uuid.UUID, error)
	updateAssociationFunc func(ctx context.Context, id uuid.UUID, name, edrpou, address string) error
)

// EnableInstallation turns openAssociation and updateAssociation on; errExists is the refusal of a second opening.
func (h *Handler) EnableInstallation(open openAssociationFunc, update updateAssociationFunc, errExists error) {
	h.openAssociation, h.updateAssociation, h.errExists = open, update, errExists
}

func trimmed(in gen.AssociationInput) (name, edrpou, address string) {
	return strings.TrimSpace(in.AssociationName), strings.TrimSpace(in.Edrpou), strings.TrimSpace(in.AssociationAddress)
}

func installationProblem(status int, code, detail string) gen.Problem {
	return gen.Problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Detail: &detail, Code: &code}
}

func invalidAssociation(fe *domain.CodedFieldsError) gen.Problem {
	p := installationProblem(http.StatusUnprocessableEntity, fe.Code, "The association is not valid.")
	p.Errors = fieldErrors(fe.Fields)
	return p
}

func (h *Handler) OpenAssociation(ctx context.Context, req gen.OpenAssociationRequestObject) (gen.OpenAssociationResponseObject, error) {
	if h.signIn == nil || h.openAssociation == nil {
		return nil, httpapi.ErrNotImplemented
	}
	p, err := h.signIn.Principal(ctx, tokenOf(ctx))
	if errors.Is(err, app.ErrNoSession) {
		return gen.OpenAssociation401ApplicationProblemPlusJSONResponse{SessionRequiredApplicationProblemPlusJSONResponse: sessionRequired()}, nil
	}
	if err != nil {
		return nil, err
	}
	if !p.IsOperator {
		return gen.OpenAssociation403ApplicationProblemPlusJSONResponse{NotOperatorApplicationProblemPlusJSONResponse: gen.NotOperatorApplicationProblemPlusJSONResponse(
			installationProblem(http.StatusForbidden, domain.CodeNotOperator, "Only the admin may do this."))}, nil
	}
	name, edrpou, address := trimmed(*req.Body)
	id, err := h.openAssociation(ctx, name, edrpou, address, p.Email)
	var fe *domain.CodedFieldsError
	switch {
	case errors.As(err, &fe):
		return gen.OpenAssociation422ApplicationProblemPlusJSONResponse(invalidAssociation(fe)), nil
	case errors.Is(err, h.errExists), errors.Is(err, ports.ErrAssociationConnected):
		return gen.OpenAssociation409ApplicationProblemPlusJSONResponse(installationProblem(http.StatusConflict,
			domain.CodeAssociationAlreadyConnected, "This installation already has its association.")), nil
	case err != nil:
		return nil, err
	}
	return gen.OpenAssociation201JSONResponse{Id: id, Name: name, Edrpou: edrpou, Address: address}, nil
}

// UpdateAssociation runs on the guard's transaction, which has decided who may. No history: the last save wins.
func (h *Handler) UpdateAssociation(ctx context.Context, req gen.UpdateAssociationRequestObject) (gen.UpdateAssociationResponseObject, error) {
	if h.updateAssociation == nil {
		return nil, httpapi.ErrNotImplemented
	}
	name, edrpou, address := trimmed(*req.Body)
	var fe *domain.CodedFieldsError
	if err := domain.ValidateAssociation(name, edrpou, address); errors.As(err, &fe) {
		return gen.UpdateAssociation422ApplicationProblemPlusJSONResponse(invalidAssociation(fe)), nil
	}
	err := h.updateAssociation(ctx, req.AssociationId, name, edrpou, address)
	if errors.Is(err, ports.ErrAssociationConnected) {
		return gen.UpdateAssociation409ApplicationProblemPlusJSONResponse(installationProblem(http.StatusConflict,
			domain.CodeAssociationAlreadyConnected, "Another association has this code.")), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.UpdateAssociation200JSONResponse{Id: req.AssociationId, Name: name, Edrpou: edrpou, Address: address}, nil
}

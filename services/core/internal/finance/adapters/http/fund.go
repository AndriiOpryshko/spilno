package http

import (
	"context"
	"errors"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
)

// GetAssociationFund and UpdateAssociationFund run on the guard's transaction, which has decided who may.
func (h *Handler) GetAssociationFund(ctx context.Context, req gen.GetAssociationFundRequestObject) (gen.GetAssociationFundResponseObject, error) {
	f, err := h.funds.Get(ports.WithAssociation(ctx, req.AssociationId))
	if err != nil {
		return nil, err
	}
	return gen.GetAssociationFund200JSONResponse(fundBody(f)), nil
}

func (h *Handler) UpdateAssociationFund(ctx context.Context, req gen.UpdateAssociationFundRequestObject) (gen.UpdateAssociationFundResponseObject, error) {
	// The request validator rejects a missing body before this runs.
	b := req.Body
	in := domain.Fund{
		HasManagingCompany: b.HasManagingCompany, CompanyManagesFund: b.CompanyManagesFund,
		Name: value(b.Name), IBAN: value(b.Iban), BankName: value(b.BankName),
		ContributionKopiyky: b.ContributionKopiyky, ServiceFeeKopiyky: b.ServiceFeeKopiyky,
		ManagingCompanyName: value(b.ManagingCompanyName), ManagingCompanyEDRPOU: value(b.ManagingCompanyEdrpou),
		ContractDocumentID: b.ContractDocumentId, AgreementDocumentID: b.AgreementDocumentId,
	}
	if b.AgreementSignedOn != nil {
		in.AgreementSignedOn = &b.AgreementSignedOn.Time
	}
	f, err := h.funds.Save(ports.WithAssociation(ctx, req.AssociationId), in)
	if v, ok := errors.AsType[*domain.ValidationError](err); ok {
		return gen.UpdateAssociationFund422ApplicationProblemPlusJSONResponse(validationProblem(v)), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.UpdateAssociationFund200JSONResponse(fundBody(f)), nil
}

func fundBody(f domain.Fund) gen.AssociationFund {
	null := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	out := gen.AssociationFund{
		HasManagingCompany: f.HasManagingCompany, CompanyManagesFund: f.CompanyManagesFund,
		Name: null(f.Name), Iban: null(f.IBAN), BankName: null(f.BankName),
		ContributionKopiyky: f.ContributionKopiyky, ServiceFeeKopiyky: f.ServiceFeeKopiyky,
		ManagingCompanyName: null(f.ManagingCompanyName), ManagingCompanyEdrpou: null(f.ManagingCompanyEDRPOU),
		ContractDocumentId: f.ContractDocumentID, AgreementDocumentId: f.AgreementDocumentID, ContractId: f.ContractID,
	}
	if f.AgreementSignedOn != nil {
		out.AgreementSignedOn = &openapi_types.Date{Time: *f.AgreementSignedOn}
	}
	return out
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

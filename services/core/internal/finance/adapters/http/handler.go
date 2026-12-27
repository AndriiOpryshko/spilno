// Package http adapts the finance context's use cases to the generated strict server.
package http

import (
	"cmp"
	"context"
	"errors"
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/http/gen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
)

type Handler struct {
	contracts *app.ContractService
	funds     *app.FundService
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(contracts *app.ContractService, funds *app.FundService) *Handler {
	return &Handler{contracts: contracts, funds: funds}
}

func (h *Handler) CreateContract(ctx context.Context, req gen.CreateContractRequestObject) (gen.CreateContractResponseObject, error) {
	ctx = ports.WithAssociation(ctx, req.AssociationId)
	// The request validator rejects a missing body before this runs.
	b := req.Body
	terms := domain.ContractTerms{
		Counterparty: b.Counterparty,
		AmountCents:  b.AmountCents,
		Currency:     domain.Currency(b.Currency),
		SignedAt:     b.SignedAt.Time,
	}
	if b.EndsAt != nil {
		terms.EndsAt = &b.EndsAt.Time
	}
	if b.AmountPeriod != nil {
		terms.AmountPeriod = domain.AmountPeriod(*b.AmountPeriod)
	}
	c, err := h.contracts.Create(ctx, terms)
	if v, ok := errors.AsType[*domain.ValidationError](err); ok {
		return gen.CreateContract422ApplicationProblemPlusJSONResponse{
			UnprocessableEntityApplicationProblemPlusJSONResponse: validationProblem(v),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.CreateContract201JSONResponse(toAPI(c)), nil
}

func (h *Handler) GetContract(ctx context.Context, req gen.GetContractRequestObject) (gen.GetContractResponseObject, error) {
	ctx = ports.WithAssociation(ctx, req.AssociationId)
	c, err := h.contracts.Get(ctx, req.Id)
	if errors.Is(err, domain.ErrContractNotFound) {
		return gen.GetContract404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: gen.NotFoundApplicationProblemPlusJSONResponse{
				Type:   "about:blank",
				Title:  "Not Found",
				Status: http.StatusNotFound,
				Detail: ptr("no contract with id " + req.Id.String()),
			},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetContract200JSONResponse(toAPI(c)), nil
}

func (h *Handler) ListContracts(ctx context.Context, req gen.ListContractsRequestObject) (gen.ListContractsResponseObject, error) {
	ctx = ports.WithAssociation(ctx, req.AssociationId)
	var limit int
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var cursor string
	if req.Params.Cursor != nil {
		cursor = *req.Params.Cursor
	}
	var filter ports.ContractFilter
	if f := req.Params.UahEquivalent; f != nil {
		// The request validator already refuses other values; an unknown one
		// must not widen the answer to every contract if it ever gets here.
		if !f.Valid() {
			return queryProblem("/query/uah_equivalent", "must be one of: missing"), nil
		}
		filter.MissingUAHEquivalent = *f == gen.ListContractsParamsUahEquivalentMissing
	}
	page, err := h.contracts.List(ctx, filter, limit, cursor)
	if errors.Is(err, app.ErrInvalidCursor) {
		return queryProblem("/query/cursor", "is not a cursor returned by this endpoint"), nil
	}
	if err != nil {
		return nil, err
	}
	out := gen.ListContracts200JSONResponse{Items: make([]gen.Contract, len(page.Items))}
	for i, c := range page.Items {
		out.Items[i] = toAPI(c)
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return out, nil
}

// queryProblem is the 422 answer of listContracts naming one query parameter.
func queryProblem(pointer, detail string) gen.ListContracts422ApplicationProblemPlusJSONResponse {
	return gen.ListContracts422ApplicationProblemPlusJSONResponse{
		UnprocessableEntityApplicationProblemPlusJSONResponse: gen.UnprocessableEntityApplicationProblemPlusJSONResponse{
			Type:   "about:blank",
			Title:  "Validation failed",
			Status: http.StatusUnprocessableEntity,
			Errors: &[]gen.FieldError{{Pointer: pointer, Detail: detail}},
		},
	}
}

// ResolveContractUahEquivalent works out a missing equivalent once and answers the contract.
func (h *Handler) ResolveContractUahEquivalent(ctx context.Context, req gen.ResolveContractUahEquivalentRequestObject) (gen.ResolveContractUahEquivalentResponseObject, error) {
	ctx = ports.WithAssociation(ctx, req.AssociationId)
	c, err := h.contracts.ResolveUAHEquivalent(ctx, req.Id)
	if errors.Is(err, domain.ErrContractNotFound) {
		return gen.ResolveContractUahEquivalent404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: gen.NotFoundApplicationProblemPlusJSONResponse{
				Type:   "about:blank",
				Title:  "Not Found",
				Status: http.StatusNotFound,
				Detail: ptr("no contract with id " + req.Id.String()),
			},
		}, nil
	}
	if de, ok := errors.AsType[*domain.DomainError](err); ok {
		switch de.Code {
		case domain.CodeEquivalentNotApplicable:
			return equivalentConflict(de.Code, "a hryvnia contract has no equivalent"), nil
		case domain.CodeEquivalentOutOfRange:
			return equivalentConflict(de.Code, "the hryvnia equivalent of this amount is out of range"), nil
		case domain.CodeRateNotPublished:
			return equivalentConflict(de.Code, "the rate for the signing day is not published"), nil
		case domain.CodeRateUnavailable:
			return gen.ResolveContractUahEquivalent503ApplicationProblemPlusJSONResponse{
				RateUnavailableApplicationProblemPlusJSONResponse: gen.RateUnavailableApplicationProblemPlusJSONResponse{
					Type:   "about:blank",
					Title:  "Service Unavailable",
					Status: http.StatusServiceUnavailable,
					Code:   ptr(de.Code),
					Detail: ptr("the rate source did not answer"),
				},
			}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return gen.ResolveContractUahEquivalent200JSONResponse(toAPI(c)), nil
}

// equivalentConflict is the 409 answer shared by the equivalent-specific conflicts.
func equivalentConflict(code, detail string) gen.ResolveContractUahEquivalent409ApplicationProblemPlusJSONResponse {
	return gen.ResolveContractUahEquivalent409ApplicationProblemPlusJSONResponse{
		UahEquivalentConflictApplicationProblemPlusJSONResponse: gen.UahEquivalentConflictApplicationProblemPlusJSONResponse{
			Type:   "about:blank",
			Title:  "Conflict",
			Status: http.StatusConflict,
			Code:   ptr(code),
			Detail: ptr(detail),
		},
	}
}

// bodyPointers maps domain fields to their JSON pointer in NewContract and AssociationFundInput, the
// same pointer shape the request validator reports.
var bodyPointers = map[string]string{
	domain.FieldCounterparty: "/counterparty",
	domain.FieldAmountCents:  "/amount_cents",
	domain.FieldCurrency:     "/currency",
	domain.FieldEndsAt:       "/ends_at",
	domain.FieldAmountPeriod: "/amount_period",

	domain.FieldName:                  "/name",
	domain.FieldIBAN:                  "/iban",
	domain.FieldBankName:              "/bank_name",
	domain.FieldContribution:          "/contribution_kopiyky",
	domain.FieldServiceFee:            "/service_fee_kopiyky",
	domain.FieldAgreementSignedOn:     "/agreement_signed_on",
	domain.FieldManagingCompanyName:   "/managing_company_name",
	domain.FieldManagingCompanyEDRPOU: "/managing_company_edrpou",
	domain.FieldContractDocument:      "/contract_document_id",
	domain.FieldAgreementDocument:     "/agreement_document_id",
	domain.FieldCompanyManagesFund:    "/company_manages_fund",
}

func validationProblem(v *domain.ValidationError) gen.UnprocessableEntityApplicationProblemPlusJSONResponse {
	errs := make([]gen.FieldError, len(v.Fields))
	for i, f := range v.Fields {
		errs[i] = gen.FieldError{Pointer: bodyPointers[f.Field], Detail: f.Detail}
	}
	return gen.UnprocessableEntityApplicationProblemPlusJSONResponse{
		Type:   "about:blank",
		Title:  "Validation failed",
		Status: http.StatusUnprocessableEntity,
		Errors: &errs,
	}
}

func toAPI(c domain.Contract) gen.Contract {
	out := gen.Contract{
		Id:           c.ID,
		Counterparty: c.Counterparty,
		AmountCents:  c.AmountCents,
		Currency:     gen.Currency(c.Currency),
		SignedAt:     openapi_types.Date{Time: c.SignedAt},
		AmountPeriod: gen.AmountPeriod(cmp.Or(c.AmountPeriod, domain.AmountOneOff)),
		CreatedAt:    c.CreatedAt.UTC(),
		UpdatedAt:    c.UpdatedAt.UTC(),
	}
	if c.EndsAt != nil {
		out.EndsAt = &openapi_types.Date{Time: *c.EndsAt}
	}
	if c.UAHEquivalent != nil {
		out.UahEquivalent = &gen.UahEquivalent{
			AmountKopiyky: c.UAHEquivalent.AmountKopiyky,
			Rate:          c.UAHEquivalent.Rate.Decimal(),
			RateDate:      openapi_types.Date{Time: c.SignedAt},
			Source:        gen.UahEquivalentSourceNBU,
		}
	}
	return out
}

func ptr[T any](v T) *T { return &v }

package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
)

// Funds reads and writes the fund and its contract on the transaction in ctx (db.InAssociation).
type Funds struct{ contracts Contracts }

var _ ports.FundRepository = (*Funds)(nil)

func NewFunds() *Funds { return &Funds{} }

func (s *Funds) Fund(ctx context.Context) (domain.Fund, error) {
	q, err := queries(ctx)
	if err != nil {
		return domain.Fund{}, err
	}
	r, err := q.GetFund(ctx, associationID(ctx))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Fund{}, nil
	}
	if err != nil {
		return domain.Fund{}, err
	}
	f := domain.Fund{
		HasManagingCompany: r.HasManagingCompany, CompanyManagesFund: r.CompanyManagesFund,
		Name: r.Name.String, IBAN: r.Iban.String, BankName: r.BankName.String,
		ManagingCompanyName: r.ManagingCompanyName.String, ManagingCompanyEDRPOU: r.ManagingCompanyEdrpou.String,
		ContractDocumentID: uuidPtr(r.ContractDocumentID), AgreementDocumentID: uuidPtr(r.AgreementDocumentID),
		ContractID: uuidPtr(r.ContractID),
	}
	if r.ContributionKopiyky.Valid {
		f.ContributionKopiyky = &r.ContributionKopiyky.Int64
	}
	if r.AmountCents.Valid {
		f.ServiceFeeKopiyky = &r.AmountCents.Int64
	}
	if r.SignedAt.Valid {
		f.AgreementSignedOn = &r.SignedAt.Time
	}
	return f, nil
}

func (s *Funds) LockFund(ctx context.Context) (*uuid.UUID, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	if err := q.AddFund(ctx, associationID(ctx)); err != nil {
		return nil, err
	}
	id, err := q.LockFund(ctx, associationID(ctx))
	return uuidPtr(id), err
}

func (s *Funds) SaveFund(ctx context.Context, f domain.Fund) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	var contribution pgtype.Int8
	if f.ContributionKopiyky != nil {
		contribution = pgtype.Int8{Int64: *f.ContributionKopiyky, Valid: true}
	}
	return q.SaveFund(ctx, sqlcgen.SaveFundParams{
		AssociationID:      associationID(ctx),
		HasManagingCompany: f.HasManagingCompany, CompanyManagesFund: f.CompanyManagesFund,
		Name: optText(f.Name), Iban: optText(f.IBAN), BankName: optText(f.BankName),
		ContributionKopiyky: contribution,
		ManagingCompanyName: optText(f.ManagingCompanyName), ManagingCompanyEdrpou: optText(f.ManagingCompanyEDRPOU),
		ContractDocumentID: optUUID(f.ContractDocumentID), AgreementDocumentID: optUUID(f.AgreementDocumentID),
		ContractID: optUUID(f.ContractID),
	})
}

func (s *Funds) CreateContract(ctx context.Context, t domain.ContractTerms) (uuid.UUID, error) {
	c, err := s.contracts.Create(ctx, t, nil)
	return c.ID, err
}

func (s *Funds) UpdateContract(ctx context.Context, id uuid.UUID, t domain.ContractTerms) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.UpdateContractTerms(ctx, sqlcgen.UpdateContractTermsParams{
		ID: optUUID(&id), AssociationID: associationID(ctx),
		Counterparty: t.Counterparty, AmountCents: t.AmountCents,
		SignedAt: pgtype.Date{Time: t.SignedAt, Valid: true},
	})
}

func (s *Funds) DeleteContract(ctx context.Context, id uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.DeleteContract(ctx, sqlcgen.DeleteContractParams{ID: optUUID(&id), AssociationID: associationID(ctx)})
}

// LinksDocument reports whether the fund of the association links any of the documents.
func (s *Funds) LinksDocument(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	ids := make([]pgtype.UUID, len(documents))
	for i := range documents {
		ids[i] = optUUID(&documents[i])
	}
	return q.FundLinksDocument(ctx, sqlcgen.FundLinksDocumentParams{AssociationID: optUUID(&association), Ids: ids})
}

func optText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func optUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func uuidPtr(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	u := uuid.UUID(id.Bytes)
	return &u
}

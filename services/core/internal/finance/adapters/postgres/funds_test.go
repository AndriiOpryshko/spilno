package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

// One association never sees, changes or deletes another's fund and its contract.
func TestFundIsScopedToItsAssociation(t *testing.T) {
	pool, a, b := testdb.NewTwoAssociations(t)
	repo := postgres.NewFunds()
	fee, day := int64(50000), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mine := domain.Fund{HasManagingCompany: true, CompanyManagesFund: true, Name: "Test fund", ManagingCompanyName: "Test company", ServiceFeeKopiyky: &fee, AgreementSignedOn: &day}
	document := uuid.New()
	mine.ContractDocumentID = &document

	var contract uuid.UUID
	inAssoc(t, pool, a, func(ctx context.Context) {
		if _, err := repo.LockFund(ctx); err != nil {
			t.Fatal(err)
		}
		id, err := repo.CreateContract(ctx, mine.ServiceContract())
		if err != nil {
			t.Fatal(err)
		}
		contract, mine.ContractID = id, &id
		if err := repo.SaveFund(ctx, mine); err != nil {
			t.Fatal(err)
		}
	})
	inAssoc(t, pool, b, func(ctx context.Context) {
		if got, err := repo.Fund(ctx); err != nil || got.HasManagingCompany || got.Name != "" || got.ContractID != nil {
			t.Errorf("B's fund = %+v, %v; want none", got, err)
		}
		// Asking by A's id changes nothing under B's policy.
		asA := ports.WithAssociation(ctx, uuid.MustParse(a))
		if got, err := repo.Fund(asA); err != nil || got.Name != "" {
			t.Errorf("A's fund as B = %+v, %v; want none", got, err)
		}
		if linked, err := repo.LinksDocument(ctx, uuid.MustParse(a), []uuid.UUID{document}); err != nil || linked {
			t.Errorf("A's link as B = %v, %v", linked, err)
		}
		otherFee, otherDay := fee+1, day.AddDate(0, 1, 0)
		other := domain.Fund{Name: "Other fund", ManagingCompanyName: "Other company", ServiceFeeKopiyky: &otherFee, AgreementSignedOn: &otherDay}
		if err := repo.SaveFund(asA, other); err != nil {
			t.Fatal(err)
		}
		if err := repo.UpdateContract(asA, contract, other.ServiceContract()); err != nil {
			t.Fatal(err)
		}
		if err := repo.DeleteContract(asA, contract); err != nil {
			t.Fatal(err)
		}
	})
	inAssoc(t, pool, a, func(ctx context.Context) {
		got, err := repo.Fund(ctx)
		if err != nil || !got.HasManagingCompany || !got.CompanyManagesFund || got.Name != "Test fund" || got.ServiceFeeKopiyky == nil || *got.ServiceFeeKopiyky != fee ||
			got.AgreementSignedOn == nil || !got.AgreementSignedOn.Equal(day) {
			t.Errorf("A's fund = %+v, %v", got, err)
		}
		c, err := postgres.NewContracts().Get(ctx, contract)
		if err != nil || c.Counterparty != "Test company" {
			t.Errorf("A's contract = %+v, %v", c, err)
		}
		if linked, err := repo.LinksDocument(ctx, uuid.MustParse(a), []uuid.UUID{uuid.New(), document}); err != nil || !linked {
			t.Errorf("A's link = %v, %v; want it", linked, err)
		}
	})
}

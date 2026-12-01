package finance_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
)

// Issue #70 AC-4: contracts without an equivalent in another association are
// never listed, and a person off that association's roster gets 403
// identity.not_current_member. The member is on A's roster only; B holds its
// own contract without an equivalent. The listing query also filters by
// association_id, so the last check reads without that filter to prove the
// row-level security of contracts hides B's row on its own.
func TestListContractsMissingUahEquivalentIsScopedToTheAssociation(t *testing.T) {
	pool, a, b := testdb.NewTwoAssociations(t)
	srv, _, _ := newGuardedEnvOn(t, pool, finance.Config{Rates: &fakeRates{err: domain.ErrRateUnavailable}}, a)

	inA := createEq(t, contractsURL(srv, a), contractBody("USD", 1))

	bID := uuid.MustParse(b)
	var inB uuid.UUID
	err := db.InAssociation(context.Background(), pool, bID, "seed@example.test", func(ctx context.Context) error {
		c, err := postgres.NewContracts().Create(ports.WithAssociation(ctx, bID), domain.ContractTerms{
			Counterparty: "Test Counterparty",
			AmountCents:  5000,
			Currency:     domain.CurrencyEUR,
			SignedAt:     time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
		}, nil)
		inB = c.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	var page eqPage
	do(t, "GET", contractsURL(srv, a)+"?uah_equivalent=missing", "", http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != inA {
		t.Errorf("missing under A = %+v, want only A's contract %s (B's is %s)", page.Items, inA, inB)
	}

	var p coded
	do(t, "GET", contractsURL(srv, b)+"?uah_equivalent=missing", "", http.StatusForbidden, &p)
	if p.Code != "identity.not_current_member" {
		t.Errorf("non-member of B: code = %q, want identity.not_current_member", p.Code)
	}

	var visible []uuid.UUID
	err = db.InAssociation(context.Background(), pool, uuid.MustParse(a), "", func(ctx context.Context) error {
		tx, err := db.From(ctx)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM contracts WHERE uah_amount_kopiyky IS NULL`)
		if err != nil {
			return err
		}
		visible, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(visible) != 1 || visible[0].String() != inA {
		t.Errorf("rows without an equivalent visible under A with no association filter = %v, want only %s (B's %s hidden by RLS)", visible, inA, inB)
	}
}

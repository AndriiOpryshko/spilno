package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// beforeRequisites stops just short of 00064.
const beforeRequisites = 63

// An upgrade keeps the contracts as they are: no period is written over them, NULL reads as one-off.
func TestFundMigrationsKeepContracts(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, beforeRequisites); err != nil {
		t.Fatalf("down to %d: %v", beforeRequisites, err)
	}
	const assoc = "00000000-0000-7000-8000-0000000000c1"
	for _, query := range []string{
		`INSERT INTO associations (id, name, state) VALUES ('` + assoc + `', 'Test Association', 'connected')`,
		`INSERT INTO contracts (counterparty, amount_cents, currency, signed_at, association_id)
			VALUES ('Test Counterparty', 100, 'UAH', '2026-01-01', '` + assoc + `')`,
	} {
		if _, err := pool.Exec(ctx, query); err != nil {
			t.Fatalf("%q: %v", query, err)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	var kept int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM contracts WHERE amount_period IS NULL`).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("contracts without a period = %d, %v; want 1", kept, err)
	}
	if _, err := provider.DownTo(ctx, beforeRequisites); err != nil {
		t.Fatalf("down again: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM contracts`).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("contracts after down = %d, %v; want 1", kept, err)
	}
}

package postgres_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// beforeOptionalSettingsAuthor stops just short of 00063; goose accepts a target that no file has.
const beforeOptionalSettingsAuthor = 62

func TestSettingsAuthorMigrationKeepsRevisions(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	if _, err := provider.UpTo(ctx, beforeOptionalSettingsAuthor); err != nil {
		t.Fatalf("up to %d: %v", beforeOptionalSettingsAuthor, err)
	}

	const (
		assoc  = "00000000-0000-7000-8000-0000000000c1"
		member = "00000000-0000-7000-8000-0000000000d1"
		insert = `INSERT INTO association_settings (id, association_id, meeting_form, signers, register_start_number, created_by_member_id)
			VALUES (gen_random_uuid(), $1, 'form', 'signers', 1, $2)`
	)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("%q: %v", query, err)
		}
	}
	exec(`INSERT INTO associations (id, name, state) VALUES ($1, 'Test Association', 'connected')`, assoc)
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(insert, assoc, member)

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	var kept int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM association_settings WHERE created_by_member_id = $1`, member).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("revisions of the member = %d, %v; want 1", kept, err)
	}
	exec(insert, assoc, nil)
	if _, err := provider.DownTo(ctx, beforeOptionalSettingsAuthor); err == nil || !strings.Contains(err.Error(), "created_by_member_id") {
		t.Fatalf("down with a revision of the admin = %v, want a refusal on created_by_member_id", err)
	}
	exec(`DELETE FROM association_settings WHERE created_by_member_id IS NULL`)
	if _, err := provider.DownTo(ctx, beforeOptionalSettingsAuthor); err != nil {
		t.Fatalf("down to %d: %v", beforeOptionalSettingsAuthor, err)
	}
}

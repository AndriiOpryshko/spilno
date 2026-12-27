package governance_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// TestReadingMigrationsKeepCards seeds a card at the last schema without readings (version 58) and migrates.
func TestReadingMigrationsKeepCards(t *testing.T) {
	ctx := context.Background()
	_, owner, a, _ := testdb.NewTwoAssociationsWithOwner(t)
	sqlDB := stdlib.OpenDBFromPool(owner)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 58); err != nil {
		t.Fatalf("down to 58: %v", err)
	}

	assoc := uuid.MustParse(a)
	member, file, doc := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
	}
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(`INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
		VALUES ($1, $2, 'd1', 'r1', sha256('x'), 1, 'application/pdf', 'test.pdf', $3)`, file, assoc, member)
	exec(`INSERT INTO case_documents (id, association_id, file_id, created_by_member_id) VALUES ($1, $2, $3, $4)`, doc, assoc, file, member)
	exec(`INSERT INTO document_card_revisions (id, association_id, document_id, revision, number, total_kopiyky, currency,
		amounts_state, created_by_member_id) VALUES (uuidv7(), $1, $2, 1, '14', 5130000, 'UAH', 'needs_review', $3)`, assoc, doc, member)

	cards := func() (out string) {
		t.Helper()
		if err := owner.QueryRow(ctx, `SELECT jsonb_agg(to_jsonb(c) - '{reading_id,counterparty_code}'::text[])::text FROM document_card_revisions c`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := cards()
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	if after := cards(); after != before {
		t.Errorf("cards = %s, want unchanged %s", after, before)
	}
	var marked int
	if err := owner.QueryRow(ctx, `SELECT count(reading_id) FROM document_card_revisions`).Scan(&marked); err != nil || marked != 0 {
		t.Errorf("cards with a reading = %d (%v), want 0", marked, err)
	}
}

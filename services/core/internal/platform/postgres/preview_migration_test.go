package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// AC-102: 00074 lets a preview have no number, and its Down keeps one as a void copy.
func TestPrintCopyNumberMigrationKeepsPreviews(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	const (
		assoc = "00000000-0000-7000-8000-0000000000c1"
		id    = "00000000-0000-7000-8000-0000000000d1"
	)
	exec := func(q string) {
		t.Helper()
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`INSERT INTO board_members (id, association_id) VALUES ('` + id + `', '` + assoc + `')`)
	exec(`INSERT INTO meetings (id, title, held_at, association_id) VALUES ('` + id + `', 'Test meeting', now(), '` + assoc + `')`)
	exec(`INSERT INTO protocols (id, association_id, meeting_id, state, revision, created_by_member_id)
		VALUES ('` + id + `', '` + assoc + `', '` + id + `', 'ready_for_vote', 1, '` + id + `')`)
	exec(`INSERT INTO files (id, association_id, original_name, media_type, size_bytes, sha256, drive_file_id, drive_revision_id)
		VALUES ('` + id + `', '` + assoc + `', 'test.pdf', 'application/pdf', 1, '\x00', 'file', 'rev')`)
	exec(`INSERT INTO print_copies (id, association_id, protocol_id, protocol_revision, number, file_id, requested_by_member_id)
		VALUES ('` + id + `', '` + assoc + `', '` + id + `', 1, NULL, '` + id + `', '` + id + `')`)

	if _, err := provider.DownTo(ctx, 73); err != nil {
		t.Fatalf("down with a preview: %v", err)
	}
	var number int
	var void bool
	if err := pool.QueryRow(ctx, `SELECT number, voided_at IS NOT NULL FROM print_copies`).Scan(&number, &void); err != nil || number != 0 || !void {
		t.Fatalf("preview after down = number %d, void %v, %v; want 0, true", number, void, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

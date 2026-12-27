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

// lastBeforeLibrary is the live version before the document library (ADR-0019).
const lastBeforeLibrary = 52

// TestLibraryMigrationKeepsCaseDocuments applies the library migrations over a справа that holds two
// versions of a document, and expects both rows unchanged (AC-45, AC-46).
func TestLibraryMigrationKeepsCaseDocuments(t *testing.T) {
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
	if _, err := provider.UpTo(ctx, lastBeforeLibrary); err != nil {
		t.Fatalf("up to %d: %v", lastBeforeLibrary, err)
	}

	const (
		assoc  = "00000000-0000-7000-8000-0000000000c1"
		member = "00000000-0000-7000-8000-0000000000d1"
		caseID = "00000000-0000-7000-8000-0000000000e1"
		file1  = "00000000-0000-7000-8000-0000000000f1"
		file2  = "00000000-0000-7000-8000-0000000000f2"
		file3  = "00000000-0000-7000-8000-0000000000f3"
		doc1   = "00000000-0000-7000-8000-000000000101"
		doc2   = "00000000-0000-7000-8000-000000000102"
		doc3   = "00000000-0000-7000-8000-000000000103"
	)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
	}
	exec(`INSERT INTO associations (id, name, state) VALUES ($1, 'Test Association', 'connected')`, assoc)
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(`INSERT INTO cases (id, association_id, title, created_by_member_id) VALUES ($1, $2, 'Test case', $3)`, caseID, assoc, member)
	for _, f := range []string{file1, file2, file3} {
		exec(`INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
			VALUES ($1::uuid, $2, $1::text, 'r1', sha256('x'), 1, 'application/pdf', 'test.pdf', $3)`, f, assoc, member)
	}
	const insertDoc = `INSERT INTO case_documents (id, association_id, case_id, file_id, previous_version_id, document_date, created_by_member_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	exec(insertDoc, doc1, assoc, caseID, file1, nil, "2026-10-01", member)
	exec(insertDoc, doc2, assoc, caseID, file2, doc1, "2026-10-02", member)

	snapshot := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `SELECT string_agg(concat_ws('|', id, case_id, previous_version_id, document_date, created_at), ',' ORDER BY id)
			FROM case_documents`).Scan(&s); err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		return s
	}
	before := snapshot()
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	if after := snapshot(); after != before {
		t.Errorf("case_documents changed:\n before %s\n after  %s", before, after)
	}

	exec(insertDoc, doc3, assoc, nil, file3, nil, nil, member)
	if _, err := provider.DownTo(ctx, lastBeforeLibrary); err == nil || !strings.Contains(err.Error(), "case_id") {
		t.Fatalf("down with a library document = %v, want a refusal on case_id", err)
	}
	exec(`DELETE FROM case_documents WHERE id = $1`, doc3)
	if _, err := provider.DownTo(ctx, lastBeforeLibrary); err != nil {
		t.Fatalf("down to %d: %v", lastBeforeLibrary, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-apply: %v", err)
	}
	if after := snapshot(); after != before {
		t.Errorf("case_documents after down and up:\n before %s\n after  %s", before, after)
	}
}

package governance_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/pdfpages"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/app"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// TestLibraryShowsDocumentsFromBeforeIt seeds a справа with two versions of a document at the last schema
// without the library (version 52), migrates, and reads it through the library (AC-46).
func TestLibraryShowsDocumentsFromBeforeIt(t *testing.T) {
	ctx := context.Background()
	pool, owner, a, _ := testdb.NewTwoAssociationsWithOwner(t)
	sqlDB := stdlib.OpenDBFromPool(owner)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 52); err != nil {
		t.Fatalf("down to 52: %v", err)
	}

	assoc := uuid.MustParse(a)
	member, caseID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	file1, file2 := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	first, latest := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
	}
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(`INSERT INTO cases (id, association_id, title, created_by_member_id) VALUES ($1, $2, 'Test case', $3)`, caseID, assoc, member)
	for _, f := range []uuid.UUID{file1, file2} {
		exec(`INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
			VALUES ($1, $2, $3, 'r1', sha256('x'), 1, 'application/pdf', 'test.pdf', $4)`, f, assoc, f.String(), member)
	}
	const insertDoc = `INSERT INTO case_documents (id, association_id, case_id, file_id, previous_version_id, created_by_member_id)
		VALUES ($1, $2, $3, $4, $5, $6)`
	exec(insertDoc, first, assoc, caseID, file1, nil, member)
	exec(insertDoc, latest, assoc, caseID, file2, first, member)

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}

	library := app.NewDocumentService(postgres.NewDocuments(), postgres.NewCases(), postgres.NewRoster(), postgres.NewFiles(), pdfpages.New(), nil, nil)
	err = db.InAssociation(ctx, pool, assoc, "head@example.test", func(ctx context.Context) error {
		page, err := library.List(ctx, assoc, ports.DocumentFilter{}, 0, "")
		if err != nil {
			return err
		}
		if len(page.Items) != 1 || page.Items[0].ID != latest {
			t.Fatalf("listed %+v, want only the latest version %s", page.Items, latest)
		}
		doc, err := library.Get(ctx, assoc, latest)
		if err != nil {
			return err
		}
		if doc.Card.Revision != 0 || doc.Card.Kind != nil || doc.Card.Number != nil || doc.Card.Total.Kopiyky != nil {
			t.Errorf("card = %+v, want an empty one", doc.Card)
		}
		if len(doc.Versions) != 2 || doc.Versions[0].ID != first || doc.Versions[1].ID != latest || doc.Superseded {
			t.Errorf("versions = %+v, superseded %v, want %s then %s", doc.Versions, doc.Superseded, first, latest)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

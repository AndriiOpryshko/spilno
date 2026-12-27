package governance_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// TestOpenProtocolsKeepTheirDocuments seeds a draft and a signed protocol started from a справа at the last
// schema without agenda_item_documents (version 55), migrates, and checks what the backfill linked (AC-66).
func TestOpenProtocolsKeepTheirDocuments(t *testing.T) {
	ctx := context.Background()
	_, owner, a, _ := testdb.NewTwoAssociationsWithOwner(t)
	sqlDB := stdlib.OpenDBFromPool(owner)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 55); err != nil {
		t.Fatalf("down to 55: %v", err)
	}

	assoc := uuid.MustParse(a)
	id := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
	}
	member, caseID := id(), id()
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(`INSERT INTO cases (id, association_id, title, created_by_member_id) VALUES ($1, $2, 'Test case', $3)`, caseID, assoc, member)
	document := func(previous *uuid.UUID) uuid.UUID {
		file, doc := id(), id()
		exec(`INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
			VALUES ($1, $2, $3, 'r1', sha256('x'), 1, 'application/pdf', 'test.pdf', $4)`, file, assoc, file.String(), member)
		exec(`INSERT INTO case_documents (id, association_id, case_id, file_id, previous_version_id, created_by_member_id)
			VALUES ($1, $2, $3, $4, $5, $6)`, doc, assoc, caseID, file, previous, member)
		return doc
	}
	first := document(nil)
	latest, second := document(&first), document(nil)

	// protocol stores a protocol of its own meeting with one item from the справа, its wording and a слот with a value.
	protocol := func(state string) (item uuid.UUID) {
		meeting, protocol, item, slot := id(), id(), id(), id()
		exec(`INSERT INTO meetings (id, association_id, title, kind, held_at, ends_at, location, quorum_required)
			VALUES ($1, $2, 'Test meeting', 'REGULAR', now(), now() + interval '1 hour', 'Test hall', true)`, meeting, assoc)
		exec(`INSERT INTO protocols (id, association_id, meeting_id, state, revision, created_by_member_id)
			VALUES ($1, $2, $3, $4, 1, $5)`, protocol, assoc, meeting, state, member)
		exec(`INSERT INTO agenda_items (id, association_id, protocol_id, case_id, position) VALUES ($1, $2, $3, $4, 1)`,
			item, assoc, protocol, caseID)
		exec(`INSERT INTO agenda_item_versions (id, association_id, agenda_item_id, protocol_revision, subject, fragments)
			VALUES ($1, $2, $3, 1, 'Test subject', '[{"text":"Test"}]')`, id(), assoc, item)
		exec(`INSERT INTO decision_slots (id, association_id, agenda_item_id, kind, status) VALUES ($1, $2, $3, 'amount', 'unconfirmed')`,
			slot, assoc, item)
		exec(`INSERT INTO slot_values (id, association_id, slot_id, origin, amount_kopiyky, currency, author_member_id)
			VALUES ($1, $2, $3, 'human', 100, 'UAH', $4)`, id(), assoc, slot, member)
		return item
	}
	draft, signed := protocol("draft"), protocol("signed")

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}

	linked := func(item uuid.UUID) []uuid.UUID {
		t.Helper()
		var out []uuid.UUID
		if err := owner.QueryRow(ctx, `SELECT coalesce(array_agg(document_id ORDER BY created_at, id), '{}')
			FROM agenda_item_documents WHERE agenda_item_id = $1`, item).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	check := func() {
		t.Helper()
		if got := linked(draft); !slices.Equal(got, []uuid.UUID{latest, second}) {
			t.Errorf("draft item linked to %v, want the newest versions %s and %s", got, latest, second)
		}
		if got := linked(signed); len(got) != 0 {
			t.Errorf("signed item linked to %v, want nothing", got)
		}
		var kept int
		if err := owner.QueryRow(ctx, `SELECT count(*) FROM decision_slots s
			JOIN slot_values v ON v.slot_id = s.id AND v.amount_kopiyky = 100
			JOIN agenda_item_versions w ON w.agenda_item_id = s.agenda_item_id AND w.subject = 'Test subject' AND w.description IS NULL
			WHERE s.agenda_item_id = $1`, draft).Scan(&kept); err != nil || kept != 1 {
			t.Errorf("slot with its value and wording: %d rows, %v; want 1", kept, err)
		}
	}
	check()

	raw, err := os.ReadFile("../../migrations/00057_backfill_agenda_item_documents.sql")
	if err != nil {
		t.Fatal(err)
	}
	backfill, _, _ := strings.Cut(string(raw), "-- +goose Down")
	exec(backfill)
	check()

	if _, err := provider.DownTo(ctx, 55); err != nil {
		t.Fatalf("down again: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	check()
}

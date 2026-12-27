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

// TestProposalMigrationsKeepTexts seeds a card, a reading and a draft with a text at the last schema without
// proposals (version 63) and migrates (AC-95, AC-96).
func TestProposalMigrationsKeepTexts(t *testing.T) {
	ctx := context.Background()
	_, owner, a, _ := testdb.NewTwoAssociationsWithOwner(t)
	sqlDB := stdlib.OpenDBFromPool(owner)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 63); err != nil {
		t.Fatalf("down to 63: %v", err)
	}

	assoc := uuid.MustParse(a)
	id := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(ctx, query, args...); err != nil {
			t.Fatalf("seed %q: %v", query, err)
		}
	}
	member, file, doc, reading := id(), id(), id(), id()
	meeting, protocol, item := id(), id(), id()
	exec(`INSERT INTO board_members (id, association_id) VALUES ($1, $2)`, member, assoc)
	exec(`INSERT INTO files (id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
		VALUES ($1, $2, 'd1', 'r1', sha256('x'), 1, 'application/pdf', 'test.pdf', $3)`, file, assoc, member)
	exec(`INSERT INTO case_documents (id, association_id, file_id, created_by_member_id) VALUES ($1, $2, $3, $4)`, doc, assoc, file, member)
	exec(`INSERT INTO document_readings (id, association_id, document_id, state, model, number, created_by_member_id)
		VALUES ($1, $2, $3, 'succeeded', 'test-model', '14', $4)`, reading, assoc, doc, member)
	exec(`INSERT INTO document_reading_parts (id, association_id, reading_id, position, first_page, last_page)
		VALUES ($1, $2, $3, 1, 1, 1)`, id(), assoc, reading)
	exec(`INSERT INTO document_card_revisions (id, association_id, document_id, revision, number, total_kopiyky, currency,
		amounts_state, reading_id, created_by_member_id) VALUES ($1, $2, $3, 1, '14', 5130000, 'UAH', 'needs_review', $4, $5)`,
		id(), assoc, doc, reading, member)
	exec(`INSERT INTO meetings (id, association_id, title, kind, held_at, ends_at, location, quorum_required)
		VALUES ($1, $2, 'Test meeting', 'REGULAR', now(), now() + interval '1 hour', 'Test hall', true)`, meeting, assoc)
	exec(`INSERT INTO protocols (id, association_id, meeting_id, state, revision, created_by_member_id)
		VALUES ($1, $2, $3, 'draft', 1, $4)`, protocol, assoc, meeting, member)
	exec(`INSERT INTO agenda_items (id, association_id, protocol_id, position) VALUES ($1, $2, $3, 1)`, item, assoc, protocol)
	exec(`INSERT INTO agenda_item_versions (id, association_id, agenda_item_id, protocol_revision, subject, fragments)
		VALUES ($1, $2, $3, 1, 'Test subject', '[{"text":"Test"}]')`, id(), assoc, item)

	rows := func() (out string) {
		t.Helper()
		if err := owner.QueryRow(ctx, `SELECT jsonb_build_array(
			(SELECT jsonb_agg(to_jsonb(c) - 'counterparty_code') FROM document_card_revisions c),
			(SELECT jsonb_agg(to_jsonb(r) - 'counterparty_code') FROM document_readings r),
			(SELECT jsonb_agg(to_jsonb(p) - 'counterparty_code') FROM document_reading_parts p),
			(SELECT jsonb_agg(to_jsonb(v) - '{report_fragments,motion_fragments,proposal_id}'::text[]) FROM agenda_item_versions v))::text`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := rows()
	up := func() {
		t.Helper()
		if _, err := provider.Up(ctx); err != nil {
			t.Fatalf("up: %v", err)
		}
		if after := rows(); after != before {
			t.Errorf("rows = %s, want unchanged %s", after, before)
		}
		var filled int
		if err := owner.QueryRow(ctx, `SELECT
			(SELECT count(counterparty_code) FROM document_card_revisions) +
			(SELECT count(counterparty_code) FROM document_readings) +
			(SELECT count(counterparty_code) FROM document_reading_parts) +
			(SELECT count(report_fragments) + count(motion_fragments) + count(proposal_id) FROM agenda_item_versions)`).Scan(&filled); err != nil || filled != 0 {
			t.Errorf("new columns filled = %d (%v), want all NULL", filled, err)
		}
	}
	up()
	if _, err := provider.DownTo(ctx, 63); err != nil {
		t.Fatalf("down again: %v", err)
	}
	up()

	// The wording of another item may still point at a proposal that goes with its own item.
	proposal := id()
	exec(`INSERT INTO decision_proposals (id, association_id, agenda_item_id, state, model, created_by_member_id)
		VALUES ($1, $2, $3, 'succeeded', 'test-model', $4)`, proposal, assoc, item, member)
	exec(`UPDATE agenda_item_versions SET proposal_id = $1`, proposal)
	exec(`DELETE FROM decision_proposals WHERE id = $1`, proposal)
	up()
}

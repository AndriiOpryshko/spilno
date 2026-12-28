package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// liveRelations are the tables and indexes the migrations must create; every Down must drop
// them again.
var liveRelations = []string{
	"contracts", "meetings", "associations",
	"accounts", "sessions", "google_connections",
	"board_members", "board_member_revisions", "association_settings", "protocol_registers",
	"idx_meetings_chair_board_member_id",
	"files", "cases", "case_documents", "protocols", "protocol_transitions",
	"agenda_items", "agenda_item_versions", "assistant_turns", "assistant_turn_documents",
	"decision_slots", "slot_values", "slot_confirmations",
	"poll_rounds", "poll_votes",
	"print_copies", "meeting_facts", "meeting_attendees", "meeting_item_votes",
	"protocol_snapshots", "registry_entries", "integrity_runs", "integrity_findings",
	"application_extracts", "applications", "application_filings", "application_checks",
	"application_decisions", "association_state_changes",
	"uq_applications_account_edrpou_pending", "idx_association_state_changes_association_created",
	"uq_associations_edrpou", "idx_associations_confirmed_by_decision",
	"idx_board_member_revisions_sign_in_email",
	"document_card_revisions", "idx_case_documents_association_created",
	"agenda_item_documents", "idx_agenda_item_documents_document_id", "idx_agenda_item_documents_created_by",
	"document_readings", "idx_document_readings_document_created", "idx_document_readings_association_created",
	"idx_document_readings_created_by", "idx_document_card_revisions_reading",
	"document_reading_parts",
	"decision_templates", "idx_decision_templates_association", "idx_decision_templates_basis_document",
	"idx_decision_templates_changed_by", "decision_proposals", "idx_decision_proposals_item_created",
	"idx_decision_proposals_association_created", "idx_decision_proposals_template",
	"idx_decision_proposals_created_by", "idx_agenda_item_versions_proposal",
	"association_requisites", "association_funds", "idx_association_funds_contract_id",
	"change_records", "idx_change_records_association_created",
	"protocol_layouts", "idx_protocol_layouts_association", "uq_protocol_layouts_default",
	"idx_protocol_layouts_changed_by", "idx_protocol_layouts_example_file", "idx_protocols_layout",
	"sample_compositions", "idx_sample_compositions_association_created", "idx_sample_compositions_created_by",
	"idx_decision_templates_example_file", "idx_agenda_items_template",
	"storage_moves", "idx_storage_moves_authorized_by", "idx_storage_moves_started_by",
	"file_moves", "idx_file_moves_association_id",
}

// liveColumns are columns the migrations add to tables that existed before them.
var liveColumns = [][2]string{
	{"meetings", "chair_board_member_id"},
	{"associations", "edrpou"}, {"associations", "address"}, {"associations", "state"},
	{"associations", "confirmed_by_decision_id"},
	{"board_member_revisions", "position"}, {"board_member_revisions", "decision_id"},
	{"contracts", "association_id"}, {"agenda_item_versions", "description"},
	{"document_card_revisions", "reading_id"}, {"document_readings", "page_count"},
	{"agenda_item_versions", "report_fragments"}, {"agenda_item_versions", "motion_fragments"},
	{"agenda_item_versions", "proposal_id"}, {"document_card_revisions", "counterparty_code"},
	{"document_readings", "counterparty_code"}, {"document_reading_parts", "counterparty_code"},
	{"contracts", "amount_period"}, {"protocols", "layout_id"},
	{"decision_templates", "report"}, {"decision_templates", "motion"}, {"decision_templates", "decision"},
	{"decision_templates", "example_file_id"}, {"agenda_items", "template_id"},
	{"google_connections", "moved_from_account_email"},
}

// goneColumns are columns a later migration drops; they must be absent after Up (AC-04d, AC-05).
var goneColumns = [][2]string{{"accounts", "association_id"}}

func TestMigrationsRoundtrip(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}

	assertSchema(t, pool)

	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	var left []string
	rows, err := pool.Query(ctx, `SELECT table_name FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name <> 'goose_db_version' ORDER BY 1`)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		left = append(left, name)
	}
	if len(left) > 0 {
		t.Errorf("tables left after down to 0: %v", left)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-apply: %v", err)
	}
	assertSchema(t, pool)
}

func assertSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		t.Fatalf("river migrator: %v", err)
	}
	res, err := migrator.Validate(context.Background(), nil)
	if err != nil {
		t.Fatalf("river validate: %v", err)
	}
	if !res.OK {
		t.Errorf("river schema is not current: %v", res.Messages)
	}
	for _, name := range liveRelations {
		var found *string
		if err := pool.QueryRow(context.Background(), `SELECT to_regclass($1)::text`, "public."+name).Scan(&found); err != nil {
			t.Fatalf("to_regclass %s: %v", name, err)
		}
		if found == nil {
			t.Errorf("relation %s does not exist", name)
		}
	}
	assertAppRole(t, pool)
	for _, c := range goneColumns {
		var n int
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2`, c[0], c[1]).Scan(&n); err != nil {
			t.Fatalf("column %s.%s: %v", c[0], c[1], err)
		}
		if n != 0 {
			t.Errorf("column %s.%s must be dropped", c[0], c[1])
		}
	}
	var idx *string
	if err := pool.QueryRow(context.Background(), `SELECT to_regclass('public.idx_accounts_association_id')::text`).Scan(&idx); err != nil {
		t.Fatalf("to_regclass idx_accounts_association_id: %v", err)
	}
	if idx != nil {
		t.Errorf("index idx_accounts_association_id must be dropped")
	}
	for _, c := range liveColumns {
		var n int
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2`, c[0], c[1]).Scan(&n); err != nil {
			t.Fatalf("column %s.%s: %v", c[0], c[1], err)
		}
		if n != 1 {
			t.Errorf("column %s.%s does not exist", c[0], c[1])
		}
	}
}

// assertAppRole checks the spilno_app role exists without BYPASSRLS and that the audit tables are
// insert-only for it.
func assertAppRole(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	var bypass bool
	if err := pool.QueryRow(ctx, `SELECT rolbypassrls FROM pg_roles WHERE rolname = 'spilno_app'`).Scan(&bypass); err != nil {
		t.Errorf("role spilno_app: %v", err)
		return
	}
	if bypass {
		t.Errorf("role spilno_app must not bypass row-level security")
	}
	for _, table := range []string{"application_extracts", "application_filings", "application_checks",
		"application_decisions", "association_state_changes"} {
		var ins, upd, del bool
		if err := pool.QueryRow(ctx, `SELECT has_table_privilege('spilno_app', $1, 'INSERT'),
			has_table_privilege('spilno_app', $1, 'UPDATE'), has_table_privilege('spilno_app', $1, 'DELETE')`,
			"public."+table).Scan(&ins, &upd, &del); err != nil {
			t.Errorf("privileges on %s: %v", table, err)
			continue
		}
		if !ins || upd || del {
			t.Errorf("spilno_app on %s: insert=%v update=%v delete=%v, want insert only", table, ins, upd, del)
		}
	}
	// Card revisions are append-only, but go with a deleted справа (AC-43, ADR-0019); change records are
	// append-only, but go after 3 years.
	for _, table := range []string{"document_card_revisions", "change_records"} {
		var ins, upd, del bool
		if err := pool.QueryRow(ctx, `SELECT has_table_privilege('spilno_app', $1, 'INSERT'),
			has_table_privilege('spilno_app', $1, 'UPDATE'), has_table_privilege('spilno_app', $1, 'DELETE')`,
			"public."+table).Scan(&ins, &upd, &del); err != nil {
			t.Errorf("privileges on %s: %v", table, err)
		} else if !ins || upd || !del {
			t.Errorf("spilno_app on %s: insert=%v update=%v delete=%v, want insert and delete", table, ins, upd, del)
		}
	}
}

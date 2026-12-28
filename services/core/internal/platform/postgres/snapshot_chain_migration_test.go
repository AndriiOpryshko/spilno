package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/testdb"
	"github.com/AndriiOpryshko/spilno/services/core/migrations"
)

// AC-136, AC-137 (ADR-0026): 00075-00080 go onto a signed snapshot and back while there is no correction; then one
// protocol has one first snapshot and each version one replacement, and a correction keeps the old key from returning.
func TestSnapshotChainMigrations(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 74); err != nil {
		t.Fatalf("down to 74: %v", err)
	}
	for _, q := range []string{
		`INSERT INTO board_members (id, association_id) VALUES ('` + member + `', '` + assoc + `')`,
		`INSERT INTO meetings (id, title, held_at, association_id) VALUES ('` + meeting + `', 'Test meeting', now(), '` + assoc + `')`,
		`INSERT INTO protocols (id, association_id, meeting_id, state, revision, created_by_member_id)
			VALUES ('` + protocol + `', '` + assoc + `', '` + meeting + `', 'signed', 1, '` + member + `')`,
		`INSERT INTO protocol_snapshots (id, association_id, protocol_id, kind, number, meeting_date,
			schema_version, snapshot, fingerprint, created_by_member_id)
			VALUES ('` + snapshot + `', '` + assoc + `', '` + protocol + `', 'signed', 1, current_date, 1, '{}', '\x00', '` + member + `')`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatalf("seed: %v\n%s", err, q)
		}
	}
	for _, step := range []func() error{
		func() error { _, err := provider.Up(ctx); return err },
		func() error { _, err := provider.DownTo(ctx, 74); return err },
		func() error { _, err := provider.Up(ctx); return err },
	} {
		if err := step(); err != nil {
			t.Fatalf("up, down and up without a correction: %v", err)
		}
	}

	add := func(replaces any) error {
		_, err := pool.Exec(ctx, `INSERT INTO protocol_snapshots (id, association_id, protocol_id, replaces_snapshot_id, kind,
			number, meeting_date, schema_version, snapshot, fingerprint, created_by_member_id)
			VALUES (uuidv7(), $1, $2, $3, 'signed', 1, current_date, 1, '{}', '\x00', $4)`, assoc, protocol, replaces, member)
		return err
	}
	refused := func(what, constraint string, err error) {
		t.Helper()
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != constraint {
			t.Errorf("%s: %v, want refused by %s", what, err, constraint)
		}
	}
	refused("a second first snapshot", "uq_protocol_snapshots_first", add(nil))
	if err := add(snapshot); err != nil {
		t.Fatalf("a correction: %v", err)
	}
	refused("a second replacement of one version", "uq_protocol_snapshots_replaces", add(snapshot))
	if _, err := provider.DownTo(ctx, 74); err == nil {
		t.Error("down with a correction succeeded, want the old unique key to refuse")
	}
}

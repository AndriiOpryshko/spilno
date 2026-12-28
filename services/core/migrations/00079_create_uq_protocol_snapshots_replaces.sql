-- Staged as docs/features/board-protocol/migrations/20261230100002_create_uq_protocol_snapshots_replaces.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_uq_protocol_snapshots_replaces`; never hand-type the number.
-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- One statement: goose needs NO TRANSACTION for CONCURRENTLY.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_protocol_snapshots_replaces
    ON protocol_snapshots (replaces_snapshot_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS uq_protocol_snapshots_replaces;

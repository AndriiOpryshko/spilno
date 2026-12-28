-- Staged as docs/features/board-protocol/migrations/20261230100001_create_uq_protocol_snapshots_first.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_uq_protocol_snapshots_first`; never hand-type the number.
-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- One statement: goose needs NO TRANSACTION for CONCURRENTLY.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_protocol_snapshots_first
    ON protocol_snapshots (protocol_id) WHERE replaces_snapshot_id IS NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS uq_protocol_snapshots_first;

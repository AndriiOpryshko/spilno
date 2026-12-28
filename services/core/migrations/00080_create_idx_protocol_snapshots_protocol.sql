-- Staged as docs/features/board-protocol/migrations/20261230100003_create_idx_protocol_snapshots_protocol.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_idx_protocol_snapshots_protocol`; never hand-type the number.
-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- One statement: goose needs NO TRANSACTION for CONCURRENTLY.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_protocol_snapshots_protocol ON protocol_snapshots (protocol_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_protocol_snapshots_protocol;

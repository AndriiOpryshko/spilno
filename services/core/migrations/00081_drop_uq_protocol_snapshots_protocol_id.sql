-- Staged as docs/features/board-protocol/migrations/20261230100004_drop_uq_protocol_snapshots_protocol_id.up.sql / .down.sql.
-- Promoted with `mise run migrate:new drop_uq_protocol_snapshots_protocol_id`; never hand-type the number.
-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.

-- +goose Up
ALTER TABLE protocol_snapshots DROP CONSTRAINT IF EXISTS uq_protocol_snapshots_protocol_id;

-- +goose Down
-- Fails once a correction exists: the rows are append-only, so there is nothing to undo them with.
ALTER TABLE protocol_snapshots ADD CONSTRAINT uq_protocol_snapshots_protocol_id UNIQUE (protocol_id);

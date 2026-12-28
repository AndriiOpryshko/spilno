-- Staged as docs/features/board-protocol/migrations/20261230100000_add_protocol_snapshots_replaces.up.sql / .down.sql.
-- Promoted with `mise run migrate:new add_protocol_snapshots_replaces`; never hand-type the number.
-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- A correction of the signed copy names the snapshot it replaces; every existing row is a first one.

-- +goose Up
ALTER TABLE protocol_snapshots ADD COLUMN IF NOT EXISTS replaces_snapshot_id UUID REFERENCES protocol_snapshots (id);

-- +goose Down
ALTER TABLE protocol_snapshots DROP COLUMN IF EXISTS replaces_snapshot_id;

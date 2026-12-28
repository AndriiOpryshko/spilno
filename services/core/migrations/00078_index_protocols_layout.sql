-- Staged as docs/features/board-protocol/migrations/20261228120001_create_idx_protocols_layout.up.sql / .down.sql.
-- Promoted with `mise run migrate:new index_protocols_layout`; never hand-type the number.
-- Owner: governance. FK index of protocols.layout_id on an existing table: CONCURRENTLY, own file, NO TRANSACTION.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_protocols_layout ON protocols (layout_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_protocols_layout;

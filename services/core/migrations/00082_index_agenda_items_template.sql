-- Staged as docs/features/board-protocol/migrations/20261228120005_create_idx_agenda_items_template.up.sql / .down.sql.
-- Promoted with `mise run migrate:new index_agenda_items_template`; never hand-type the number.

-- Existing table: CONCURRENTLY, own file, NO TRANSACTION.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_agenda_items_template ON agenda_items (template_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_agenda_items_template;

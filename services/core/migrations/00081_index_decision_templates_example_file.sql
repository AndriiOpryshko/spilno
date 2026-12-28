-- Staged as docs/features/board-protocol/migrations/20261228120004_create_idx_decision_templates_example_file.up.sql / .down.sql.
-- Promoted with `mise run migrate:new index_decision_templates_example_file`; never hand-type the number.

-- Existing table: CONCURRENTLY, own file, NO TRANSACTION.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_decision_templates_example_file ON decision_templates (example_file_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_decision_templates_example_file;

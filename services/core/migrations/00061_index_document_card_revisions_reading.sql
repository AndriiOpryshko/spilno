-- Staged as docs/features/board-protocol/migrations/20261227140002_create_idx_document_card_revisions_reading.up.sql / .down.sql.
-- Promoted with `mise run migrate:new index_document_card_revisions_reading`; never hand-type the number.
-- Owner: governance. FK index on an existing table: CONCURRENTLY, own file, NO TRANSACTION.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_document_card_revisions_reading ON document_card_revisions (reading_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_document_card_revisions_reading;

-- Staged as docs/features/board-protocol/migrations/20261227120002_create_idx_case_documents_association_created.up.sql / .down.sql.
-- Promoted with `mise run migrate:new index_case_documents_association_created`; never hand-type the number.
-- Owner: governance. Origin: AC-45, AC-53. Existing table: CONCURRENTLY, one statement, NO TRANSACTION.
-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_case_documents_association_created
    ON case_documents (association_id, created_at DESC, id DESC);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_case_documents_association_created;

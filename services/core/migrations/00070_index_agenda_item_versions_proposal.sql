-- Staged as docs/features/board-protocol/migrations/20261228100003_create_idx_agenda_item_versions_proposal.up.sql / .down.sql.
-- Promoted with `mise run migrate:new index_agenda_item_versions_proposal`; never hand-type the number.
-- Owner: governance. FK index of agenda_item_versions.proposal_id on an existing table: CONCURRENTLY, own file, NO TRANSACTION.

-- A failed build leaves an INVALID index; Down removes it, then re-run Up.

-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_agenda_item_versions_proposal ON agenda_item_versions (proposal_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_agenda_item_versions_proposal;

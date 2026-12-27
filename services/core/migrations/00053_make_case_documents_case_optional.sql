-- Staged as docs/features/board-protocol/migrations/20261227120000_make_case_documents_case_optional.up.sql / .down.sql.
-- Promoted with `mise run migrate:new make_case_documents_case_optional`; never hand-type the number.
-- Owner: governance. Origin: AC-45, AC-46; board-protocol ADR-0019.
-- A document uploaded to the library belongs to no справа. Existing rows keep theirs.

-- +goose Up
ALTER TABLE case_documents ALTER COLUMN case_id DROP NOT NULL;

-- +goose Down
-- Fails while a library document exists (case_id IS NULL): going back must not lose documents silently.
ALTER TABLE case_documents ALTER COLUMN case_id SET NOT NULL;

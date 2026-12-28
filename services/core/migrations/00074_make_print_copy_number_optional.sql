-- Staged as docs/features/board-protocol/migrations/20261229100000_make_print_copy_number_optional.up.sql / .down.sql.
-- Promoted with `mise run migrate:new make_print_copy_number_optional`; never hand-type the number.
-- Owner: governance. Origin: AC-102, ADR-0024.
-- The PDF the board votes on has no number: NULL is what a preview is.

-- +goose Up
ALTER TABLE print_copies ALTER COLUMN number DROP NOT NULL;

-- +goose Down
-- A preview is kept, so its file stays referenced: it becomes void (it was never signable) with number 0, which no
-- protocol can have. FORCE is lifted so that an owner that does not bypass RLS sees the rows; same transaction.
ALTER TABLE print_copies NO FORCE ROW LEVEL SECURITY;
UPDATE print_copies SET number = 0, voided_at = COALESCE(voided_at, now()) WHERE number IS NULL;
ALTER TABLE print_copies FORCE ROW LEVEL SECURITY;
ALTER TABLE print_copies ALTER COLUMN number SET NOT NULL;

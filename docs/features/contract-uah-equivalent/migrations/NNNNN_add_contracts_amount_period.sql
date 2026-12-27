-- Staged as docs/features/contract-uah-equivalent/migrations/NNNNN_add_contracts_amount_period.sql.
-- Owner: finance. Origin: T137; docs/adr/0009.
-- +goose Up
-- NULL means one_off: every contract before this column was.
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS amount_period VARCHAR(8);

-- +goose Down
ALTER TABLE contracts DROP COLUMN IF EXISTS amount_period;

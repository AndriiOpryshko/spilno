-- Staged as docs/features/board-protocol/migrations/20261228100004_add_counterparty_code.up.sql / .down.sql.
-- Promoted with `mise run migrate:new add_counterparty_code`; never hand-type the number.
-- Owner: governance. Origin: AC-96; board-protocol ADR-0023.
-- ЄДРПОУ of the counterparty, eight digits (checked in app, a person's ten-digit number is refused). No backfill.

-- +goose Up
ALTER TABLE document_card_revisions ADD COLUMN IF NOT EXISTS counterparty_code VARCHAR(8);
ALTER TABLE document_readings ADD COLUMN IF NOT EXISTS counterparty_code VARCHAR(8);
ALTER TABLE document_reading_parts ADD COLUMN IF NOT EXISTS counterparty_code VARCHAR(8);

-- +goose Down
ALTER TABLE document_reading_parts DROP COLUMN IF EXISTS counterparty_code;
ALTER TABLE document_readings DROP COLUMN IF EXISTS counterparty_code;
ALTER TABLE document_card_revisions DROP COLUMN IF EXISTS counterparty_code;

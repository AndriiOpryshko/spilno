-- Owner: governance. Origin: AC-96; board-protocol ADR-0023.
-- ЄДРПОУ of the counterparty, eight digits (checked in app, a person's ten-digit number is refused). No backfill.
ALTER TABLE document_card_revisions ADD COLUMN IF NOT EXISTS counterparty_code VARCHAR(8);
ALTER TABLE document_readings ADD COLUMN IF NOT EXISTS counterparty_code VARCHAR(8);
ALTER TABLE document_reading_parts ADD COLUMN IF NOT EXISTS counterparty_code VARCHAR(8);

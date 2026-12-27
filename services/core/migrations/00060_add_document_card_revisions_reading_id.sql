-- Staged as docs/features/board-protocol/migrations/20261227140001_add_document_card_revisions_reading_id.up.sql / .down.sql.
-- Promoted with `mise run migrate:new add_document_card_revisions_reading_id`; never hand-type the number.
-- Owner: governance. Origin: AC-72; board-protocol ADR-0021.
-- The reading a person started from when they saved the card; NULL for a card typed by hand. No backfill.

-- +goose Up
ALTER TABLE document_card_revisions ADD COLUMN IF NOT EXISTS reading_id UUID REFERENCES document_readings (id);

-- +goose Down
ALTER TABLE document_card_revisions DROP COLUMN IF EXISTS reading_id;

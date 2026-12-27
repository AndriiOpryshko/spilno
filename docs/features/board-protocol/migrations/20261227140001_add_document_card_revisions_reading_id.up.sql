-- Owner: governance. Origin: AC-72; board-protocol ADR-0021.
-- The reading a person started from when they saved the card; NULL for a card typed by hand. No backfill.
ALTER TABLE document_card_revisions ADD COLUMN IF NOT EXISTS reading_id UUID REFERENCES document_readings (id);

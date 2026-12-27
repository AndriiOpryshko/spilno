ALTER TABLE document_reading_parts DROP COLUMN IF EXISTS counterparty_code;
ALTER TABLE document_readings DROP COLUMN IF EXISTS counterparty_code;
ALTER TABLE document_card_revisions DROP COLUMN IF EXISTS counterparty_code;

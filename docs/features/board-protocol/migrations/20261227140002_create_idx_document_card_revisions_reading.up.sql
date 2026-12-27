-- Owner: governance. FK index on an existing table: CONCURRENTLY, own file, NO TRANSACTION.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_document_card_revisions_reading ON document_card_revisions (reading_id);

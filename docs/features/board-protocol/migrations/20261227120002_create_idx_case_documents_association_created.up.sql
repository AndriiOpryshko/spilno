-- Owner: governance. Origin: AC-45, AC-53. Existing table: CONCURRENTLY, one statement, NO TRANSACTION.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_case_documents_association_created
    ON case_documents (association_id, created_at DESC, id DESC);

-- Owner: governance. FK index of agenda_item_versions.proposal_id. One statement, promoted with NO TRANSACTION.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_agenda_item_versions_proposal ON agenda_item_versions (proposal_id);

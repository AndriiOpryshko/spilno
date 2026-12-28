-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- One statement: goose needs NO TRANSACTION for CONCURRENTLY.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_protocol_snapshots_protocol ON protocol_snapshots (protocol_id);

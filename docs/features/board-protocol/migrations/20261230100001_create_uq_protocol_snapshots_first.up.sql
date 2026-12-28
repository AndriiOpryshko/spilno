-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- One statement: goose needs NO TRANSACTION for CONCURRENTLY.
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_protocol_snapshots_first
    ON protocol_snapshots (protocol_id) WHERE replaces_snapshot_id IS NULL;

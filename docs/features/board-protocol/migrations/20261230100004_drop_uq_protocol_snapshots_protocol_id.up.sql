-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
ALTER TABLE protocol_snapshots DROP CONSTRAINT IF EXISTS uq_protocol_snapshots_protocol_id;

-- Owner: governance. Origin: AC-136, AC-137; board-protocol ADR-0026.
-- A correction of the signed copy names the snapshot it replaces; every existing row is a first one.
ALTER TABLE protocol_snapshots ADD COLUMN IF NOT EXISTS replaces_snapshot_id UUID REFERENCES protocol_snapshots (id);

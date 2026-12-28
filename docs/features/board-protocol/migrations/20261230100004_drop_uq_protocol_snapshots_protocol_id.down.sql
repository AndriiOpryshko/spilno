-- Fails once a correction exists: the rows are append-only, so there is nothing to undo them with.
ALTER TABLE protocol_snapshots ADD CONSTRAINT uq_protocol_snapshots_protocol_id UNIQUE (protocol_id);

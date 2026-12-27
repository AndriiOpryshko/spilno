-- Owner: governance. Origin: board-protocol AC-83; repo ADR 0008.
-- The admin who is not on the board saves the protocol settings and has no roster entry to sign them with.
ALTER TABLE association_settings ALTER COLUMN created_by_member_id DROP NOT NULL;

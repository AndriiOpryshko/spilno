-- Staged as docs/features/board-protocol/migrations/20261227160000_make_association_settings_author_optional.up.sql / .down.sql.
-- The number is 00063, not the next free one: 00059-00062 are taken by a branch that merges first.
-- Owner: governance. Origin: board-protocol AC-83; repo ADR 0008.
-- The admin who is not on the board saves the protocol settings and has no roster entry to sign them with.

-- +goose Up
ALTER TABLE association_settings ALTER COLUMN created_by_member_id DROP NOT NULL;

-- +goose Down
-- Fails while such a revision exists (created_by_member_id IS NULL): going back must not lose settings silently.
ALTER TABLE association_settings ALTER COLUMN created_by_member_id SET NOT NULL;

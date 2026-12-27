-- Staged as docs/features/board-protocol/migrations/20261227130002_add_agenda_item_versions_description.up.sql / .down.sql.
-- Promoted with `mise run migrate:new add_agenda_item_versions_description`; never hand-type the number.
-- Owner: governance. Origin: AC-59; board-protocol ADR-0020.
-- «Ваш опис» of an agenda item, versioned with its wording; never printed. Existing rows have none.

-- +goose Up
ALTER TABLE agenda_item_versions ADD COLUMN IF NOT EXISTS description VARCHAR(2000);

-- +goose Down
ALTER TABLE agenda_item_versions DROP COLUMN IF EXISTS description;

-- Owner: governance. Origin: AC-59; board-protocol ADR-0020.
-- «Ваш опис» of an agenda item, versioned with its wording; never printed. Existing rows have none.
ALTER TABLE agenda_item_versions ADD COLUMN IF NOT EXISTS description VARCHAR(2000);

-- Staged as docs/features/board-protocol/migrations/20261227130001_backfill_agenda_item_documents.up.sql / .down.sql.
-- Promoted with `mise run migrate:new backfill_agenda_item_documents`; never hand-type the number.
-- Owner: governance. Origin: AC-66; board-protocol ADR-0020.
-- An open protocol started from a справа keeps its documents: the newest version of each is linked to the item.
-- Signed and withdrawn protocols are records and stay as they are. The ids are made here because no application code
-- runs in a migration (uuidv7() is built into Postgres 18). Safe to run again.

-- +goose Up
INSERT INTO agenda_item_documents (id, association_id, agenda_item_id, document_id, created_by_member_id)
SELECT uuidv7(), i.association_id, i.id, d.id, COALESCE(i.created_by_member_id, p.created_by_member_id)
FROM agenda_items i
JOIN protocols p ON p.id = i.protocol_id AND p.association_id = i.association_id
JOIN case_documents d ON d.case_id = i.case_id AND d.association_id = i.association_id
WHERE p.state NOT IN ('signed', 'withdrawn')
  AND NOT EXISTS (SELECT 1 FROM case_documents n
                  WHERE n.previous_version_id = d.id AND n.association_id = d.association_id)
ORDER BY d.created_at, d.id
ON CONFLICT DO NOTHING;

-- +goose Down
-- Intentionally a no-op: the Down of the table drops the rows.
SELECT 1;

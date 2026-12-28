-- Agenda items of a protocol and their append-only wordings (AC-03, AC-29).

-- name: InsertAgendaItem :exec
INSERT INTO agenda_items (id, association_id, protocol_id, case_id, position, created_by_member_id, template_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), sqlc.narg(case_id), sqlc.arg(position),
        sqlc.narg(created_by_member_id), sqlc.narg(template_id))
ON CONFLICT (id) DO NOTHING;

-- name: ListAgendaItems :many
-- Served by uq_agenda_items_protocol_position.
SELECT id, case_id, position, created_by_member_id, template_id
FROM agenda_items
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id)
ORDER BY position;

-- name: InsertAgendaItemVersion :exec
INSERT INTO agenda_item_versions (id, association_id, agenda_item_id, protocol_revision, subject, fragments,
                                  author_member_id, created_at, description, report_fragments, motion_fragments,
                                  proposal_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(agenda_item_id), sqlc.arg(protocol_revision),
        sqlc.narg(subject), sqlc.arg(fragments), sqlc.narg(author_member_id),
        COALESCE(sqlc.narg(created_at)::timestamptz, now()), sqlc.narg(description),
        sqlc.narg(report_fragments), sqlc.narg(motion_fragments), sqlc.narg(proposal_id))
ON CONFLICT (id) DO NOTHING;

-- name: ListAgendaItemVersions :many
-- Every wording of the protocol's items, oldest first per item. Served by
-- uq_agenda_items_protocol_position and idx_agenda_item_versions_item_created.
SELECT v.id, v.agenda_item_id, v.protocol_revision, v.subject, v.fragments, v.author_member_id, v.created_at, v.description,
       v.report_fragments, v.motion_fragments, v.proposal_id
FROM agenda_item_versions v
JOIN agenda_items i ON i.id = v.agenda_item_id AND i.association_id = v.association_id
WHERE v.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
ORDER BY v.agenda_item_id, v.created_at, v.id;

-- name: ProposalOfItem :one
SELECT EXISTS (
    SELECT 1 FROM decision_proposals
    WHERE association_id = sqlc.arg(association_id) AND agenda_item_id = sqlc.arg(agenda_item_id) AND id = sqlc.arg(id)
      AND state = 'succeeded'
)::bool;

-- name: InsertAgendaItemDocument :exec
-- A document the item already has stays as it is (ADR-0020).
INSERT INTO agenda_item_documents (id, association_id, agenda_item_id, document_id, created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(agenda_item_id), sqlc.arg(document_id),
        sqlc.arg(created_by_member_id))
ON CONFLICT DO NOTHING;

-- name: ListAgendaItemDocuments :many
-- The links of every item of the protocol in the order they were made: rows of one transaction share
-- created_at, their uuid v7 ids keep the order.
SELECT l.id, l.agenda_item_id, l.document_id, l.created_by_member_id, l.created_at
FROM agenda_item_documents l
JOIN agenda_items i ON i.id = l.agenda_item_id AND i.association_id = l.association_id
WHERE l.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
ORDER BY l.created_at, l.id;

-- name: DeleteAgendaItemDocument :execrows
DELETE FROM agenda_item_documents
WHERE association_id = sqlc.arg(association_id) AND agenda_item_id = sqlc.arg(agenda_item_id) AND id = sqlc.arg(id);

-- name: DeleteAgendaItem :execrows
-- One statement, like DeleteProtocolDraft; the row count is that of the item. Poll votes are not deleted: their
-- foreign key refuses the statement.
WITH items AS (
    SELECT agenda_items.id FROM agenda_items WHERE agenda_items.association_id = sqlc.arg(association_id) AND agenda_items.protocol_id = sqlc.arg(protocol_id) AND agenda_items.id = sqlc.arg(id)
), slots AS (
    SELECT decision_slots.id FROM decision_slots WHERE decision_slots.association_id = sqlc.arg(association_id) AND decision_slots.agenda_item_id IN (SELECT items.id FROM items)
), d1 AS (
    DELETE FROM slot_confirmations WHERE slot_confirmations.association_id = sqlc.arg(association_id) AND slot_confirmations.slot_id IN (SELECT slots.id FROM slots)
), d2 AS (
    DELETE FROM slot_values WHERE slot_values.association_id = sqlc.arg(association_id) AND slot_values.slot_id IN (SELECT slots.id FROM slots)
), d3 AS (
    DELETE FROM decision_slots WHERE decision_slots.association_id = sqlc.arg(association_id) AND decision_slots.id IN (SELECT slots.id FROM slots)
), d4 AS (
    DELETE FROM agenda_item_versions WHERE agenda_item_versions.association_id = sqlc.arg(association_id) AND agenda_item_versions.agenda_item_id IN (SELECT items.id FROM items)
), d6 AS (
    DELETE FROM decision_proposals WHERE decision_proposals.association_id = sqlc.arg(association_id) AND decision_proposals.agenda_item_id IN (SELECT items.id FROM items)
), d5 AS (
    DELETE FROM agenda_item_documents WHERE agenda_item_documents.association_id = sqlc.arg(association_id) AND agenda_item_documents.agenda_item_id IN (SELECT items.id FROM items)
)
DELETE FROM agenda_items WHERE agenda_items.association_id = sqlc.arg(association_id) AND agenda_items.id IN (SELECT items.id FROM items);

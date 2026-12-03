-- Agenda items of a protocol and their append-only wordings (AC-03, AC-29).

-- name: InsertAgendaItem :exec
INSERT INTO agenda_items (id, association_id, protocol_id, case_id, position, created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), sqlc.narg(case_id), sqlc.arg(position),
        sqlc.narg(created_by_member_id))
ON CONFLICT (id) DO NOTHING;

-- name: ListAgendaItems :many
-- Served by uq_agenda_items_protocol_position.
SELECT id, case_id, position, created_by_member_id
FROM agenda_items
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id)
ORDER BY position;

-- name: InsertAgendaItemVersion :exec
INSERT INTO agenda_item_versions (id, association_id, agenda_item_id, protocol_revision, subject, fragments,
                                  author_member_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(agenda_item_id), sqlc.arg(protocol_revision),
        sqlc.narg(subject), sqlc.arg(fragments), sqlc.narg(author_member_id),
        COALESCE(sqlc.narg(created_at)::timestamptz, now()))
ON CONFLICT (id) DO NOTHING;

-- name: ListAgendaItemVersions :many
-- Every wording of the protocol's items, oldest first per item. Served by
-- uq_agenda_items_protocol_position and idx_agenda_item_versions_item_created.
SELECT v.id, v.agenda_item_id, v.protocol_revision, v.subject, v.fragments, v.author_member_id, v.created_at
FROM agenda_item_versions v
JOIN agenda_items i ON i.id = v.agenda_item_id AND i.association_id = v.association_id
WHERE v.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
ORDER BY v.agenda_item_id, v.created_at, v.id;

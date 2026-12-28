-- The layouts a protocol is printed by (AC-127, ADR-0025). Every query filters by association_id explicitly
-- (ADR-0015).

-- name: ListProtocolLayouts :many
-- Served by idx_protocol_layouts_association. At most 10, so the count of each one's drafts is cheap.
SELECT l.id, l.revision, l.name, l.body, l.is_default, l.changed_by_member_id,
       (SELECT count(*) FROM protocols p
        WHERE p.association_id = l.association_id AND p.layout_id = l.id AND p.state = 'draft')::integer AS used_by_drafts
FROM protocol_layouts l
WHERE l.association_id = sqlc.arg(association_id)
ORDER BY l.created_at, l.id;

-- name: GetProtocolLayout :one
SELECT id, revision, name, body, is_default, changed_by_member_id
FROM protocol_layouts
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

-- name: GetDefaultProtocolLayout :one
-- Served by uq_protocol_layouts_default.
SELECT id, revision, name, body, is_default, changed_by_member_id
FROM protocol_layouts
WHERE association_id = sqlc.arg(association_id) AND is_default;

-- name: HoldProtocolLayout :one
-- Keeps the layout from being deleted until the transaction ends.
SELECT id FROM protocol_layouts
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR KEY SHARE;

-- name: LockProtocolLayouts :exec
-- One writer of the association's layouts at a time: the limit and the one default hold.
SELECT pg_advisory_xact_lock(hashtextextended('protocol_layouts:' || sqlc.arg(association_id)::uuid::text, 0));

-- name: CountProtocolLayouts :one
SELECT count(*) FROM protocol_layouts WHERE association_id = sqlc.arg(association_id);

-- name: InsertProtocolLayout :exec
INSERT INTO protocol_layouts (id, association_id, revision, name, body, is_default, changed_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(revision), sqlc.arg(name), sqlc.arg(body),
        sqlc.arg(is_default), sqlc.arg(changed_by_member_id));

-- name: UpdateProtocolLayout :execrows
UPDATE protocol_layouts SET
    revision = revision + 1, name = sqlc.arg(name), body = sqlc.arg(body), is_default = sqlc.arg(is_default),
    changed_by_member_id = sqlc.arg(changed_by_member_id)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND revision = sqlc.arg(revision);

-- name: UnsetDefaultProtocolLayout :execrows
UPDATE protocol_layouts SET is_default = false, revision = revision + 1, changed_by_member_id = sqlc.arg(changed_by_member_id)
WHERE association_id = sqlc.arg(association_id) AND is_default;

-- name: DeleteProtocolLayout :execrows
DELETE FROM protocol_layouts
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND revision = sqlc.arg(revision);

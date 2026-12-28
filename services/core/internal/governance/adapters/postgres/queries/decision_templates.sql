-- Saved context for proposing the texts of an item (AC-90, ADR-0023). Every query filters by association_id
-- explicitly (ADR-0015).

-- name: ListDecisionTemplates :many
-- Served by idx_decision_templates_association.
SELECT id, revision, name, context, report, motion, decision, share_part, share_whole, basis_document_id, changed_by_member_id
FROM decision_templates
WHERE association_id = sqlc.arg(association_id)
ORDER BY created_at, id;

-- name: GetDecisionTemplate :one
SELECT id, revision, name, context, report, motion, decision, share_part, share_whole, basis_document_id, changed_by_member_id
FROM decision_templates
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

-- name: LockDecisionTemplateCount :exec
SELECT pg_advisory_xact_lock(hashtextextended('decision_templates:' || sqlc.arg(association_id)::uuid::text, 0));

-- name: CountDecisionTemplates :one
-- A statement of its own after the lock: its snapshot sees what the previous holder committed.
SELECT count(*) FROM decision_templates WHERE association_id = sqlc.arg(association_id);

-- name: InsertDecisionTemplate :exec
INSERT INTO decision_templates (id, association_id, revision, name, context, report, motion, decision, share_part,
                                share_whole, basis_document_id, changed_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(revision), sqlc.arg(name), sqlc.arg(context),
        sqlc.narg(report), sqlc.narg(motion), sqlc.narg(decision), sqlc.narg(share_part), sqlc.narg(share_whole),
        sqlc.narg(basis_document_id), sqlc.arg(changed_by_member_id));

-- name: UpdateDecisionTemplate :execrows
UPDATE decision_templates SET
    revision = revision + 1, name = sqlc.arg(name), context = sqlc.arg(context),
    report = sqlc.narg(report), motion = sqlc.narg(motion), decision = sqlc.narg(decision),
    share_part = sqlc.narg(share_part), share_whole = sqlc.narg(share_whole),
    basis_document_id = sqlc.narg(basis_document_id), changed_by_member_id = sqlc.arg(changed_by_member_id)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND revision = sqlc.arg(revision);

-- name: DeleteDecisionTemplate :execrows
DELETE FROM decision_templates
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND revision = sqlc.arg(revision);

-- name: HoldDecisionTemplate :one
-- The row cannot be deleted until the transaction ends, so an item can point at it.
SELECT name FROM decision_templates
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR KEY SHARE;

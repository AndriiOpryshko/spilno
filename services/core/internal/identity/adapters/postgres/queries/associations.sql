-- name: ListAssociations :many
SELECT id, name, edrpou, state, confirmed_by_decision_id, created_at
FROM associations
WHERE sqlc.narg(cursor_created_at)::timestamptz IS NULL
   OR (created_at, id) < (sqlc.narg(cursor_created_at)::timestamptz, sqlc.narg(cursor_id)::uuid)
ORDER BY created_at DESC, id DESC
LIMIT @page_size;

-- name: GetAssociationStateForUpdate :one
SELECT state FROM associations WHERE id = @id FOR UPDATE;

-- name: UpdateAssociationState :exec
UPDATE associations SET state = @state WHERE id = @id;

-- name: CreateStateChange :one
INSERT INTO association_state_changes (id, association_id, to_state, reason, changed_by_email)
VALUES (@id, @association_id, @to_state, @reason, @changed_by_email)
RETURNING created_at;

-- name: SoleAssociationCandidates :many
-- Up to two associations of an installation that serves one. The seeded row counts only once it has a code or
-- board members; the caller's transaction is scoped to it.
SELECT a.id
FROM associations a
WHERE a.id <> @seeded_id
   OR a.edrpou IS NOT NULL
   OR EXISTS (SELECT 1 FROM board_members m WHERE m.association_id = a.id)
LIMIT 2;

-- name: LockOpening :exec
-- Held to the end of the transaction.
SELECT pg_advisory_xact_lock(@key);

-- name: AssociationExists :one
-- The re-check of an opening under LockOpening. The seeded row counts only once it has a code; its board members
-- are behind RLS here and SoleAssociationCandidates, asked before, covers them.
SELECT EXISTS (SELECT 1 FROM associations WHERE id <> @seeded_id OR edrpou IS NOT NULL);

-- name: UpdateAssociation :exec
UPDATE associations SET name = @name, edrpou = @edrpou, address = @address WHERE id = @id;

-- name: LockAssociation :one
-- Held to the end of the transaction: saves that record old and new values queue on it.
SELECT name, edrpou, address FROM associations WHERE id = @id FOR NO KEY UPDATE;

-- name: ListAssociationIDs :many
SELECT id FROM associations ORDER BY id;

-- name: ShareLockAssociation :one
-- Held to the end of the transaction by whoever uses the storage: a change of the connection or of a move takes
-- LockAssociation and so waits for them, and they for it.
SELECT id FROM associations WHERE id = @id FOR SHARE;

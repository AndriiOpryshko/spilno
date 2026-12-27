-- name: CreateMeeting :one
INSERT INTO meetings (title, kind, held_at, ends_at, location, quorum_required, association_id, chair_board_member_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, sqlc.narg(chair_board_member_id))
RETURNING *;

-- name: GetMeeting :one
SELECT * FROM meetings WHERE id = sqlc.arg(id) AND association_id = sqlc.arg(association_id);

-- name: ListMeetings :many
-- Pages newest first by the (created_at, id) keyset; a NULL after_created_at
-- starts from the top.
SELECT * FROM meetings
WHERE association_id = sqlc.arg(association_id)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
   OR (created_at, id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit);

-- name: UpdateMeeting :execrows
-- updated_at is set by the table's trigger.
UPDATE meetings
SET held_at = sqlc.arg(held_at), ends_at = sqlc.arg(ends_at), chair_board_member_id = sqlc.narg(chair_board_member_id)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

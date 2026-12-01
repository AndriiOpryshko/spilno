-- The protocol aggregate (ADR-0009). Every query filters by association_id explicitly (ADR-0015).

-- name: InsertProtocol :exec
INSERT INTO protocols (id, association_id, meeting_id, state, revision, number, copied_from_protocol_id,
                       created_by_member_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(meeting_id), sqlc.arg(state), sqlc.arg(revision),
        sqlc.narg(number), sqlc.narg(copied_from_protocol_id), sqlc.arg(created_by_member_id),
        COALESCE(sqlc.narg(created_at)::timestamptz, now()));

-- name: UpdateProtocolAtRevision :execrows
-- The revision guard: no row changes when the stored revision is not the one the writer read.
UPDATE protocols
SET state = sqlc.arg(state), revision = sqlc.arg(revision), number = sqlc.narg(number)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
  AND revision = sqlc.arg(expected_revision);

-- name: GetProtocol :one
SELECT id, meeting_id, state, revision, number, copied_from_protocol_id, created_by_member_id, created_at
FROM protocols
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

-- name: GetOpenProtocolForMeeting :one
-- Served by uq_protocols_meeting_not_withdrawn (AC-03c).
SELECT id, meeting_id, state, revision, number, copied_from_protocol_id, created_by_member_id, created_at
FROM protocols
WHERE association_id = sqlc.arg(association_id) AND meeting_id = sqlc.arg(meeting_id) AND state <> 'withdrawn';

-- name: InsertProtocolTransition :exec
INSERT INTO protocol_transitions (id, association_id, protocol_id, from_state, to_state, revision,
                                  actor_member_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), sqlc.narg(from_state), sqlc.arg(to_state),
        sqlc.arg(revision), sqlc.narg(actor_member_id), COALESCE(sqlc.narg(created_at)::timestamptz, now()))
ON CONFLICT (id) DO NOTHING;

-- name: ListProtocolTransitions :many
-- Served by idx_protocol_transitions_protocol_created.
SELECT id, from_state, to_state, revision, actor_member_id, created_at
FROM protocol_transitions
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id)
ORDER BY created_at, id;

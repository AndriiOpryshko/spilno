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

-- name: LockMeetingForDraft :exec
-- Serialises the requests that open or extend one meeting's draft (AC-03c) until the transaction ends.
SELECT id FROM meetings WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) FOR UPDATE;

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

-- name: ListProtocols :many
-- Pages newest first by the (created_at, id) keyset, optionally one state; a NULL after_created_at starts
-- from the top. Served by idx_protocols_association_state_created (skip scan over state when unfiltered).
SELECT p.id, p.meeting_id, m.held_at AS meeting_held_at, p.state, p.revision, p.number, p.created_at,
       ARRAY(SELECT c.title FROM agenda_items a
             JOIN cases c ON c.id = a.case_id AND c.association_id = a.association_id
             WHERE a.protocol_id = p.id AND a.association_id = p.association_id
             ORDER BY a.position)::text[] AS case_titles
FROM protocols p
JOIN meetings m ON m.id = p.meeting_id AND m.association_id = p.association_id
WHERE p.association_id = sqlc.arg(association_id)
  AND (sqlc.narg(state)::varchar IS NULL OR p.state = sqlc.narg(state)::varchar)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
   OR (p.created_at, p.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg(row_limit);

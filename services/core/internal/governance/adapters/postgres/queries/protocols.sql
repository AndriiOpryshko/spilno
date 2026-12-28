-- The protocol aggregate (ADR-0009). Every query filters by association_id explicitly (ADR-0015).

-- name: InsertProtocol :exec
INSERT INTO protocols (id, association_id, meeting_id, state, revision, number, copied_from_protocol_id,
                       created_by_member_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(meeting_id), sqlc.arg(state), sqlc.arg(revision),
        sqlc.narg(number), sqlc.narg(copied_from_protocol_id), sqlc.arg(created_by_member_id),
        COALESCE(sqlc.narg(created_at)::timestamptz, now()));

-- name: UpdateProtocolAtRevision :execrows
-- The guard: no row changes when the stored revision or state is not the one the writer read. The state is asked
-- too because opening the vote leaves the revision (ADR-0024).
UPDATE protocols
SET state = sqlc.arg(state), revision = sqlc.arg(revision), number = sqlc.narg(number)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
  AND revision = sqlc.arg(expected_revision) AND state = sqlc.arg(expected_state);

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
             ORDER BY a.position)::text[] AS case_titles,
       ARRAY(SELECT cur.subject FROM agenda_items a
             CROSS JOIN LATERAL (SELECT v.subject FROM agenda_item_versions v
                                 WHERE v.agenda_item_id = a.id AND v.association_id = a.association_id
                                 ORDER BY v.created_at DESC, v.id DESC LIMIT 1) cur
             WHERE a.protocol_id = p.id AND a.association_id = p.association_id AND btrim(cur.subject) <> ''
             ORDER BY a.position)::text[] AS agenda_subjects
FROM protocols p
JOIN meetings m ON m.id = p.meeting_id AND m.association_id = p.association_id
WHERE p.association_id = sqlc.arg(association_id)
  AND (sqlc.narg(state)::varchar IS NULL OR p.state = sqlc.narg(state)::varchar)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
   OR (p.created_at, p.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg(row_limit);

-- name: LockProtocolAtRevision :many
-- Holds off a writer of the same draft; no row when the stored revision is not the one the caller read.
SELECT id FROM protocols
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND revision = sqlc.arg(revision)
FOR UPDATE;

-- name: DeleteProtocolDraft :exec
-- One statement, so the foreign keys between the rows are checked when all of them are gone. What a draft must
-- not have (poll rounds, print copies, a snapshot) is not deleted here: its foreign key refuses the statement.
WITH items AS (
    SELECT agenda_items.id FROM agenda_items WHERE agenda_items.association_id = sqlc.arg(association_id) AND agenda_items.protocol_id = sqlc.arg(id)
), slots AS (
    SELECT decision_slots.id FROM decision_slots WHERE decision_slots.association_id = sqlc.arg(association_id) AND decision_slots.agenda_item_id IN (SELECT items.id FROM items)
), turns AS (
    SELECT assistant_turns.id FROM assistant_turns WHERE assistant_turns.association_id = sqlc.arg(association_id) AND assistant_turns.protocol_id = sqlc.arg(id)
), d1 AS (
    DELETE FROM slot_confirmations WHERE slot_confirmations.association_id = sqlc.arg(association_id) AND slot_confirmations.slot_id IN (SELECT slots.id FROM slots)
), d2 AS (
    DELETE FROM slot_values WHERE slot_values.association_id = sqlc.arg(association_id) AND slot_values.slot_id IN (SELECT slots.id FROM slots)
), d3 AS (
    DELETE FROM decision_slots WHERE decision_slots.association_id = sqlc.arg(association_id) AND decision_slots.id IN (SELECT slots.id FROM slots)
), d4 AS (
    DELETE FROM agenda_item_versions WHERE agenda_item_versions.association_id = sqlc.arg(association_id) AND agenda_item_versions.agenda_item_id IN (SELECT items.id FROM items)
), d9 AS (
    DELETE FROM agenda_item_documents WHERE agenda_item_documents.association_id = sqlc.arg(association_id) AND agenda_item_documents.agenda_item_id IN (SELECT items.id FROM items)
), d10 AS (
    DELETE FROM decision_proposals WHERE decision_proposals.association_id = sqlc.arg(association_id) AND decision_proposals.agenda_item_id IN (SELECT items.id FROM items)
), d5 AS (
    DELETE FROM agenda_items WHERE agenda_items.association_id = sqlc.arg(association_id) AND agenda_items.id IN (SELECT items.id FROM items)
), d6 AS (
    DELETE FROM assistant_turn_documents WHERE assistant_turn_documents.association_id = sqlc.arg(association_id) AND assistant_turn_documents.assistant_turn_id IN (SELECT turns.id FROM turns)
), d7 AS (
    DELETE FROM assistant_turns WHERE assistant_turns.association_id = sqlc.arg(association_id) AND assistant_turns.id IN (SELECT turns.id FROM turns)
), d8 AS (
    DELETE FROM protocol_transitions WHERE protocol_transitions.association_id = sqlc.arg(association_id) AND protocol_transitions.protocol_id = sqlc.arg(id)
)
DELETE FROM protocols WHERE protocols.association_id = sqlc.arg(association_id) AND protocols.id = sqlc.arg(id);

-- name: ListNumberedProtocols :many
-- The protocols that hold a number, with what the renumbering orders them by (AC-117).
SELECT p.id, p.meeting_id, p.state, p.revision, p.number::integer AS number, m.held_at,
       COALESCE((SELECT MAX(t.created_at) FROM protocol_transitions t
                 WHERE t.protocol_id = p.id AND t.association_id = p.association_id AND t.to_state = 'ready_for_signing'),
                p.created_at)::timestamptz AS numbered_at
FROM protocols p
JOIN meetings m ON m.id = p.meeting_id AND m.association_id = p.association_id
WHERE p.association_id = sqlc.arg(association_id) AND p.number IS NOT NULL;

-- name: ClearProtocolNumbers :exec
UPDATE protocols SET number = NULL
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

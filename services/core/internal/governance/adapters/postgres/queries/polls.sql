-- The vote of a protocol and its PDF (ADR-0024). Every query filters by association_id explicitly (ADR-0015).

-- name: HoldProtocol :many
-- Holds off a change of the protocol's state until the transaction ends; votes do not wait for each other.
SELECT id FROM protocols
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR SHARE;

-- name: InsertPrintCopy :exec
INSERT INTO print_copies (id, association_id, protocol_id, protocol_revision, number, file_id, requested_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), sqlc.arg(protocol_revision), sqlc.arg(number),
        sqlc.arg(file_id), sqlc.arg(requested_by_member_id));

-- name: InsertPollRound :exec
-- The next round of the protocol, whose row the caller holds.
INSERT INTO poll_rounds (id, association_id, protocol_id, round_number, protocol_revision, frozen, opened_by_member_id)
SELECT sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), COALESCE(MAX(r.round_number), 0) + 1,
       sqlc.arg(protocol_revision), sqlc.arg(frozen), sqlc.arg(opened_by_member_id)
FROM poll_rounds r
WHERE r.association_id = sqlc.arg(association_id) AND r.protocol_id = sqlc.arg(protocol_id);

-- name: InsertPollVote :exec
INSERT INTO poll_votes (id, association_id, poll_round_id, agenda_item_id, board_member_id, choice)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(poll_round_id), sqlc.arg(agenda_item_id),
        sqlc.arg(board_member_id), sqlc.arg(choice));

-- name: ClosePollRound :exec
UPDATE poll_rounds SET closed_at = now(), closed_by_member_id = sqlc.arg(member_id)::uuid
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id) AND closed_at IS NULL;

-- name: VoidPrintCopies :exec
UPDATE print_copies SET voided_at = now()
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id) AND voided_at IS NULL;

-- name: ListPollRounds :many
-- Served by uq_poll_rounds_protocol_round.
SELECT id, round_number, protocol_revision, opened_by_member_id, closed_at, closed_by_member_id, created_at
FROM poll_rounds
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id)
ORDER BY round_number;

-- name: ListPollVotes :many
-- Every cast of the protocol, oldest first.
SELECT v.poll_round_id, v.agenda_item_id, v.board_member_id, v.choice, v.created_at
FROM poll_votes v
JOIN poll_rounds r ON r.id = v.poll_round_id AND r.association_id = v.association_id
WHERE v.association_id = sqlc.arg(association_id) AND r.protocol_id = sqlc.arg(protocol_id)
ORDER BY v.created_at, v.id;

-- name: ListPrintCopies :many
SELECT c.id, c.protocol_revision, c.number, c.requested_by_member_id, c.voided_at, c.created_at,
       f.id AS file_id, f.original_name, f.media_type, f.size_bytes, f.sha256, f.uploaded_by_member_id,
       f.created_at AS file_created_at
FROM print_copies c
JOIN files f ON f.id = c.file_id AND f.association_id = c.association_id
WHERE c.association_id = sqlc.arg(association_id) AND c.protocol_id = sqlc.arg(protocol_id)
ORDER BY c.protocol_revision;

-- name: GetLastPollRoundFrozen :one
SELECT frozen FROM poll_rounds
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id)
ORDER BY round_number DESC
LIMIT 1;

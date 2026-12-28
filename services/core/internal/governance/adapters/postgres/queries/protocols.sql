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
-- The search applies only when searching is true. A signed protocol is matched by one of its registry entries
-- (the signed values, which hang on its first snapshot); any other by its meeting instant (held_from inclusive, held_before exclusive) and by one
-- agenda item: its latest subject and, when by_card is true, one linked document among matched_document_ids
-- (MatchDocumentsByCard).
SELECT p.id, p.meeting_id, m.held_at AS meeting_held_at, p.state, p.revision, p.number, p.created_at,
       (SELECT f.number FROM protocol_snapshots f
        WHERE f.protocol_id = p.id AND f.association_id = p.association_id AND f.kind = 'signed'
          AND f.replaces_snapshot_id IS NULL) AS paper_number,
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
  AND (NOT sqlc.arg(searching)::bool OR CASE WHEN p.state = 'signed' THEN EXISTS (
        SELECT 1 FROM protocol_snapshots s
        JOIN registry_entries r ON r.snapshot_id = s.id AND r.association_id = s.association_id
        WHERE s.protocol_id = p.id AND s.association_id = p.association_id
          AND (sqlc.narg(counterparty)::text IS NULL OR strpos(lower(normalize(r.counterparty, NFC)),
            lower(normalize(sqlc.narg(counterparty)::text, NFC))) > 0)
          AND (sqlc.narg(subject)::text IS NULL OR strpos(lower(normalize(r.subject, NFC)),
            lower(normalize(sqlc.narg(subject)::text, NFC))) > 0)
          AND (sqlc.narg(amount_from)::bigint IS NULL OR r.amount_kopiyky >= sqlc.narg(amount_from)::bigint)
          AND (sqlc.narg(amount_to)::bigint IS NULL OR r.amount_kopiyky <= sqlc.narg(amount_to)::bigint)
          AND (sqlc.narg(date_from)::date IS NULL OR r.meeting_date >= sqlc.narg(date_from)::date)
          AND (sqlc.narg(date_to)::date IS NULL OR r.meeting_date <= sqlc.narg(date_to)::date))
    ELSE (sqlc.narg(held_from)::timestamptz IS NULL OR m.held_at >= sqlc.narg(held_from)::timestamptz)
      AND (sqlc.narg(held_before)::timestamptz IS NULL OR m.held_at < sqlc.narg(held_before)::timestamptz)
      AND ((NOT sqlc.arg(by_card)::bool AND sqlc.narg(subject)::text IS NULL)
        OR EXISTS (
          SELECT 1 FROM agenda_items i
          WHERE i.protocol_id = p.id AND i.association_id = p.association_id
            AND (sqlc.narg(subject)::text IS NULL OR strpos(
                  lower(normalize((SELECT v.subject FROM agenda_item_versions v
                                   WHERE v.agenda_item_id = i.id AND v.association_id = i.association_id
                                   ORDER BY v.created_at DESC, v.id DESC LIMIT 1), NFC)),
                  lower(normalize(sqlc.narg(subject)::text, NFC))) > 0)
            AND (NOT sqlc.arg(by_card)::bool OR EXISTS (
                SELECT 1 FROM agenda_item_documents l
                WHERE l.agenda_item_id = i.id AND l.association_id = i.association_id
                  AND l.document_id = ANY(sqlc.arg(matched_document_ids)::uuid[])))))
    END)
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg(row_limit);

-- name: MatchDocumentsByCard :many
-- The linked documents whose newest version (the last by (created_at, id) of the linked one and its
-- descendants) has a latest card that fits. UNION stops a cycle. Apart from ListProtocols: the planner
-- overrates a recursive CTE enough to JIT-compile the whole listing.
WITH RECURSIVE chain AS (
    SELECT l.document_id AS linked_id, l.document_id AS id FROM agenda_item_documents l
    WHERE l.association_id = sqlc.arg(association_id)
    UNION
    SELECT chain.linked_id, d.id FROM case_documents d
    JOIN chain ON d.previous_version_id = chain.id
    WHERE d.association_id = sqlc.arg(association_id)
)
SELECT newest.linked_id
    FROM (SELECT DISTINCT ON (chain.linked_id) chain.linked_id, v.id
          FROM chain
          JOIN case_documents v ON v.id = chain.id AND v.association_id = sqlc.arg(association_id)
          ORDER BY chain.linked_id, v.created_at DESC, v.id DESC) newest
    JOIN document_card_revisions c ON c.document_id = newest.id AND c.association_id = sqlc.arg(association_id)
        AND c.revision = (SELECT max(x.revision) FROM document_card_revisions x
                          WHERE x.association_id = c.association_id AND x.document_id = c.document_id)
    WHERE (sqlc.narg(counterparty)::text IS NULL OR strpos(lower(normalize(c.counterparty, NFC)),
            lower(normalize(sqlc.narg(counterparty)::text, NFC))) > 0)
      AND (sqlc.narg(amount_from)::bigint IS NULL OR c.total_kopiyky >= sqlc.narg(amount_from)::bigint)
      AND (sqlc.narg(amount_to)::bigint IS NULL OR c.total_kopiyky <= sqlc.narg(amount_to)::bigint);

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
SELECT p.id, p.state, p.revision, p.number::integer AS number, m.held_at,
       COALESCE((SELECT MAX(t.created_at) FROM protocol_transitions t
                 WHERE t.protocol_id = p.id AND t.association_id = p.association_id AND t.to_state = 'ready_for_signing'),
                p.created_at)::timestamptz AS numbered_at,
       (SELECT s.number FROM protocol_snapshots s
        WHERE s.protocol_id = p.id AND s.association_id = p.association_id AND s.kind = 'signed'
          AND s.replaces_snapshot_id IS NULL) AS paper_number
FROM protocols p
JOIN meetings m ON m.id = p.meeting_id AND m.association_id = p.association_id
WHERE p.association_id = sqlc.arg(association_id) AND p.number IS NOT NULL;

-- name: ClearProtocolNumbers :exec
UPDATE protocols SET number = NULL
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListSignedFiles :many
-- The files a signed snapshot pins, with their storage ids.
SELECT id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id, created_at
FROM files
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: InsertSignedSnapshot :exec
INSERT INTO protocol_snapshots
    (id, association_id, protocol_id, replaces_snapshot_id, kind, number, meeting_date, schema_version, snapshot, fingerprint,
     created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), sqlc.narg(replaces_snapshot_id), 'signed',
        sqlc.arg(number), sqlc.arg(meeting_date), sqlc.arg(schema_version), sqlc.arg(snapshot), sqlc.arg(fingerprint),
        sqlc.arg(created_by_member_id));

-- name: InsertRegistryEntry :exec
INSERT INTO registry_entries
    (id, association_id, snapshot_id, agenda_item_id, number, meeting_date, subject, counterparty, amount_kopiyky, currency)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(snapshot_id), sqlc.arg(agenda_item_id), sqlc.arg(number),
        sqlc.arg(meeting_date), sqlc.arg(subject), sqlc.narg(counterparty), sqlc.narg(amount_kopiyky), sqlc.narg(currency));

-- name: InsertSignedCopyCheck :exec
INSERT INTO signed_copy_checks (id, association_id, protocol_id, model, created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(protocol_id), sqlc.arg(model), sqlc.arg(created_by_member_id));

-- name: FinishSignedCopyCheck :exec
UPDATE signed_copy_checks
SET error_class = sqlc.narg(error_class), input_tokens = sqlc.arg(input_tokens), output_tokens = sqlc.arg(output_tokens),
    duration_ms = sqlc.arg(duration_ms), finished_at = now()
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

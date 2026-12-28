-- name: SearchRegistryDecisions :many
-- Decisions of signed protocols, newest meeting first by the (meeting_date, id) keyset. A NULL filter is
-- off; counterparty and subject match as case-insensitive "contains" on the NFC form of both sides (strpos, so % and _
-- stay literal).
SELECT r.id, r.agenda_item_id, s.protocol_id, p.number::int4 AS number, r.number AS paper_number, r.meeting_date,
       r.subject, r.counterparty, r.amount_kopiyky, r.currency
FROM registry_entries r
JOIN protocol_snapshots s ON s.id = r.snapshot_id
JOIN protocols p ON p.id = s.protocol_id AND p.association_id = r.association_id
WHERE r.association_id = sqlc.arg(association_id)
  AND (sqlc.narg(counterparty)::text IS NULL OR strpos(lower(normalize(r.counterparty, NFC)),
            lower(normalize(sqlc.narg(counterparty)::text, NFC))) > 0)
  AND (sqlc.narg(subject)::text IS NULL OR strpos(lower(normalize(r.subject, NFC)),
            lower(normalize(sqlc.narg(subject)::text, NFC))) > 0)
  AND (sqlc.narg(amount)::bigint IS NULL OR r.amount_kopiyky = sqlc.narg(amount)::bigint)
  AND (sqlc.narg(amount_from)::bigint IS NULL OR r.amount_kopiyky >= sqlc.narg(amount_from)::bigint)
  AND (sqlc.narg(amount_to)::bigint IS NULL OR r.amount_kopiyky <= sqlc.narg(amount_to)::bigint)
  AND (sqlc.narg(date_from)::date IS NULL OR r.meeting_date >= sqlc.narg(date_from)::date)
  AND (sqlc.narg(date_to)::date IS NULL OR r.meeting_date <= sqlc.narg(date_to)::date)
  AND (sqlc.narg(after_date)::date IS NULL OR (r.meeting_date, r.id) < (sqlc.narg(after_date)::date, sqlc.narg(after_id)::uuid))
ORDER BY r.meeting_date DESC, r.id DESC
LIMIT sqlc.arg(row_limit);

-- name: ListSignedSnapshots :many
-- The versions of one signed protocol along the chain of corrections, the current one (that nothing replaces) first,
-- with the number the protocol holds now; a withdrawn protocol has none of this kind.
WITH RECURSIVE chain AS (
    SELECT f.id, 0 AS depth FROM protocol_snapshots f
    WHERE f.association_id = sqlc.arg(association_id) AND f.protocol_id = sqlc.arg(protocol_id)
      AND f.kind = 'signed' AND f.replaces_snapshot_id IS NULL
    UNION ALL
    SELECT n.id, chain.depth + 1 FROM protocol_snapshots n
    JOIN chain ON n.replaces_snapshot_id = chain.id
    WHERE n.association_id = sqlc.arg(association_id)
)
SELECT s.id, s.number::int4 AS paper_number, p.number::int4 AS number, s.meeting_date, s.snapshot
FROM chain
JOIN protocol_snapshots s ON s.id = chain.id
JOIN protocols p ON p.id = s.protocol_id AND p.association_id = s.association_id
ORDER BY chain.depth DESC;

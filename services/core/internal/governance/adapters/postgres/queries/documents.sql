-- name: ListLibraryDocuments :many
-- The latest versions with their latest card, newest first by the (created_at, id) keyset. A NULL filter is off;
-- the search is a case-insensitive "contains" (strpos, so % and _ stay literal). Both sides are compared as NFC:
-- macOS file names come decomposed.
SELECT d.id, d.case_id, d.document_date, d.created_by_member_id, d.created_at,
       f.id AS file_id, f.original_name, f.media_type, f.size_bytes, f.sha256,
       f.uploaded_by_member_id, f.created_at AS file_created_at,
       c.revision, c.kind, c.number, c.document_date AS card_date, c.counterparty, c.counterparty_code, c.subject, c.due_text, c.description,
       c.net_kopiyky, c.vat_kopiyky, c.total_kopiyky,
       c.net_confirmed_by_member_id, c.net_confirmed_at, c.vat_confirmed_by_member_id, c.vat_confirmed_at,
       c.total_confirmed_by_member_id, c.total_confirmed_at, c.amounts_state, c.reading_id
FROM case_documents d
JOIN files f ON f.id = d.file_id AND f.association_id = d.association_id
LEFT JOIN document_card_revisions c
       ON c.association_id = d.association_id AND c.document_id = d.id
      AND c.revision = (SELECT max(m.revision) FROM document_card_revisions m
                        WHERE m.association_id = d.association_id AND m.document_id = d.id)
WHERE d.association_id = sqlc.arg(association_id)
  AND NOT EXISTS (SELECT 1 FROM case_documents n
                  WHERE n.association_id = d.association_id AND n.previous_version_id = d.id)
  AND (sqlc.narg(query)::text IS NULL
       OR strpos(lower(normalize(f.original_name, NFC)), lower(normalize(sqlc.narg(query)::text, NFC))) > 0
       OR strpos(lower(normalize(c.number, NFC)), lower(normalize(sqlc.narg(query)::text, NFC))) > 0
       OR strpos(lower(normalize(c.counterparty, NFC)), lower(normalize(sqlc.narg(query)::text, NFC))) > 0)
  AND (sqlc.narg(kind)::text IS NULL OR c.kind = sqlc.narg(kind)::text)
  AND (NOT sqlc.arg(unconfirmed)::bool OR c.amounts_state IS NULL OR c.amounts_state IN ('no_card', 'needs_review'))
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
       OR (d.created_at, d.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY d.created_at DESC, d.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetLibraryDocument :one
SELECT d.id, d.case_id, d.document_date, d.created_by_member_id, d.created_at,
       f.id AS file_id, f.original_name, f.media_type, f.size_bytes, f.sha256,
       f.uploaded_by_member_id, f.created_at AS file_created_at,
       c.revision, c.kind, c.number, c.document_date AS card_date, c.counterparty, c.counterparty_code, c.subject, c.due_text, c.description,
       c.net_kopiyky, c.vat_kopiyky, c.total_kopiyky,
       c.net_confirmed_by_member_id, c.net_confirmed_at, c.vat_confirmed_by_member_id, c.vat_confirmed_at,
       c.total_confirmed_by_member_id, c.total_confirmed_at, c.amounts_state, c.reading_id
FROM case_documents d
JOIN files f ON f.id = d.file_id AND f.association_id = d.association_id
LEFT JOIN document_card_revisions c
       ON c.association_id = d.association_id AND c.document_id = d.id
      AND c.revision = (SELECT max(m.revision) FROM document_card_revisions m
                        WHERE m.association_id = d.association_id AND m.document_id = d.id)
WHERE d.association_id = sqlc.arg(association_id) AND d.id = sqlc.arg(id);

-- name: LockDocument :one
SELECT id FROM case_documents
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: HoldDocument :one
-- Another context links the version: it stays until the transaction ends, because a delete or split takes FOR UPDATE.
SELECT id FROM case_documents
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR KEY SHARE;

-- name: DocumentSuperseded :one
SELECT EXISTS (
    SELECT 1 FROM case_documents
    WHERE association_id = sqlc.arg(association_id) AND previous_version_id = sqlc.arg(id)::uuid
)::bool;

-- name: ListDocumentVersions :many
-- Ancestors and descendants of one version, oldest first; UNION stops a cycle.
WITH RECURSIVE older AS (
    SELECT a.id, a.previous_version_id, a.created_at FROM case_documents a
    WHERE a.association_id = sqlc.arg(association_id) AND a.id = sqlc.arg(id)
    UNION
    SELECT b.id, b.previous_version_id, b.created_at FROM case_documents b
    JOIN older ON b.id = older.previous_version_id
    WHERE b.association_id = sqlc.arg(association_id)
), newer AS (
    SELECT n.id, n.previous_version_id, n.created_at FROM case_documents n
    WHERE n.association_id = sqlc.arg(association_id) AND n.id = sqlc.arg(id)
    UNION
    SELECT m.id, m.previous_version_id, m.created_at FROM case_documents m
    JOIN newer ON m.previous_version_id = newer.id
    WHERE m.association_id = sqlc.arg(association_id)
)
SELECT older.id, older.previous_version_id, older.created_at FROM older
UNION
SELECT newer.id, newer.previous_version_id, newer.created_at FROM newer
ORDER BY created_at, id;

-- name: InsertDocumentCard :exec
INSERT INTO document_card_revisions (
    id, association_id, document_id, revision, kind, number, document_date, counterparty, counterparty_code, subject,
    due_text, description, net_kopiyky, vat_kopiyky, total_kopiyky, currency,
    net_confirmed_by_member_id, net_confirmed_at, vat_confirmed_by_member_id, vat_confirmed_at,
    total_confirmed_by_member_id, total_confirmed_at, amounts_state, created_by_member_id, reading_id)
VALUES (
    sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(document_id), sqlc.arg(revision), sqlc.narg(kind),
    sqlc.narg(number), sqlc.narg(document_date), sqlc.narg(counterparty), sqlc.narg(counterparty_code),
    sqlc.narg(subject), sqlc.narg(due_text), sqlc.narg(description), sqlc.narg(net_kopiyky), sqlc.narg(vat_kopiyky), sqlc.narg(total_kopiyky), 'UAH',
    sqlc.narg(net_confirmed_by_member_id), sqlc.narg(net_confirmed_at), sqlc.narg(vat_confirmed_by_member_id),
    sqlc.narg(vat_confirmed_at), sqlc.narg(total_confirmed_by_member_id), sqlc.narg(total_confirmed_at),
    sqlc.arg(amounts_state), sqlc.arg(created_by_member_id), sqlc.narg(reading_id));

-- name: ListDocumentUses :many
-- For each requested document, the protocols (withdrawn ones left out) with an item linked to any ancestor or
-- descendant version of it, newest meeting first. UNION stops a cycle.
WITH RECURSIVE older AS (
    SELECT a.id AS requested_id, a.id, a.previous_version_id FROM case_documents a
    WHERE a.association_id = sqlc.arg(association_id) AND a.id = ANY(sqlc.arg(document_ids)::uuid[])
    UNION
    SELECT older.requested_id, b.id, b.previous_version_id FROM case_documents b
    JOIN older ON b.id = older.previous_version_id
    WHERE b.association_id = sqlc.arg(association_id)
), newer AS (
    SELECT n.id AS requested_id, n.id FROM case_documents n
    WHERE n.association_id = sqlc.arg(association_id) AND n.id = ANY(sqlc.arg(document_ids)::uuid[])
    UNION
    SELECT newer.requested_id, m.id FROM case_documents m
    JOIN newer ON m.previous_version_id = newer.id
    WHERE m.association_id = sqlc.arg(association_id)
), chain AS (
    SELECT older.requested_id, older.id FROM older
    UNION
    SELECT newer.requested_id, newer.id FROM newer
)
SELECT u.document_id, u.protocol_id, u.held_at, u.state
FROM (
    SELECT DISTINCT chain.requested_id AS document_id, p.id AS protocol_id, m.held_at, p.state
    FROM chain
    JOIN agenda_item_documents l ON l.document_id = chain.id AND l.association_id = sqlc.arg(association_id)
    JOIN agenda_items i ON i.id = l.agenda_item_id AND i.association_id = l.association_id
    JOIN protocols p ON p.id = i.protocol_id AND p.association_id = i.association_id
    JOIN meetings m ON m.id = p.meeting_id AND m.association_id = p.association_id
    WHERE p.state <> 'withdrawn'
) u
ORDER BY u.document_id, u.held_at DESC, u.protocol_id DESC;

-- name: ListCardRevisions :many
-- Every card revision of the documents, oldest first.
SELECT c.document_id, c.revision, c.kind, c.number, c.document_date AS card_date, c.counterparty, c.counterparty_code, c.subject,
       c.due_text, c.description, c.net_kopiyky, c.vat_kopiyky, c.total_kopiyky,
       c.net_confirmed_by_member_id, c.net_confirmed_at, c.vat_confirmed_by_member_id, c.vat_confirmed_at,
       c.total_confirmed_by_member_id, c.total_confirmed_at, c.amounts_state, c.created_at, c.id
FROM document_card_revisions c
WHERE c.association_id = sqlc.arg(association_id) AND c.document_id = ANY(sqlc.arg(document_ids)::uuid[])
ORDER BY c.created_at, c.id;

-- name: ListDocumentTree :many
-- Every version connected to the one with the id, its branches included; UNION stops a cycle.
WITH RECURSIVE tree AS (
    SELECT a.id, a.previous_version_id FROM case_documents a
    WHERE a.association_id = sqlc.arg(association_id) AND a.id = sqlc.arg(id)
    UNION
    SELECT b.id, b.previous_version_id FROM case_documents b
    JOIN tree ON b.id = tree.previous_version_id OR b.previous_version_id = tree.id
    WHERE b.association_id = sqlc.arg(association_id)
)
SELECT tree.id FROM tree ORDER BY tree.id;

-- name: LockDocuments :exec
SELECT id FROM case_documents
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY id
FOR UPDATE;

-- name: LockProtocolsOfDocumentCases :many
-- The protocols with an item started from a справа of the documents, held so that none leaves draft meanwhile.
SELECT p.state FROM protocols p
WHERE p.association_id = sqlc.arg(association_id)
  AND EXISTS (SELECT 1 FROM agenda_items i
              JOIN case_documents d ON d.case_id = i.case_id AND d.association_id = i.association_id
              WHERE i.association_id = p.association_id AND i.protocol_id = p.id
                AND d.id = ANY(sqlc.arg(ids)::uuid[]))
ORDER BY p.id
FOR SHARE;

-- name: DocumentsReferenced :one
SELECT (EXISTS (SELECT 1 FROM agenda_item_documents l
                WHERE l.association_id = sqlc.arg(association_id) AND l.document_id = ANY(sqlc.arg(ids)::uuid[]))
     OR EXISTS (SELECT 1 FROM slot_values v
                WHERE v.association_id = sqlc.arg(association_id) AND v.source_document_id = ANY(sqlc.arg(ids)::uuid[]))
     OR EXISTS (SELECT 1 FROM assistant_turn_documents t
                WHERE t.association_id = sqlc.arg(association_id) AND t.case_document_id = ANY(sqlc.arg(ids)::uuid[]))
     OR EXISTS (SELECT 1 FROM decision_templates dt
                WHERE dt.association_id = sqlc.arg(association_id) AND dt.basis_document_id = ANY(sqlc.arg(ids)::uuid[])))::bool;

-- name: DeleteCardsOfDocuments :exec
DELETE FROM document_card_revisions
WHERE association_id = sqlc.arg(association_id) AND document_id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteReadingPartsOfDocuments :exec
-- Before DeleteReadingsOfDocuments: a part refers to its reading.
DELETE FROM document_reading_parts p
USING document_readings r
WHERE p.association_id = sqlc.arg(association_id) AND p.reading_id = r.id
  AND r.association_id = p.association_id AND r.document_id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteReadingsOfDocuments :exec
DELETE FROM document_readings
WHERE association_id = sqlc.arg(association_id) AND document_id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteDocumentVersions :many
DELETE FROM case_documents
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[])
RETURNING file_id;

-- name: GetSucceededReading :one
-- The successful reading with the id, or the latest one when the id is NULL.
SELECT r.id, r.kind, r.number, r.document_date, r.counterparty, r.counterparty_code, r.subject, r.due_text,
       r.net_kopiyky, r.vat_kopiyky, r.total_kopiyky, r.amounts_issue, r.finished_at, r.page_count,
       (NOT EXISTS (SELECT 1 FROM document_card_revisions c
                    WHERE c.association_id = r.association_id AND c.document_id = r.document_id
                      AND c.created_at > r.finished_at))::bool AS unsaved
FROM document_readings r
WHERE r.association_id = sqlc.arg(association_id) AND r.document_id = sqlc.arg(document_id) AND r.state = 'succeeded'
  AND (sqlc.narg(id)::uuid IS NULL OR r.id = sqlc.narg(id)::uuid)
ORDER BY r.created_at DESC, r.id DESC
LIMIT 1;

-- name: ReadingRunning :one
SELECT EXISTS (
    SELECT 1 FROM document_readings
    WHERE association_id = sqlc.arg(association_id) AND document_id = sqlc.arg(document_id)
      AND state = 'started' AND created_at > now() - interval '2 minutes'
)::bool;

-- name: LockReadingCount :exec
SELECT pg_advisory_xact_lock(hashtextextended('document_readings:' || sqlc.arg(association_id)::uuid::text, 0));

-- name: CountReadingsOfTheDay :one
-- A statement of its own after the lock: its snapshot sees what the previous holder committed.
-- Proposals of item texts (AC-92) and compositions of samples (AC-125) share the limit.
SELECT ((SELECT count(*) FROM document_readings r
         WHERE r.association_id = sqlc.arg(association_id) AND r.created_at > now() - interval '24 hours')
      + (SELECT count(*) FROM decision_proposals p
         WHERE p.association_id = sqlc.arg(association_id) AND p.created_at > now() - interval '24 hours')
      + (SELECT count(*) FROM sample_compositions c
         WHERE c.association_id = sqlc.arg(association_id) AND c.created_at > now() - interval '24 hours'))::bigint;

-- name: InsertSampleComposition :exec
INSERT INTO sample_compositions (id, association_id, state, model, created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), 'started', sqlc.arg(model), sqlc.arg(created_by_member_id));

-- name: FinishSampleComposition :execrows
UPDATE sample_compositions SET
    state = sqlc.arg(state), error_class = sqlc.narg(error_class),
    input_tokens = sqlc.arg(input_tokens), output_tokens = sqlc.arg(output_tokens),
    duration_ms = sqlc.arg(duration_ms), finished_at = now()
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND state = 'started';

-- name: InsertReading :exec
INSERT INTO document_readings (id, association_id, document_id, state, model, created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(document_id), 'started', sqlc.arg(model),
        sqlc.arg(created_by_member_id));

-- name: FinishReading :execrows
UPDATE document_readings SET
    state = sqlc.arg(state), error_class = sqlc.narg(error_class),
    kind = sqlc.narg(kind), number = sqlc.narg(number), document_date = sqlc.narg(document_date),
    counterparty = sqlc.narg(counterparty), counterparty_code = sqlc.narg(counterparty_code),
    subject = sqlc.narg(subject), due_text = sqlc.narg(due_text),
    net_kopiyky = sqlc.narg(net_kopiyky), vat_kopiyky = sqlc.narg(vat_kopiyky),
    total_kopiyky = sqlc.narg(total_kopiyky), amounts_issue = sqlc.narg(amounts_issue),
    input_tokens = sqlc.arg(input_tokens), output_tokens = sqlc.arg(output_tokens),
    duration_ms = sqlc.arg(duration_ms), page_count = sqlc.narg(page_count), finished_at = now()
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) AND state = 'started';

-- name: InsertReadingPart :exec
INSERT INTO document_reading_parts (
    id, association_id, reading_id, position, first_page, last_page, kind, number, document_date, counterparty,
    counterparty_code, subject, due_text, net_kopiyky, vat_kopiyky, total_kopiyky, amounts_issue)
VALUES (
    sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(reading_id), sqlc.arg(position), sqlc.arg(first_page),
    sqlc.arg(last_page), sqlc.narg(kind), sqlc.narg(number), sqlc.narg(document_date), sqlc.narg(counterparty),
    sqlc.narg(counterparty_code), sqlc.narg(subject), sqlc.narg(due_text), sqlc.narg(net_kopiyky), sqlc.narg(vat_kopiyky),
    sqlc.narg(total_kopiyky), sqlc.narg(amounts_issue));

-- name: ListReadingParts :many
SELECT first_page, last_page, kind, number, document_date, counterparty, counterparty_code, subject, due_text,
       net_kopiyky, vat_kopiyky, total_kopiyky, amounts_issue
FROM document_reading_parts
WHERE association_id = sqlc.arg(association_id) AND reading_id = sqlc.arg(reading_id)
ORDER BY position;

-- name: LockProtocolsLinkingDocument :many
-- The protocols with an item linked to the version, held against every writer until the split commits (ADR-0022).
SELECT p.id FROM protocols p
WHERE p.association_id = sqlc.arg(association_id)
  AND EXISTS (SELECT 1 FROM agenda_items i
              JOIN agenda_item_documents l ON l.agenda_item_id = i.id AND l.association_id = i.association_id
              WHERE i.association_id = p.association_id AND i.protocol_id = p.id
                AND l.document_id = sqlc.arg(document_id))
ORDER BY p.id
FOR UPDATE;

-- name: DocumentHeld :one
-- Whether something besides a link rests on the version: what DeleteDocument refuses, links of drafts aside.
SELECT (EXISTS (SELECT 1 FROM slot_values v
                WHERE v.association_id = sqlc.arg(association_id) AND v.source_document_id = sqlc.arg(document_id)::uuid)
     OR EXISTS (SELECT 1 FROM assistant_turn_documents t
                WHERE t.association_id = sqlc.arg(association_id) AND t.case_document_id = sqlc.arg(document_id)::uuid)
     OR EXISTS (SELECT 1 FROM decision_templates dt
                WHERE dt.association_id = sqlc.arg(association_id) AND dt.basis_document_id = sqlc.arg(document_id)::uuid)
     OR EXISTS (SELECT 1 FROM case_documents d
                JOIN agenda_items i ON i.case_id = d.case_id AND i.association_id = d.association_id
                JOIN protocols p ON p.id = i.protocol_id AND p.association_id = i.association_id
                WHERE d.association_id = sqlc.arg(association_id) AND d.id = sqlc.arg(document_id)::uuid
                  AND p.state <> 'draft'))::bool;

-- name: CopyReading :exec
-- A part of a split file gets its values as a reading of its own, by the model that read the whole (ADR-0022).
INSERT INTO document_readings (
    id, association_id, document_id, state, model, kind, number, document_date, counterparty, counterparty_code,
    subject, due_text,
    net_kopiyky, vat_kopiyky, total_kopiyky, amounts_issue, finished_at, created_by_member_id)
SELECT sqlc.arg(id), r.association_id, sqlc.arg(document_id), 'succeeded', r.model, sqlc.narg(kind), sqlc.narg(number),
       sqlc.narg(document_date), sqlc.narg(counterparty), sqlc.narg(counterparty_code), sqlc.narg(subject),
       sqlc.narg(due_text), sqlc.narg(net_kopiyky), sqlc.narg(vat_kopiyky), sqlc.narg(total_kopiyky), sqlc.narg(amounts_issue), now(),
       sqlc.arg(created_by_member_id)
FROM document_readings r
WHERE r.association_id = sqlc.arg(association_id) AND r.id = sqlc.arg(source_id);

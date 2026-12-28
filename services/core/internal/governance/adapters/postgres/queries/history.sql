-- The history of changes. Every branch filters by association_id itself: the row-level security policy of
-- board_member_revisions also shows a person's own rows of other associations.

-- name: ListChanges :many
-- Newest first by the (created_at, id) keyset, nothing older than 3 years. With document_ids only the rows of
-- those document versions come back, and a NULL row_limit means all of them. recorded marks a change_records
-- row, which holds changed fields only; the others hold the whole form before and after. The CTEs read again in a
-- LATERAL per row are NOT MATERIALIZED, so each look-up uses its table's index.
WITH cards AS NOT MATERIALIZED (
    SELECT r.id, r.document_id, r.revision, r.created_at, r.created_by_member_id,
           jsonb_strip_nulls(jsonb_build_object(
               'kind', r.kind, 'number', r.number, 'document_date', r.document_date,
               'counterparty', r.counterparty, 'counterparty_code', r.counterparty_code, 'subject', r.subject,
               'due_text', r.due_text, 'description', r.description,
               'net_kopiyky', r.net_kopiyky, 'net_confirmed', CASE WHEN r.net_confirmed_at IS NOT NULL THEN true END,
               'vat_kopiyky', r.vat_kopiyky, 'vat_confirmed', CASE WHEN r.vat_confirmed_at IS NOT NULL THEN true END,
               'total_kopiyky', r.total_kopiyky, 'total_confirmed', CASE WHEN r.total_confirmed_at IS NOT NULL THEN true END
           )) AS card
    FROM document_card_revisions r
    WHERE r.association_id = sqlc.arg(association_id)
),
members AS NOT MATERIALIZED (
    SELECT r.id, r.board_member_id, r.created_at, r.created_by_member_id, r.full_name,
           jsonb_strip_nulls(jsonb_build_object(
               'full_name', r.full_name, 'sign_in_email', r.sign_in_email, 'position', COALESCE(r.position, 'member'),
               'term_start', r.term_start, 'term_end', r.term_end
           )) AS entry
    FROM board_member_revisions r
    WHERE r.association_id = sqlc.arg(association_id)
),
settings AS NOT MATERIALIZED (
    SELECT r.id, r.created_at, r.created_by_member_id,
           jsonb_build_object(
               'meeting_form', r.meeting_form, 'signers', r.signers, 'register_start_number', r.register_start_number
           ) AS form
    FROM association_settings r
    WHERE r.association_id = sqlc.arg(association_id)
),
changes AS (
    SELECT c.id, c.created_at, c.section::text AS section, c.action::text AS action, c.subject, c.before, c.after,
           c.changed_by_name, c.changed_by_email, NULL::uuid AS author_id, true AS recorded
    FROM change_records c
    WHERE c.association_id = sqlc.arg(association_id) AND sqlc.narg(document_ids)::uuid[] IS NULL
  UNION ALL
    SELECT m.id, m.created_at, 'board', CASE WHEN p.entry IS NULL THEN 'created' ELSE 'changed' END,
           m.full_name, p.entry, m.entry, NULL, NULL, m.created_by_member_id, false
    FROM members m
    LEFT JOIN LATERAL (
        SELECT o.entry FROM members o
        WHERE o.board_member_id = m.board_member_id AND (o.created_at, o.id) < (m.created_at, m.id)
        ORDER BY o.created_at DESC, o.id DESC LIMIT 1
    ) p ON true
    WHERE p.entry IS DISTINCT FROM m.entry AND sqlc.narg(document_ids)::uuid[] IS NULL
  UNION ALL
    SELECT s.id, s.created_at, 'settings', CASE WHEN p.form IS NULL THEN 'created' ELSE 'changed' END,
           NULL, p.form, s.form, NULL, NULL, s.created_by_member_id, false
    FROM settings s
    LEFT JOIN LATERAL (
        SELECT o.form FROM settings o
        WHERE (o.created_at, o.id) < (s.created_at, s.id)
        ORDER BY o.created_at DESC, o.id DESC LIMIT 1
    ) p ON true
    WHERE p.form IS DISTINCT FROM s.form AND sqlc.narg(document_ids)::uuid[] IS NULL
  UNION ALL
    SELECT d.id, d.created_at, 'document', 'created', f.original_name,
           CASE WHEN pf.id IS NOT NULL THEN jsonb_build_object('file_name', pf.original_name) END,
           jsonb_build_object('file_name', f.original_name), NULL, NULL, d.created_by_member_id, false
    FROM case_documents d
    JOIN files f ON f.id = d.file_id AND f.association_id = d.association_id
    LEFT JOIN case_documents pd ON pd.id = d.previous_version_id AND pd.association_id = d.association_id
    LEFT JOIN files pf ON pf.id = pd.file_id AND pf.association_id = d.association_id
    WHERE d.association_id = sqlc.arg(association_id)
      AND (sqlc.narg(document_ids)::uuid[] IS NULL OR d.id = ANY(sqlc.narg(document_ids)::uuid[]))
  UNION ALL
    SELECT c.id, c.created_at, 'document', 'changed', f.original_name, p.card, c.card,
           NULL, NULL, c.created_by_member_id, false
    FROM cards c
    JOIN case_documents d ON d.id = c.document_id AND d.association_id = sqlc.arg(association_id)
    JOIN files f ON f.id = d.file_id AND f.association_id = d.association_id
    LEFT JOIN LATERAL (
        -- The previous revision of this document's card; for the first one, the last of the previous version.
        SELECT o.card FROM cards o
        WHERE o.document_id = c.document_id AND o.revision < c.revision
           OR c.revision = 1 AND o.document_id = d.previous_version_id
        ORDER BY o.revision DESC LIMIT 1
    ) p ON true
    WHERE COALESCE(p.card, '{}') <> c.card
      AND (sqlc.narg(document_ids)::uuid[] IS NULL OR d.id = ANY(sqlc.narg(document_ids)::uuid[]))
)
SELECT h.id, h.created_at, h.section, h.action, h.subject, h.before, h.after,
       -- A revision's author as of that moment, so the name stays after they leave the board.
       COALESCE(h.changed_by_name, a.full_name, '')::text AS changed_by_name,
       COALESCE(h.changed_by_email, a.sign_in_email, '')::text AS changed_by_email,
       h.recorded
FROM changes h
LEFT JOIN LATERAL (
    SELECT r.full_name, r.sign_in_email FROM board_member_revisions r
    WHERE r.association_id = sqlc.arg(association_id) AND r.board_member_id = h.author_id AND r.created_at <= h.created_at
    -- The author's edit of their own entry is shown as they were before it; the new row only when it is their first.
    ORDER BY (r.id = h.id), r.created_at DESC, r.id DESC LIMIT 1
) a ON true
WHERE h.created_at >= now() - interval '3 years'
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
   OR (h.created_at, h.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY h.created_at DESC, h.id DESC
LIMIT sqlc.narg(row_limit)::int;

-- name: ListDeletedDocumentLines :many
-- One row per document among the versions being deleted: the file name of its newest version and that version's
-- card, with the fields of the card branch above.
SELECT f.original_name,
       (SELECT jsonb_strip_nulls(jsonb_build_object(
            'kind', r.kind, 'number', r.number, 'document_date', r.document_date,
            'counterparty', r.counterparty, 'counterparty_code', r.counterparty_code, 'subject', r.subject,
            'due_text', r.due_text, 'description', r.description,
            'net_kopiyky', r.net_kopiyky, 'net_confirmed', CASE WHEN r.net_confirmed_at IS NOT NULL THEN true END,
            'vat_kopiyky', r.vat_kopiyky, 'vat_confirmed', CASE WHEN r.vat_confirmed_at IS NOT NULL THEN true END,
            'total_kopiyky', r.total_kopiyky, 'total_confirmed', CASE WHEN r.total_confirmed_at IS NOT NULL THEN true END))
        FROM document_card_revisions r
        WHERE r.association_id = d.association_id AND r.document_id = d.id
        ORDER BY r.revision DESC LIMIT 1) AS card
FROM case_documents d
JOIN files f ON f.id = d.file_id AND f.association_id = d.association_id
WHERE d.association_id = sqlc.arg(association_id) AND d.id = ANY(sqlc.arg(ids)::uuid[])
  AND NOT EXISTS (SELECT 1 FROM case_documents n
                  WHERE n.association_id = d.association_id AND n.previous_version_id = d.id
                    AND n.id = ANY(sqlc.arg(ids)::uuid[]))
ORDER BY d.created_at, d.id;

-- name: InsertChangeRecord :exec
-- clock_timestamp(), not now(): a save inserts after its row lock, so saves at once list in the order of their chain.
INSERT INTO change_records (id, association_id, section, action, subject, before, after, changed_by_name,
                            changed_by_email, created_at)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(section), sqlc.arg(action), sqlc.narg(subject),
        sqlc.narg(before), sqlc.narg(after), sqlc.narg(changed_by_name), sqlc.narg(changed_by_email),
        COALESCE(sqlc.narg(created_at)::timestamptz, clock_timestamp()));

-- name: ChangeActorName :one
-- The name on the actor's current roster entry, board or ревізор; empty when they have none.
SELECT COALESCE((
    SELECT latest.full_name
    FROM (
        SELECT DISTINCT ON (board_member_id) board_member_id, full_name, sign_in_email, term_start, term_end, position
        FROM board_member_revisions
        WHERE association_id = sqlc.arg(association_id)
        ORDER BY board_member_id, created_at DESC, id DESC
    ) latest
    WHERE lower(latest.sign_in_email) = lower(sqlc.arg(email)::text)
      AND latest.term_start <= sqlc.arg(on_date)::date
      AND (latest.term_end IS NULL OR latest.term_end >= sqlc.arg(on_date)::date)
    ORDER BY COALESCE(latest.position, 'member') = 'auditor', latest.board_member_id
    LIMIT 1
), '')::text AS full_name;

-- name: ChangeDocumentName :one
SELECT f.original_name FROM case_documents d
JOIN files f ON f.id = d.file_id AND f.association_id = d.association_id
WHERE d.association_id = sqlc.arg(association_id) AND d.id = sqlc.arg(id);

-- name: PurgeChangeRecords :exec
DELETE FROM change_records
WHERE association_id = sqlc.arg(association_id) AND created_at < now() - interval '3 years';

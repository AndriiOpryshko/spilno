-- The kept originals of samples and layouts (AC-134, ADR-0025): a row of files that samples and layouts name by
-- example_file_id. Every query filters by association_id explicitly (ADR-0015).

-- name: ListExampleFiles :many
SELECT id, original_name, media_type, size_bytes, sha256, uploaded_by_member_id, created_at FROM files
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListTemplateExamples :many
SELECT id, example_file_id FROM decision_templates
WHERE association_id = sqlc.arg(association_id) AND example_file_id IS NOT NULL;

-- name: ListLayoutExamples :many
SELECT id, example_file_id FROM protocol_layouts
WHERE association_id = sqlc.arg(association_id) AND example_file_id IS NOT NULL;

-- name: HoldTemplateExample :one
-- Holds the sample's row against every writer until the transaction ends.
SELECT name FROM decision_templates
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR NO KEY UPDATE;

-- name: HoldLayoutExample :one
SELECT name FROM protocol_layouts
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id)
FOR NO KEY UPDATE;

-- name: SetTemplateExample :exec
UPDATE decision_templates SET example_file_id = sqlc.narg(file_id)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

-- name: SetLayoutExample :exec
UPDATE protocol_layouts SET example_file_id = sqlc.narg(file_id)
WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id);

-- name: LockExampleFile :one
-- Whoever takes the last name off a file waits here for the others that take one off.
SELECT id FROM files WHERE association_id = sqlc.arg(association_id) AND id = sqlc.arg(id) FOR UPDATE;

-- name: ExampleFileNamed :one
-- A statement of its own after the lock: its snapshot sees what the previous holder committed. Served by
-- idx_decision_templates_example_file and idx_protocol_layouts_example_file.
SELECT (EXISTS (SELECT 1 FROM decision_templates t
                WHERE t.association_id = sqlc.arg(association_id) AND t.example_file_id = sqlc.arg(id)::uuid)
     OR EXISTS (SELECT 1 FROM protocol_layouts l
                WHERE l.association_id = sqlc.arg(association_id) AND l.example_file_id = sqlc.arg(id)::uuid))::bool;

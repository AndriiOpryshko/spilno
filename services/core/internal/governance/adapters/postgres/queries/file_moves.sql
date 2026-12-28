-- The copies of a move to another Drive account.

-- name: StoredFilesSummary :one
SELECT count(*)::int AS files, COALESCE(sum(size_bytes), 0)::bigint AS bytes
FROM files f
WHERE f.association_id = sqlc.arg(association_id) AND NOT EXISTS (
    SELECT 1 FROM file_moves m
    WHERE m.association_id = f.association_id AND m.file_id = f.id AND m.left_in_account_email IS NOT NULL);

-- name: CopiedFilesSummary :one
SELECT count(*)::int AS files, COALESCE(sum(f.size_bytes), 0)::bigint AS bytes
FROM file_moves m JOIN files f ON f.id = m.file_id AND f.association_id = m.association_id
WHERE m.association_id = sqlc.arg(association_id) AND m.drive_revision_id IS NOT NULL AND m.problem IS NULL;

-- name: ListFileMoveProblems :many
SELECT f.id AS file_id, d.id AS document_id, f.original_name, m.problem::text AS problem
FROM file_moves m
JOIN files f ON f.id = m.file_id AND f.association_id = m.association_id
LEFT JOIN LATERAL (
    SELECT c.id FROM case_documents c
    WHERE c.association_id = f.association_id AND c.file_id = f.id ORDER BY c.id LIMIT 1
) d ON true
WHERE m.association_id = sqlc.arg(association_id) AND m.problem IS NOT NULL AND m.left_in_account_email IS NULL
ORDER BY f.created_at, f.id;

-- name: ListLeftFiles :many
SELECT f.id AS file_id, d.id AS document_id, f.original_name, m.problem::text AS problem,
    m.left_in_account_email::text AS account
FROM file_moves m
JOIN files f ON f.id = m.file_id AND f.association_id = m.association_id
LEFT JOIN LATERAL (
    SELECT c.id FROM case_documents c
    WHERE c.association_id = f.association_id AND c.file_id = f.id ORDER BY c.id LIMIT 1
) d ON true
WHERE m.association_id = sqlc.arg(association_id) AND m.left_in_account_email IS NOT NULL
ORDER BY f.created_at, f.id;

-- name: ListFilesToMove :many
-- The files with no copy and no problem yet; reserved_id is set when an upload was already tried.
SELECT f.id, f.drive_file_id, f.sha256, f.size_bytes, f.media_type, m.drive_file_id AS reserved_id
FROM files f
LEFT JOIN file_moves m ON m.file_id = f.id AND m.association_id = f.association_id
WHERE f.association_id = sqlc.arg(association_id) AND m.drive_revision_id IS NULL AND m.problem IS NULL
ORDER BY f.created_at, f.id;

-- name: ListMovedCopies :many
SELECT f.id, m.drive_file_id::text AS drive_file_id, f.sha256, f.size_bytes
FROM file_moves m JOIN files f ON f.id = m.file_id AND f.association_id = m.association_id
WHERE m.association_id = sqlc.arg(association_id) AND m.drive_revision_id IS NOT NULL AND m.problem IS NULL
ORDER BY f.created_at, f.id;

-- name: SaveFileMove :exec
INSERT INTO file_moves (file_id, association_id, drive_file_id, drive_revision_id, problem)
VALUES (sqlc.arg(file_id), sqlc.arg(association_id), sqlc.narg(drive_file_id), sqlc.narg(drive_revision_id), sqlc.narg(problem))
ON CONFLICT (file_id) DO UPDATE SET drive_file_id = EXCLUDED.drive_file_id,
    drive_revision_id = EXCLUDED.drive_revision_id, problem = EXCLUDED.problem;

-- name: DeleteFileMove :exec
DELETE FROM file_moves WHERE association_id = sqlc.arg(association_id) AND file_id = sqlc.arg(file_id);

-- name: DeleteFileMoves :exec
DELETE FROM file_moves WHERE association_id = sqlc.arg(association_id) AND left_in_account_email IS NULL;

-- name: DeleteFileMoveProblems :exec
DELETE FROM file_moves
WHERE association_id = sqlc.arg(association_id) AND problem IS NOT NULL AND left_in_account_email IS NULL;

-- name: CountFilesNotMoved :one
-- Files with neither a copy nor a problem among the accepted ones.
SELECT count(*)::int FROM files f
LEFT JOIN file_moves m ON m.file_id = f.id AND m.association_id = f.association_id
WHERE f.association_id = sqlc.arg(association_id)
  AND m.left_in_account_email IS NULL
  AND (m.drive_revision_id IS NULL OR m.problem IS NOT NULL)
  AND (m.problem IS NULL OR NOT f.id = ANY(sqlc.arg(accepted)::uuid[]));

-- name: SwitchFilesToCopies :exec
UPDATE files f SET drive_file_id = m.drive_file_id, drive_revision_id = m.drive_revision_id
FROM file_moves m
WHERE m.file_id = f.id AND m.association_id = f.association_id AND f.association_id = sqlc.arg(association_id)
  AND m.drive_revision_id IS NOT NULL AND m.problem IS NULL;

-- name: DeleteCopiedFileMoves :exec
DELETE FROM file_moves
WHERE association_id = sqlc.arg(association_id) AND drive_revision_id IS NOT NULL AND problem IS NULL;

-- name: LeaveFiles :exec
UPDATE file_moves SET left_in_account_email = sqlc.arg(account)::text
WHERE association_id = sqlc.arg(association_id) AND problem IS NOT NULL AND left_in_account_email IS NULL
  AND file_id = ANY(sqlc.arg(accepted)::uuid[]);

-- name: DeleteFilesLeftIn :exec
DELETE FROM file_moves
WHERE association_id = sqlc.arg(association_id) AND lower(left_in_account_email) = lower(sqlc.arg(account)::text);

-- name: InsertStorageMove :exec
INSERT INTO storage_moves (
    id, association_id, google_account_email, refresh_token_ciphertext, refresh_token_nonce,
    encryption_key_id, scopes, drive_root_folder_id, authorized_by_account_id, state
) VALUES (
    @id, @association_id, @google_account_email, @refresh_token_ciphertext, @refresh_token_nonce,
    @encryption_key_id, @scopes, @drive_root_folder_id, @authorized_by_account_id, @state
);

-- name: GetStorageMove :one
SELECT * FROM storage_moves WHERE association_id = @association_id;

-- name: SetStorageMoveState :exec
UPDATE storage_moves SET state = @state, problem = sqlc.narg(problem), started_by_account_id = sqlc.narg(started_by_account_id)
WHERE association_id = @association_id;

-- name: DeleteStorageMove :exec
DELETE FROM storage_moves WHERE association_id = @association_id;

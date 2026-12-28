-- Staged record of live `00075` (repo ADR 0011).
-- Owner: identity. A change of the association's Google Drive account under way (repo ADR 0011): the new account
-- waits here while google_connections stays the only working connection until every file is copied.

-- +goose Up
CREATE TABLE IF NOT EXISTS storage_moves (
    id                       UUID         PRIMARY KEY,
    association_id           UUID         NOT NULL REFERENCES associations (id),
    google_account_email     VARCHAR(320) NOT NULL,
    refresh_token_ciphertext BYTEA        NOT NULL,
    refresh_token_nonce      BYTEA        NOT NULL,
    encryption_key_id        VARCHAR(64)  NOT NULL,
    scopes                   VARCHAR(500) NOT NULL,
    drive_root_folder_id     VARCHAR(128),
    authorized_by_account_id UUID         NOT NULL REFERENCES accounts (id),
    state                    VARCHAR(16)  NOT NULL,
    problem                  VARCHAR(32),
    started_by_account_id    UUID         REFERENCES accounts (id),
    created_at               TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_storage_moves_association_id UNIQUE (association_id)
);

CREATE INDEX IF NOT EXISTS idx_storage_moves_authorized_by ON storage_moves (authorized_by_account_id);
CREATE INDEX IF NOT EXISTS idx_storage_moves_started_by ON storage_moves (started_by_account_id);

ALTER TABLE storage_moves ENABLE ROW LEVEL SECURITY;
ALTER TABLE storage_moves FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON storage_moves
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

ALTER TABLE google_connections ADD COLUMN IF NOT EXISTS moved_from_account_email VARCHAR(320);

-- +goose Down
ALTER TABLE google_connections DROP COLUMN IF EXISTS moved_from_account_email;
DROP TABLE IF EXISTS storage_moves;

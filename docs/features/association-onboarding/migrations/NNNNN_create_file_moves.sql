-- Staged record of live `00076` (repo ADR 0011).
-- Owner: governance. One row per file the move to another Drive account has taken up (repo ADR 0011): the id it
-- has or will have there, and why it could not be copied. files itself changes only when the move is complete. A row
-- with left_in_account_email is permanent: its file stayed behind in that account.

-- +goose Up
CREATE TABLE IF NOT EXISTS file_moves (
    file_id           UUID         PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    association_id    UUID         NOT NULL,
    drive_file_id     VARCHAR(128),
    drive_revision_id VARCHAR(128),
    problem           VARCHAR(16),
    left_in_account_email VARCHAR(320),
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_file_moves_association_id ON file_moves (association_id);

ALTER TABLE file_moves ENABLE ROW LEVEL SECURITY;
ALTER TABLE file_moves FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON file_moves
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS file_moves;

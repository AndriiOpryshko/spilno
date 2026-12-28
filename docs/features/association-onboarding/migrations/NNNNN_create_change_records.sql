-- Staged record of live `00073` (promote number chosen by hand: 00072 is taken by another open branch).
-- Owner: governance. The history of changes that are not kept as revisions of their own rows: what identity and
-- finance overwrite, decision templates, and deleted documents. Append-only; rows older than 3 years are deleted.

-- +goose Up
CREATE TABLE IF NOT EXISTS change_records (
    id                UUID         PRIMARY KEY,
    association_id    UUID         NOT NULL,
    section           VARCHAR(16)  NOT NULL,
    action            VARCHAR(16)  NOT NULL,
    subject           VARCHAR(255),
    -- JSONB: the changed fields of eight different forms, only ever shown.
    before            JSONB,
    after             JSONB,
    changed_by_name   VARCHAR(200),
    changed_by_email  VARCHAR(320),
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_change_records_association_created
    ON change_records (association_id, created_at DESC, id DESC);

ALTER TABLE change_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE change_records FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON change_records
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- Append-only; DELETE stays for the retention of 3 years.
REVOKE UPDATE ON change_records FROM spilno_app;

-- Retention only: no code path, and no mistake in one, deletes an entry younger than that.
CREATE POLICY only_expired_deleted ON change_records AS RESTRICTIVE FOR DELETE
    USING (created_at < now() - interval '3 years');

-- +goose Down
DROP TABLE IF EXISTS change_records;

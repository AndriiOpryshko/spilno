-- Staged as docs/features/association-onboarding/migrations/NNNNN_create_association_requisites.sql.
-- Owner: identity. Origin: T137; docs/adr/0009.
-- +goose Up
CREATE TABLE IF NOT EXISTS association_requisites (
    association_id UUID         PRIMARY KEY,
    phone          VARCHAR(13),
    email          VARCHAR(320),
    iban           VARCHAR(29),
    bank_name      VARCHAR(200),
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now()
);

ALTER TABLE association_requisites ENABLE ROW LEVEL SECURITY;
ALTER TABLE association_requisites FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON association_requisites
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS association_requisites;

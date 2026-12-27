-- Staged as docs/features/contract-uah-equivalent/migrations/NNNNN_create_association_funds.sql.
-- Owner: finance. Origin: T137; docs/adr/0009.
-- +goose Up
-- The primary key makes it one fund per association. The document ids are the library's (governance): no foreign keys
-- across contexts, the ports keep them true.
CREATE TABLE IF NOT EXISTS association_funds (
    association_id          UUID         PRIMARY KEY,
    has_managing_company    BOOLEAN      NOT NULL,
    company_manages_fund    BOOLEAN      NOT NULL,
    name                    VARCHAR(200),
    iban                    VARCHAR(29),
    bank_name               VARCHAR(200),
    contribution_kopiyky    BIGINT,
    managing_company_name   VARCHAR(200),
    managing_company_edrpou VARCHAR(8),
    contract_document_id    UUID,
    agreement_document_id   UUID,
    contract_id             UUID         REFERENCES contracts (id),
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_association_funds_contract_id ON association_funds (contract_id);

ALTER TABLE association_funds ENABLE ROW LEVEL SECURITY;
ALTER TABLE association_funds FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON association_funds
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS association_funds;

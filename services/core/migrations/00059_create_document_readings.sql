-- Staged as docs/features/board-protocol/migrations/20261227140000_create_document_readings.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_document_readings`; never hand-type the number.
-- Owner: governance. Origin: AC-69..AC-77; board-protocol ADR-0021.
-- One attempt of a model to read one document version: what it proposed, never what the card holds.
-- Inserted as 'started' before the model is asked, updated once with the outcome.

-- +goose Up
CREATE TABLE IF NOT EXISTS document_readings (
    id                    UUID          PRIMARY KEY,
    association_id        UUID          NOT NULL,
    document_id           UUID          NOT NULL REFERENCES case_documents (id),
    state                 VARCHAR(16)   NOT NULL,
    model                 VARCHAR(100)  NOT NULL,
    kind                  VARCHAR(16),
    number                VARCHAR(100),
    document_date         DATE,
    counterparty          VARCHAR(200),
    subject               VARCHAR(500),
    due_text              VARCHAR(200),
    net_kopiyky           BIGINT,
    vat_kopiyky           BIGINT,
    total_kopiyky         BIGINT,
    amounts_issue         VARCHAR(32),
    error_class           VARCHAR(32),
    input_tokens          INTEGER,
    output_tokens         INTEGER,
    duration_ms           INTEGER,
    finished_at           TIMESTAMPTZ,
    created_by_member_id  UUID          NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_document_readings_document_created
    ON document_readings (document_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_document_readings_association_created
    ON document_readings (association_id, created_at);
CREATE INDEX IF NOT EXISTS idx_document_readings_created_by ON document_readings (created_by_member_id);

ALTER TABLE document_readings ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_readings FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON document_readings
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS document_readings;

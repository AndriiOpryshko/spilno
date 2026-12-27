-- Staged as docs/features/board-protocol/migrations/20261227150000_create_document_reading_parts.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_document_reading_parts`; never hand-type the number.
-- Owner: governance. Origin: AC-78..AC-81; board-protocol ADR-0022.
-- The documents a model found in one file, when there are two or more. Written with the outcome, never updated.

-- +goose Up
ALTER TABLE document_readings ADD COLUMN IF NOT EXISTS page_count INTEGER;

CREATE TABLE IF NOT EXISTS document_reading_parts (
    id              UUID          PRIMARY KEY,
    association_id  UUID          NOT NULL,
    reading_id      UUID          NOT NULL REFERENCES document_readings (id),
    position        INTEGER       NOT NULL,
    first_page      INTEGER       NOT NULL,
    last_page       INTEGER       NOT NULL,
    kind            VARCHAR(16),
    number          VARCHAR(100),
    document_date   DATE,
    counterparty    VARCHAR(200),
    subject         VARCHAR(500),
    due_text        VARCHAR(200),
    net_kopiyky     BIGINT,
    vat_kopiyky     BIGINT,
    total_kopiyky   BIGINT,
    amounts_issue   VARCHAR(32),
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT uq_document_reading_parts_reading_position UNIQUE (reading_id, position)
);

ALTER TABLE document_reading_parts ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_reading_parts FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON document_reading_parts
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

REVOKE UPDATE ON document_reading_parts FROM spilno_app;

-- +goose Down
DROP TABLE IF EXISTS document_reading_parts;
ALTER TABLE document_readings DROP COLUMN IF EXISTS page_count;

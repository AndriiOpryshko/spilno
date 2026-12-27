-- Staged as docs/features/board-protocol/migrations/20261227120001_create_document_card_revisions.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_document_card_revisions`; never hand-type the number.
-- Owner: governance. Origin: AC-47..AC-51; board-protocol ADR-0019.
-- The card of one document version, append-only: every save and every confirmation is a new full row.

-- +goose Up
CREATE TABLE IF NOT EXISTS document_card_revisions (
    id                            UUID          PRIMARY KEY,
    association_id                UUID          NOT NULL,
    document_id                   UUID          NOT NULL REFERENCES case_documents (id),
    revision                      INTEGER       NOT NULL,
    kind                          VARCHAR(16),
    number                        VARCHAR(100),
    document_date                 DATE,
    counterparty                  VARCHAR(200),
    subject                       VARCHAR(500),
    due_text                      VARCHAR(200),
    description                   VARCHAR(2000),
    net_kopiyky                   BIGINT,
    vat_kopiyky                   BIGINT,
    total_kopiyky                 BIGINT,
    currency                      VARCHAR(3)    NOT NULL,
    net_confirmed_by_member_id    UUID          REFERENCES board_members (id),
    net_confirmed_at              TIMESTAMPTZ,
    vat_confirmed_by_member_id    UUID          REFERENCES board_members (id),
    vat_confirmed_at              TIMESTAMPTZ,
    total_confirmed_by_member_id  UUID          REFERENCES board_members (id),
    total_confirmed_at            TIMESTAMPTZ,
    amounts_state                 VARCHAR(16)   NOT NULL,
    created_by_member_id          UUID          NOT NULL REFERENCES board_members (id),
    created_at                    TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT uq_document_card_revisions_document_revision UNIQUE (document_id, revision)
);

CREATE INDEX IF NOT EXISTS idx_document_card_revisions_created_by ON document_card_revisions (created_by_member_id);
CREATE INDEX IF NOT EXISTS idx_document_card_revisions_net_confirmed_by
    ON document_card_revisions (net_confirmed_by_member_id);
CREATE INDEX IF NOT EXISTS idx_document_card_revisions_vat_confirmed_by
    ON document_card_revisions (vat_confirmed_by_member_id);
CREATE INDEX IF NOT EXISTS idx_document_card_revisions_total_confirmed_by
    ON document_card_revisions (total_confirmed_by_member_id);

ALTER TABLE document_card_revisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_card_revisions FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON document_card_revisions
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- Append-only; DELETE stays for a deleted справа (AC-43).
REVOKE UPDATE ON document_card_revisions FROM spilno_app;

-- +goose Down
DROP TABLE IF EXISTS document_card_revisions;

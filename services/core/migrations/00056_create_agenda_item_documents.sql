-- Staged as docs/features/board-protocol/migrations/20261227130000_create_agenda_item_documents.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_agenda_item_documents`; never hand-type the number.
-- Owner: governance. Origin: AC-58, AC-63; board-protocol ADR-0020.
-- The documents an agenda item rests on. document_id is the version that was picked; reads follow the chain to the
-- newest one. Rows are only added and removed.

-- +goose Up
CREATE TABLE IF NOT EXISTS agenda_item_documents (
    id                    UUID         PRIMARY KEY,
    association_id        UUID         NOT NULL,
    agenda_item_id        UUID         NOT NULL REFERENCES agenda_items (id),
    document_id           UUID         NOT NULL REFERENCES case_documents (id),
    created_by_member_id  UUID         NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_agenda_item_documents_item_document UNIQUE (agenda_item_id, document_id)
);

CREATE INDEX IF NOT EXISTS idx_agenda_item_documents_document_id ON agenda_item_documents (document_id);
CREATE INDEX IF NOT EXISTS idx_agenda_item_documents_created_by ON agenda_item_documents (created_by_member_id);

ALTER TABLE agenda_item_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE agenda_item_documents FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON agenda_item_documents
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

REVOKE UPDATE ON agenda_item_documents FROM spilno_app;

-- +goose Down
DROP TABLE IF EXISTS agenda_item_documents;

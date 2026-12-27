-- Staged as docs/features/board-protocol/migrations/20261228100000_create_decision_templates.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_decision_templates`; never hand-type the number.
-- Owner: governance. Origin: AC-90, AC-91; board-protocol ADR-0023.
-- Saved context for proposing the texts of an item. Areas are in hundredths of a square metre, both or none (checked in app).

-- +goose Up
CREATE TABLE IF NOT EXISTS decision_templates (
    id                    UUID          PRIMARY KEY,
    association_id        UUID          NOT NULL,
    revision              INTEGER       NOT NULL,
    name                  VARCHAR(100)  NOT NULL,
    context               VARCHAR(2000) NOT NULL,
    share_part            BIGINT,
    share_whole           BIGINT,
    basis_document_id     UUID          REFERENCES case_documents (id),
    changed_by_member_id  UUID          NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_decision_templates_association ON decision_templates (association_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_decision_templates_basis_document ON decision_templates (basis_document_id);
CREATE INDEX IF NOT EXISTS idx_decision_templates_changed_by ON decision_templates (changed_by_member_id);

ALTER TABLE decision_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE decision_templates FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON decision_templates
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS decision_templates;

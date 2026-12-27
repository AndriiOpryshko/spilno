-- Staged as docs/features/board-protocol/migrations/20261228100001_create_decision_proposals.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_decision_proposals`; never hand-type the number.
-- Owner: governance. Origin: AC-26, AC-84..AC-94; board-protocol ADR-0023.
-- One request to a model for the texts of an item: what it proposed, never what the protocol holds.
-- Inserted as 'started' before the model is asked, updated with the outcome and once more when rejected.

-- +goose Up
CREATE TABLE IF NOT EXISTS decision_proposals (
    id                    UUID          PRIMARY KEY,
    association_id        UUID          NOT NULL,
    agenda_item_id        UUID          NOT NULL REFERENCES agenda_items (id),
    template_id           UUID          REFERENCES decision_templates (id) ON DELETE SET NULL,
    state                 VARCHAR(16)   NOT NULL,
    model                 VARCHAR(100)  NOT NULL,
    questions             JSONB,
    clarifications        JSONB,
    person_input          JSONB,
    error_class           VARCHAR(32),
    input_tokens          INTEGER,
    output_tokens         INTEGER,
    duration_ms           INTEGER,
    finished_at           TIMESTAMPTZ,
    rejected_at           TIMESTAMPTZ,
    created_by_member_id  UUID          NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_decision_proposals_item_created
    ON decision_proposals (agenda_item_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_decision_proposals_association_created
    ON decision_proposals (association_id, created_at);
CREATE INDEX IF NOT EXISTS idx_decision_proposals_template ON decision_proposals (template_id);
CREATE INDEX IF NOT EXISTS idx_decision_proposals_created_by ON decision_proposals (created_by_member_id);

ALTER TABLE decision_proposals ENABLE ROW LEVEL SECURITY;
ALTER TABLE decision_proposals FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON decision_proposals
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS decision_proposals;

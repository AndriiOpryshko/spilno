-- Staged as docs/features/board-protocol/migrations/20261230100005_create_signed_copy_checks.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_signed_copy_checks`; never hand-type the number.
-- Owner: governance. Origin: AC-142..AC-144; board-protocol ADR-0026.
-- One request to a model to check a signed scan: only that it was made and what it cost, never what it read.
-- Counted in the shared limit with document_readings and decision_proposals (AC-92).

-- +goose Up
CREATE TABLE IF NOT EXISTS signed_copy_checks (
    id                    UUID          PRIMARY KEY,
    association_id        UUID          NOT NULL,
    protocol_id           UUID          NOT NULL REFERENCES protocols (id),
    model                 VARCHAR(100)  NOT NULL,
    error_class           VARCHAR(32),
    input_tokens          INTEGER,
    output_tokens         INTEGER,
    duration_ms           INTEGER,
    finished_at           TIMESTAMPTZ,
    created_by_member_id  UUID          NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_signed_copy_checks_association_created
    ON signed_copy_checks (association_id, created_at);
CREATE INDEX IF NOT EXISTS idx_signed_copy_checks_protocol ON signed_copy_checks (protocol_id);
CREATE INDEX IF NOT EXISTS idx_signed_copy_checks_created_by ON signed_copy_checks (created_by_member_id);

ALTER TABLE signed_copy_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE signed_copy_checks FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON signed_copy_checks
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS signed_copy_checks;

-- Staged as docs/features/board-protocol/migrations/20261228120002_create_sample_compositions.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_sample_compositions`; never hand-type the number.
-- Owner: governance. Origin: AC-125; board-protocol ADR-0025.
-- Counts requests to the model; holds no text.

-- +goose Up
CREATE TABLE IF NOT EXISTS sample_compositions (
    id                    UUID          PRIMARY KEY,
    association_id        UUID          NOT NULL,
    state                 VARCHAR(16)   NOT NULL,
    model                 VARCHAR(100)  NOT NULL,
    error_class           VARCHAR(32),
    input_tokens          INTEGER,
    output_tokens         INTEGER,
    duration_ms           INTEGER,
    finished_at           TIMESTAMPTZ,
    created_by_member_id  UUID          NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sample_compositions_association_created ON sample_compositions (association_id, created_at);
CREATE INDEX IF NOT EXISTS idx_sample_compositions_created_by ON sample_compositions (created_by_member_id);

ALTER TABLE sample_compositions ENABLE ROW LEVEL SECURITY;
ALTER TABLE sample_compositions FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON sample_compositions
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- +goose Down
DROP TABLE IF EXISTS sample_compositions;

-- Staged as docs/features/board-protocol/migrations/20261228120000_create_protocol_layouts.up.sql / .down.sql.
-- Promoted with `mise run migrate:new create_protocol_layouts`; never hand-type the number.
-- Owner: governance. Origin: AC-127, AC-129; board-protocol ADR-0025.

-- +goose Up
CREATE TABLE IF NOT EXISTS protocol_layouts (
    id                    UUID           PRIMARY KEY,
    association_id        UUID           NOT NULL,
    revision              INTEGER        NOT NULL,
    name                  VARCHAR(100)   NOT NULL,
    body                  VARCHAR(10000) NOT NULL,
    is_default            BOOLEAN        NOT NULL,
    example_file_id       UUID           REFERENCES files (id),
    changed_by_member_id  UUID           NOT NULL REFERENCES board_members (id),
    created_at            TIMESTAMPTZ    NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_protocol_layouts_association ON protocol_layouts (association_id, created_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_protocol_layouts_default ON protocol_layouts (association_id) WHERE is_default;
CREATE INDEX IF NOT EXISTS idx_protocol_layouts_changed_by ON protocol_layouts (changed_by_member_id);
CREATE INDEX IF NOT EXISTS idx_protocol_layouts_example_file ON protocol_layouts (example_file_id);

ALTER TABLE protocol_layouts ENABLE ROW LEVEL SECURITY;
ALTER TABLE protocol_layouts FORCE ROW LEVEL SECURITY;

CREATE POLICY association_isolation ON protocol_layouts
    USING (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid)
    WITH CHECK (association_id = NULLIF(current_setting('app.association_id', true), '')::uuid);

-- NULL follows the default layout.
ALTER TABLE protocols ADD COLUMN IF NOT EXISTS layout_id UUID REFERENCES protocol_layouts (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE protocols DROP COLUMN IF EXISTS layout_id;
DROP TABLE IF EXISTS protocol_layouts;

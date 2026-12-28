-- Staged as docs/features/board-protocol/migrations/20261228120003_add_decision_template_texts.up.sql / .down.sql.
-- Promoted with `mise run migrate:new add_decision_template_texts`; never hand-type the number.
-- Owner: governance. Origin: AC-122, AC-131, AC-134; board-protocol ADR-0025.

-- +goose Up
ALTER TABLE decision_templates
    ADD COLUMN IF NOT EXISTS report   VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS motion   VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS decision VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS example_file_id UUID REFERENCES files (id);

ALTER TABLE agenda_items ADD COLUMN IF NOT EXISTS template_id UUID REFERENCES decision_templates (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE agenda_items DROP COLUMN IF EXISTS template_id;
ALTER TABLE decision_templates
    DROP COLUMN IF EXISTS example_file_id,
    DROP COLUMN IF EXISTS report,
    DROP COLUMN IF EXISTS motion,
    DROP COLUMN IF EXISTS decision;

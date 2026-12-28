-- Owner: governance. Origin: AC-122, AC-131, AC-134; board-protocol ADR-0025.
ALTER TABLE decision_templates
    ADD COLUMN IF NOT EXISTS report   VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS motion   VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS decision VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS example_file_id UUID REFERENCES files (id);

ALTER TABLE agenda_items ADD COLUMN IF NOT EXISTS template_id UUID REFERENCES decision_templates (id) ON DELETE SET NULL;

ALTER TABLE agenda_items DROP COLUMN IF EXISTS template_id;
ALTER TABLE decision_templates
    DROP COLUMN IF EXISTS example_file_id,
    DROP COLUMN IF EXISTS report,
    DROP COLUMN IF EXISTS motion,
    DROP COLUMN IF EXISTS decision;

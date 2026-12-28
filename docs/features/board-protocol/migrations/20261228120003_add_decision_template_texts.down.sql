ALTER TABLE decision_templates
    DROP COLUMN IF EXISTS report,
    DROP COLUMN IF EXISTS motion,
    DROP COLUMN IF EXISTS decision;

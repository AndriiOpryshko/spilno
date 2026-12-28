-- Owner: governance. Origin: AC-122, AC-131; board-protocol ADR-0025.
ALTER TABLE decision_templates
    ADD COLUMN IF NOT EXISTS report   VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS motion   VARCHAR(5000),
    ADD COLUMN IF NOT EXISTS decision VARCHAR(5000);

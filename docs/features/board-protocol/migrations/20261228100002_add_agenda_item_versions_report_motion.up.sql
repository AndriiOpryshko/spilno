-- Owner: governance. Origin: AC-84, AC-95; board-protocol ADR-0023.
-- «Розгляд» and «запропонував» beside the decision text, and the proposal a wording was started from. No backfill:
-- NULL reads as an empty text.
ALTER TABLE agenda_item_versions ADD COLUMN IF NOT EXISTS report_fragments JSONB;
ALTER TABLE agenda_item_versions ADD COLUMN IF NOT EXISTS motion_fragments JSONB;
ALTER TABLE agenda_item_versions ADD COLUMN IF NOT EXISTS proposal_id UUID REFERENCES decision_proposals (id);

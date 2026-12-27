-- Fails while such a revision exists (created_by_member_id IS NULL): going back must not lose settings silently.
ALTER TABLE association_settings ALTER COLUMN created_by_member_id SET NOT NULL;

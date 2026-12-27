-- Fails while a library document exists (case_id IS NULL): going back must not lose documents silently.
ALTER TABLE case_documents ALTER COLUMN case_id SET NOT NULL;

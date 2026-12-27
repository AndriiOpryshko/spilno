-- Owner: governance. Origin: AC-45, AC-46; board-protocol ADR-0019.
-- A document uploaded to the library belongs to no справа. Existing rows keep theirs.
ALTER TABLE case_documents ALTER COLUMN case_id DROP NOT NULL;

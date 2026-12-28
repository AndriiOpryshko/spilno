-- A preview is kept, so its file stays referenced: it becomes void (it was never signable) with number 0, which no
-- protocol can have. FORCE is lifted so that an owner that does not bypass RLS sees the rows; same transaction.
ALTER TABLE print_copies NO FORCE ROW LEVEL SECURITY;
UPDATE print_copies SET number = 0, voided_at = COALESCE(voided_at, now()) WHERE number IS NULL;
ALTER TABLE print_copies FORCE ROW LEVEL SECURITY;
ALTER TABLE print_copies ALTER COLUMN number SET NOT NULL;

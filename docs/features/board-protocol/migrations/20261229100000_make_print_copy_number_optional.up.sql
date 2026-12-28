-- Owner: governance. Origin: AC-102, ADR-0024.
-- The PDF the board votes on has no number: NULL is what a preview is.
ALTER TABLE print_copies ALTER COLUMN number DROP NOT NULL;

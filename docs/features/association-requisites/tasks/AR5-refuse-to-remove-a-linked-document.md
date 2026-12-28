---
id: AR5
title: "Refuse to delete or split a document the fund links"
layer: infra
ao_layer: sqlc
context: governance
deps: [AR1]
acs: [AC-10, AC-13]
adrs: ["0009"]
errors: [governance.document_in_use, governance.case_in_use]
files_hint: ["services/core/internal/governance/adapters/postgres/documents.go", "services/core/internal/governance/adapters/postgres/cases.go", "services/core/internal/governance/adapters/postgres/queries/documents.sql", "services/core/internal/governance/adapters/postgres/queries/cases.sql", "services/core/internal/governance/module.go"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["f539f36", "1c2f434", "1102e4e"]
---

# AR5 - Refuse to delete or split a document the fund links

## Why

No foreign key crosses the contexts, so the library asks before it removes. Satisfies AC-10, AC-13 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `HoldDocument` locks a version until the transaction ends; `WithDocumentLinks` wires the question to finance.
- Deleting a справа removes only the documents whose links were checked.

Commits: `f539f36`, `1c2f434`, `1102e4e`.

## Definition of Done

- [x] Delete, split, справа, a document added meanwhile and a link being written: `TestLinkedDocumentIsNeitherDeletedNorSplit`.
- [x] `TestHoldDocumentIsScopedToItsAssociation`.

## Notes

Review: a document added and linked while its справа was being deleted went with it; fixed in 1c2f434.

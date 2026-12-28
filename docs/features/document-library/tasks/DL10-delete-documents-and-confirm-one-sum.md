---
id: DL10
title: "Delete a document and confirm the sums with one press"
layer: app
ao_layer: app
context: governance
deps: [DL7]
acs: [AC-06, AC-09, AC-10, AC-17, AC-18, AC-19]
adrs: ["0019"]
errors: [governance.document_in_use]
files_hint: [services/core/internal/governance/app/documents.go, services/core/internal/governance/adapters/postgres/documents.go, services/core/internal/governance/adapters/postgres/queries/documents.sql, services/core/internal/governance/documents_delete_test.go, apps/web/src/features/governance/documents/amounts.tsx, apps/web/src/features/governance/documents/delete-document.tsx]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #97"]
updated_at: "2026-12-28"
---

# DL10 - Delete a document and confirm the sums with one press

> Written after the feature shipped, from PR #97 and its commits: `4e61e97`, `654abf2`, `f8bbe17`.

## Why

Serves AC-06, AC-09, AC-10, AC-17, AC-18, AC-19 of the [PRD](../PRD.md); SAD §6 Flows 2 and 3 ([sad](../sad.md)); [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md).

## What

Shipped in PR #97 after the owner tried the page: one sum with «У сумі є ПДВ 20%», `all` in the confirmation, `deleteDocument` with every version. `654abf2` logs the storage ids when the outcome of a deletion is unknown. A справа upload refuses a replaced version since `f8bbe17`. The screens build on DL8. The guard for the фонд came with PR #106, the history of deleted documents with PR #112.

## Definition of Done

- [x] Every version goes, files to the trash: `TestDeleteDocument`, `TestDeleteDocumentWithABranch`
- [x] Refused while in use, also in a race: `TestDeleteDocumentRefusesADocumentInUse`, `TestConcurrentDeleteAndLink`
- [x] One press confirms all: `TestConfirmAllDocumentAmounts`
- [x] A справа upload over a replaced version: `TestAddCaseDocumentRefusesAVersionOfAReplacedOne`
- [x] Held by the фонд: `TestLinkedDocumentIsNeitherDeletedNorSplit`
- [ ] Deletion from the list in the e2e (component test only)

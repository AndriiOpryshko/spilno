---
id: PP8
title: "Show the sum of the card at once, delete documents, confirm in one press"
layer: ui
ao_layer: web
context: governance
deps: [PP3, PP6]
acs: [AC-10, AC-11, AC-12, AC-19]
adrs: ["0019", "0020"]
errors: [governance.document_in_use]
files_hint: [services/core/internal/governance/domain/decision_text.go, services/core/internal/governance/app/documents.go, services/core/internal/governance/documents_delete_test.go, apps/web/src/features/governance/documents/amounts.tsx, apps/web/src/features/governance/documents/delete-document.tsx, apps/web/src/features/governance/protocols/sum-dialog.tsx]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP8 - Show the sum of the card at once, delete documents, confirm in one press

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `4e61e97` (+1103 -476 lines)

## Why

The owner tried the page and did not understand a text that kept the last confirmed sum (ADR-0020, amended). [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md) · [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md)

## What

One commit over core and web, because the three share the contract: the text shows the current card, an unconfirmed sum blocks the PDF; `deleteDocument`; one sum with 20% ПДВ and one «Підтвердити» (`all`). The library side is described in [document-library](../../document-library/PRD.md).

## Definition of Done

- [x] `TestAConfirmedSumFollowsIntoEveryDraft`: two drafts show the new sum, no revision changes.
- [x] `TestDeleteDocumentRefusesADocumentInUse`, `TestConcurrentDeleteAndLink`.
- [x] `TestConfirmAllDocumentAmounts`.
- [x] `documents.test.tsx`: «is off with the dates on a document that protocols use, in the library too».
- [ ] T46 left its line «Amendments of 2026-12-27: … each have a test that fails without the change» unticked; that the tests failed first is not proven by a source.

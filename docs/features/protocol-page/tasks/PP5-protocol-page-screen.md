---
id: PP5
title: "Show and edit a protocol on one page"
layer: ui
ao_layer: web
context: governance
deps: [PP3]
acs: [AC-04, AC-05, AC-07, AC-08, AC-09, AC-13, AC-14, AC-18]
adrs: ["0020"]
errors: [governance.draft_revision_conflict, governance.document_in_text, governance.protocol_locked, governance.transition_not_allowed]
files_hint: [apps/web/src/features/governance/protocols/protocol-page.tsx, apps/web/src/features/governance/protocols/agenda-item.tsx, apps/web/src/features/governance/protocols/item-documents.tsx, apps/web/src/features/governance/protocols/meeting-dialog.tsx, apps/web/src/features/governance/readiness-card.tsx]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP5 - Show and edit a protocol on one page

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `45c336f`, `21ac625` (+1876 -1801 lines)

## Why

Everything about one meeting is seen and changed in one place, and typed text is never lost. [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md)

## What

Date and головуючий, items as one form each, documents of an item, «Ваш опис», «Перед PDF» beside them. A refused save keeps what was typed; somebody else's wording is not written over without a question.

## Definition of Done

- [x] `protocol-page.test.tsx`: «keeps what was typed when somebody else changed the protocol, and saves at the next try».
- [x] `protocol-page.test.tsx`: «lets go of an item the person deletes themselves, with what they typed in it» (`21ac625`).
- [x] `protocol-page.test.tsx`: «asks before leaving with unsaved text».
- [x] Stories `EmptyDraft`, `FilledDraft`, `Signed`, `Picker`, `LoadError`.

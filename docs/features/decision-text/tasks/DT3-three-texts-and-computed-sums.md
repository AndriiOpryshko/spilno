---
id: DT3
title: "Store three texts of an item and sums computed from cards"
layer: domain
ao_layer: domain
context: governance
deps: [DT1]
acs: [AC-04, AC-05, AC-18]
adrs: ["0011", "0020", "0023"]
errors: [governance.document_in_text]
files_hint: [services/core/internal/governance/domain/computed.go, services/core/internal/governance/domain/decision_text.go, services/core/internal/governance/domain/readiness.go, services/core/internal/governance/app/protocol_page.go, services/core/internal/governance/domain/testdata/computed_sums.json]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, 0368403]
updated_at: "2026-12-28"
---

# DT3 - Store three texts of an item and sums computed from cards

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-04, AC-05, AC-18 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0011](../../board-protocol/adr/0011-store-decision-text-as-fragments-with-slot-placeholders.md), [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md), [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
«Розгляд» and «Запропонував» beside «Вирішили»; two new fragments, a computed sum and a share. «Перед PDF», changed sums, unlinking and splitting look at all three texts.

Commits: `0368403`.

## Definition of Done
- [x] One rounding, half up - `TestComputeSum` over `testdata/computed_sums.json`, shared with the web.
- [x] An earlier text reads as «Вирішили» - `TestThreeTexts`.
- [x] A used document cannot be unlinked or split - `TestADocumentOfAnyTextStays`.
- [x] Only an empty «Вирішили» blocks - `TestBeforePDFOfThreeTexts`.

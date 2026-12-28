---
id: PD4
title: "Lay out a protocol as a PDF"
layer: infra
context: governance
deps: [PD3]
acs: [AC-01, AC-06]
errors: []
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD4 - Lay out a protocol as a PDF

**Why.** The board reads and signs paper; the layout must be testable without Google. [ADR-0013](../../board-protocol/adr/0013-render-signing-copies-from-google-docs-templates.md), [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** fpdf with Liberation Serif built in, used only in this package (depguard `fpdf-in-adapter`): heading, agenda, items, blank places, signature lines, page numbers, the mark of a preview.

**Files.** `services/core/internal/governance/adapters/pdf/printer.go`, `services/core/internal/governance/adapters/pdf/layout.go`, `services/core/internal/governance/adapters/pdf/text.go`, `services/core/internal/governance/ports/printer.go`, `services/core/.golangci.yml`

**Commits.** `ba6c2b4`, `1e439e4` (PR #109)

## Definition of Done

- [x] Every part in order, empty ones left out: `TestLayoutHoldsEveryPartInOrder`, `TestEmptyPartsAreLeftOut`
- [x] No number on a preview, only the number in the title: `TestPreviewHasNoNumberAndSaysSoOnEveryPage`, `TestTitleHoldsOnlyTheNumber`
- [x] Long content: `TestLongTextAndBigBoardRunOverPages`, `TestNoHeadingEndsAPage`, `TestLongWordsStayInside`
- [x] Typed text stays literal: `TestTypedTextPrintsLiterally`

## Notes

Not one of the layers of the checker's catalogue, so it warns that `ao_layer` is missing.

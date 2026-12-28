---
id: DR2
title: "Check what a model says like a hand-typed card"
layer: domain
ao_layer: domain
context: governance
deps: []
acs: [AC-05, AC-10, AC-11, AC-12]
adrs: ["0021", "0022"]
errors: [governance.document_not_splittable]
files_hint: [services/core/internal/governance/domain/document_reading.go, services/core/internal/governance/domain/document_card.go, services/core/internal/governance/domain/errors.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR2 - Check what a model says like a hand-typed card

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The answer is untrusted text. A sum is either read without guessing or not read. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0022](../../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md).

## What

`ParsePrintedAmount`, `PrintedDocument.Proposal`, `PartsOf`, `PlaceParts`, `CheckPageRanges`, `ProposedFor`, and the problem codes with their registry rows.

**Commits:** cb34b27, 4e9de0a, 509d685, 1d4aa23

## Definition of Done

- [x] Printed sums, separators and refusals: `TestParsePrintedAmount`
- [x] A value a card would not accept is dropped: `TestProposal`
- [x] A gap, a page outside the file and shared pages: `TestCheckPageRanges`
- [x] A document found but not read keeps its pages: `TestPartsOfAnUnreadDocument` (review finding, 1d4aa23)

## Verification

`(cd services/core && go test ./internal/governance/domain/...)` (not run while this file was written)

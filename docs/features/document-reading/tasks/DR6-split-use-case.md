---
id: DR6
title: "Split a file into separate documents"
layer: app
ao_layer: app
context: governance
deps: [DR1, DR2, DR4, DR5]
acs: [AC-12, AC-13, AC-14, AC-15, AC-16, AC-19]
adrs: ["0022"]
errors: [governance.document_not_splittable, governance.document_card_conflict, governance.document_in_text, governance.document_in_use, governance.document_superseded, governance.document_unreadable, governance.storage_unavailable]
files_hint: [services/core/internal/governance/app/split.go, services/core/internal/governance/app/files.go, services/core/internal/governance/app/cases.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR6 - Split a file into separate documents

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The owner met a file with two documents in the first trial; one card cannot describe both, and the original has to go. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0022](../../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md).

## What

Check, cut and store the parts, then one transaction: new documents, copied readings, links of the чернетки, deletion of the original. A failure removes the new files. The review bounded the time and made a lost COMMIT log the files of the original (1d4aa23).

**Commits:** 509d685, 1d4aa23, 3cb112b

## Definition of Done

- [x] Own files, copied values unsaved, the original gone: `TestSplitDocument`
- [x] A failure at each step leaves the original whole: `TestSplitDocumentFailures`
- [x] Two splits, or a split and another writer, at once: `TestSplitTwiceAtOnce`, `TestSplitAgainstWritersAtOnce`
- [x] Every refusal stores nothing: `TestSplitDocumentRefusals`, `TestSplitRefusesADocumentInUse`
- [ ] A split of 20 parts timed on real Google Drive

## Verification

`(cd services/core && go test ./internal/governance -run Split)` (not run while this file was written)

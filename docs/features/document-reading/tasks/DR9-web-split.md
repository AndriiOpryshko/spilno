---
id: DR9
title: "Offer the split and confirm all new documents in one window"
layer: ui
ao_layer: web
context: governance
deps: [DR7, DR8]
acs: [AC-11, AC-12, AC-13, AC-17, AC-18]
adrs: ["0022"]
errors: []
files_hint: [apps/web/src/features/governance/documents/split.tsx, apps/web/src/features/governance/documents/split-window.tsx, apps/web/src/routes/o.$associationId.documents.split.tsx, apps/web/src/features/governance/leave-guard.tsx]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR9 - Offer the split and confirm all new documents in one window

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The owner tried the first version, which linked the new documents to each other, and asked to confirm both in one window. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0022](../../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md).

## What

The list of found documents with editable pages; the window with every new card, its pages and one press over the ordinary operations of one document. The review found that leaving during a press went on confirming sums; now it asks and stops (6803159).

**Commits:** fe6301f, 2b5cedd, f740f2b, 6803159

## Definition of Done

- [x] Saves and confirms at the revision each save returned: `split-window.test.tsx`
- [x] A refusal stops no other document, the next press sends only the rest: `split-window.test.tsx`
- [x] A missing page or an impossible range blocks the split: `documents.test.tsx`
- [x] The owner tried the window and accepted it on bdf71c4 (PR #99)
- [ ] Tried with a real screen reader

## Verification

`pnpm --filter @spilno/web test` (not run while this file was written)

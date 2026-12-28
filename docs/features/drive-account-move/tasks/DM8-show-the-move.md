---
id: DM8
title: "Show the move in «Сховище» and on every page"
layer: ui
ao_layer: web
context: identity
deps: [DM7]
acs: [AC-01, AC-03, AC-04, AC-05, AC-07, AC-08, AC-09, AC-10, AC-11, AC-12]
adrs: ["0011"]
errors: []
files_hint: ["apps/web/src/features/identity/storage/storage-move.tsx", "apps/web/src/features/identity/storage/storage-line.tsx", "apps/web/src/features/identity/storage/storage-move.stories.tsx", "apps/web/src/features/governance/documents/document-upload.tsx", "apps/web/src/i18n/uk.ts", "apps/web/src/routes/o.$associationId.tsx"]
est: L
owner: "Andrii Opryshko"
status: in_progress
---

# DM8 - Show the move in «Сховище» and on every page

## Why

A person must see what moves, what is wrong and what stays behind. Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

`StorageMoveSection` (proposal, progress, problems, decision, left files), `StorageMoveBanner`, the blocked upload form, the texts of every refusal.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] `storage-move.test.tsx` covers the proposal, the progress, the decision, the end and the banner.
- [x] `storage-move.stories.tsx` has a story for each state.
- [ ] Closed in the task log; `pnpm --filter @spilno/web test:stories` and `mise run lint` are recorded green.

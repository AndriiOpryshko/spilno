---
id: CH7
title: "Show the history in the settings"
layer: ui
ao_layer: web
context: governance
deps: [CH5]
acs: [AC-01, AC-02, AC-04, AC-08, AC-11, AC-12]
adrs: ["0010"]
errors: []
files_hint: [apps/web/src/features/governance/history/change-history.tsx, apps/web/src/routes/o.$associationId.settings.tsx, apps/web/src/i18n/uk.ts, apps/web/src/features/governance/documents/delete-document.tsx, apps/web/src/features/governance/documents/split.tsx]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "fd9aa8d", "fb7e39d"]
updated_at: "2026-12-28"
---

# CH7 - Show the history in the settings

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `fd9aa8d`, `fb7e39d`.

## Why

[PRD](../PRD.md) US-01, US-03, US-05.

## What

- The tab «Історія», read again on every opening.
- `fb7e39d`, from the first review round: a failed next page keeps the list; the delete and split texts say what the history keeps.

## Definition of Done

- [x] `change-history.test.tsx`: wording, authors, paging, refusals
- [x] `self-hosted.test.tsx`: the tab exists only on a self-hosted installation
- [x] `documents.test.tsx`: the delete and split texts
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`
- [ ] A browser spec of the tab
- [ ] A failed re-read after a failed «Показати ще» hides the list; the retry shows no progress (deferred, [PRD §8](../PRD.md))

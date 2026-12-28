---
id: CH8
title: "Mark the required fields of the split and the template form"
layer: ui
context: governance
deps: []
acs: [AC-13]
adrs: ["0010"]
errors: []
files_hint: [apps/web/src/features/governance/documents/split.tsx, apps/web/src/features/governance/settings/template-form.tsx]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "3bd076e"]
updated_at: "2026-12-28"
---

# CH8 - Mark the required fields of the split and the template form

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `3bd076e`.

## Why

The owner asked for the marks in the same prompt; parent [AC-48](../../association-onboarding/PRD.md).

## What

- Page numbers of a split; name and context of a template, and both areas while the share is on.
- No mark in the card, the sums, the agenda item and the decision text: the server requires none.

## Definition of Done

- [x] `decision-templates.test.tsx` and `documents.test.tsx` count the marks
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`

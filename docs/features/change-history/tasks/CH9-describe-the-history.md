---
id: CH9
title: "Describe the history in the ADR, the parent documents and the guides"
layer: docs
ao_layer: docs
context: governance
deps: [CH6, CH7, CH8]
acs: [AC-07, AC-12]
adrs: ["0010"]
errors: []
files_hint: [docs/adr/0010-keep-the-history-of-changes-in-governance.md, docs/privacy.md, docs/self-hosting.md, docs/features/association-onboarding/]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "f7fd0f4", "64a9ceb"]
updated_at: "2026-12-28"
---

# CH9 - Describe the history in the ADR, the parent documents and the guides

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `f7fd0f4`, `64a9ceb`.

## Why

People must know what is kept about them ([privacy](../../../privacy.md)).

## What

- ADR 0010 amends «no history» of ADR 0008 and 0009; parent US-12 and AC-50..AC-59.
- `64a9ceb`, from the reviews: exceptions, copies of the database, the Drive trash and the merge order said precisely.

## Definition of Done

- [x] ADR 0010 is accepted; the parent documents name it (`f7fd0f4`)
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`
- [ ] Parent T140 is still `in_progress`, and four tests are missing from the parent test plan ([PRD §8](../PRD.md))

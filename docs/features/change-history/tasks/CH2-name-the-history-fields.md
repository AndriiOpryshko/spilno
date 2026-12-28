---
id: CH2
title: "Name the sections, actions and fields of an entry"
layer: domain
ao_layer: domain
context: governance
deps: []
acs: [AC-01]
adrs: ["0010"]
errors: []
files_hint: [services/core/internal/governance/domain/change.go]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "e632e91"]
updated_at: "2026-12-28"
---

# CH2 - Name the sections, actions and fields of an entry

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `e632e91`.

## Why

One list of field names keeps the recorder, the query and the contract in step.

## What

- `domain/change.go`: section and action codes, `ChangeFields` in the order shown.

## Definition of Done

- [x] `TestHistoryFieldsAreTheContracts`: stored keys and the contract agree
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`

---
id: CH6
title: "Record changes of the association, fund and storage; purge at start"
layer: app
ao_layer: app
context: identity
deps: [CH4]
acs: [AC-01, AC-03, AC-05, AC-07]
adrs: ["0010"]
errors: []
files_hint: [services/core/internal/identity/history.go, services/core/internal/identity/app/storage.go, services/core/internal/finance/app/funds.go, services/core/cmd/api/main.go, services/core/cmd/api/history_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "f4dd11e", "0a264fb"]
updated_at: "2026-12-28"
---

# CH6 - Record changes of the association, fund and storage; purge at start

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `f4dd11e`, `0a264fb`.

## Why

These values were overwritten in place; [SAD §5](../sad.md).

## What

- identity and finance take a function that `cmd/api` wires in `serveContexts`; the tests serve through it too.
- The row is locked before the old values are read.
- `purgeHistory` when the API starts; a failure is logged with ids only.

## Definition of Done

- [x] `TestHistoryOfTheAssociationData`, `TestHistoryOfTheRequisites`, `TestHistoryOfTheFund`, `TestHistoryOfAnOpening`
- [x] `TestHistoryOfTheStorage`: no token, key or folder in a record
- [x] `TestConcurrentRequisitesSavesChain`, `TestConcurrentFundSavesMakeOneContract`, `TestRunPurgesTheHistory`
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`

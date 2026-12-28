---
id: CH3
title: "Query the records together with the stored versions"
layer: infra
ao_layer: sqlc
context: governance
deps: [CH1, CH2]
acs: [AC-02, AC-04, AC-07, AC-09, AC-10]
adrs: ["0010"]
errors: []
files_hint: [services/core/internal/governance/adapters/postgres/queries/history.sql, services/core/internal/governance/adapters/postgres/history.go, services/core/internal/governance/ports/history.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "e632e91", "0a264fb"]
updated_at: "2026-12-28"
---

# CH3 - Query the records together with the stored versions

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `e632e91`, `0a264fb`.

## Why

The roster, settings, uploads and cards already are versions with an author ([ADR 0010](../../../adr/0010-keep-the-history-of-changes-in-governance.md)); [SAD §6](../sad.md) Flow 3.

## What

- `ListChanges`: one `UNION ALL`, newest first by cursor; also reads the rows of documents about to be deleted.
- Queries for the author, a document's name, the insert and the purge.
- `0a264fb`: an edit of one's own roster entry is shown under the name from before it (review finding).

## Definition of Done

- [x] Org filter: `TestHistoryIsOneAssociations`
- [x] `TestHistoryPagesAndKeepsThreeYears`, `TestHistoryDocumentVersionsAndCards`, `TestHistoryKeepsTheAuthorsNameOfThatDay`
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`
- [ ] An automated test of the update of an existing installation (AC-10); it was only rehearsed by hand

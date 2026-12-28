---
id: CH1
title: "Create the append-only change_records table"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-07, AC-08, AC-09]
adrs: ["0010"]
errors: []
files_hint: [services/core/migrations/00073_create_change_records.sql, services/core/internal/platform/postgres/migrate_test.go]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "e632e91", "0a264fb", "1f2f6dd"]
updated_at: "2026-12-28"
---

# CH1 - Create the append-only change_records table

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `e632e91`, `0a264fb`, `1f2f6dd`.

## Why

Settings, templates and deleted documents left no trace ([data model](../data-model.md)).

## What

- Migration `00073`: the table, its index, the isolation policy, `UPDATE` revoked.
- `0a264fb`: the policy `only_expired_deleted`, after the review asked that the database itself refuse to delete a fresh record.
- `1f2f6dd`: names that policy in the parent data model.

## Definition of Done

- [x] `TestMigrationsRoundtrip` checks the relations and the privileges
- [x] `TestHistoryRecordsAreDeletedOnlyWhenExpired`: only an expired row can go
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`

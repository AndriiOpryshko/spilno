---
id: DM2
title: "Add the tables of a move"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-01, AC-09, AC-16]
adrs: ["0011"]
errors: []
files_hint: ["services/core/migrations/00075_create_storage_moves.sql", "services/core/migrations/00076_create_file_moves.sql", "services/core/internal/platform/postgres/migrate_test.go"]
est: S
owner: "Andrii Opryshko"
status: done
---

# DM2 - Add the tables of a move

## Why

The new account and the copies need a place beside the working connection and `files`. Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

`storage_moves` (identity) with `google_connections.moved_from_account_email`; `file_moves` (governance). Both with forced row-level security. Numbers are not final.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] The new tables, indexes and column are in the lists of `migrate_test.go`.
- [x] The policy hides `file_moves` from another association: `TestMoveRowsAreInvisibleToAnotherAssociation`.
- [ ] `mise run test` is recorded green on the branch.

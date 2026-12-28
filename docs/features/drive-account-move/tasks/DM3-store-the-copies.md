---
id: DM3
title: "Store the copies, the problems and the files left behind"
layer: infra
ao_layer: sqlc
context: governance
deps: [DM2]
acs: [AC-05, AC-08, AC-09, AC-16]
adrs: ["0011"]
errors: []
files_hint: ["services/core/internal/governance/adapters/postgres/queries/file_moves.sql", "services/core/internal/governance/adapters/postgres/file_moves.go", "services/core/internal/governance/ports/file_moves.go"]
est: M
owner: "Andrii Opryshko"
status: done
---

# DM3 - Store the copies, the problems and the files left behind

## Why

The state of a move lives only in Postgres, so that a restart can go on (ADR 0011). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

The queries of `file_moves` and its repository: what is left to copy, totals, problems, the swap of ids, files left behind.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] Org filter: every query names `association_id`.
- [x] `TestMoveLeavesUnreadableFilesForAPersonToAccept` covers left files through later moves and the return to their account.
- [ ] `mise run test` is recorded green on the branch.

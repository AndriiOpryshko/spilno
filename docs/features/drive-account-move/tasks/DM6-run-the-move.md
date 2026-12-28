---
id: DM6
title: "Propose, start, cancel and finish a move, and run it in the background"
layer: app
ao_layer: app
context: identity
deps: [DM2, DM4]
acs: [AC-01, AC-02, AC-03, AC-06, AC-07, AC-08, AC-10, AC-11, AC-13]
adrs: ["0011"]
errors: [identity.storage_move_running, identity.storage_move_changed, identity.storage_move_not_found, identity.storage_account_personal]
files_hint: ["services/core/internal/identity/app/storage.go", "services/core/internal/identity/app/storage_moves.go", "services/core/internal/identity/storage_moves.go", "services/core/internal/identity/adapters/postgres/storage_moves.go", "services/core/internal/identity/adapters/postgres/queries/storage_moves.sql", "services/core/internal/identity/domain/errors.go", "services/core/internal/identity/storage_moves_test.go", "services/core/internal/identity/domain/access.go"]
est: L
owner: "Andrii Opryshko"
status: in_progress
---

# DM6 - Propose, start, cancel and finish a move, and run it in the background

## Why

A person decides, the server does the long work ([PRD §10](../PRD.md#10-rbac-and-state-machine)). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

The consent that proposes instead of refusing, the three actions, the switch, the history entries, `HoldStorage` and `RunStorageMoves` with its growing pauses.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] The code is in the listed files; `identity.storage_has_files` is removed from `domain/errors.go`.
- [x] The old refusal test is replaced: `TestStorageConnectionKeepsAnotherAccountAsAProposalWhileFilesExist`.
- [x] Start, switch, history, cancel, decision and reconnect have tests in `identity/storage_moves_test.go`.
- [ ] Closed in the task log; `mise run test` is recorded green.

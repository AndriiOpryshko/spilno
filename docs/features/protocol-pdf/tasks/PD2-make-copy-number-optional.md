---
id: PD2
title: "Let a print copy have no number"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-01]
errors: []
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD2 - Let a print copy have no number

**Why.** A проєкт протоколу has no number. [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** `print_copies.number` loses NOT NULL. The Down turns a preview into a void copy with number 0.

**Files.** `services/core/migrations/00074_make_print_copy_number_optional.sql`, `services/core/internal/platform/postgres/preview_migration_test.go`

**Commits.** `e0992a6`, `017ce49` (PR #109)

## Definition of Done

- [x] Down and Up with a preview in the table: `TestPrintCopyNumberMigrationKeepsPreviews`
- [x] Rehearsed on two copies of a real installation's database, data unchanged (PR #109, Checks)

## Notes

Written as `00072`, renamed to `00074` after the merge of PR #112. `00072` is unused on `main`.

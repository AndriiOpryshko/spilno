---
id: PS4
title: "Promote the six staged migrations"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-09, AC-11, AC-12, AC-13, AC-16]
adrs: ["0025"]
errors: []
files_hint: [services/core/migrations/]
est: S
owner: "Andrii Opryshko"
status: todo
state: in progress
---

# PS4 - Promote the six staged migrations

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Staged as `20261228120000` to `20261228120005`; the live numbers are not final. See [data-model](../data-model.md).

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Staged files run up and down over the empty live schema (PR #113)
- [ ] Run over a copy of a database with templates, чернетки and rounds
- [ ] `mise run gen` clean, `migrate_test.go` extended

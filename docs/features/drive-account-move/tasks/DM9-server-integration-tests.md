---
id: DM9
title: "Prove the whole move against a fake Google with two accounts"
layer: tests
ao_layer: e2e
context: identity
deps: [DM8]
acs: [AC-01, AC-06, AC-07, AC-12, AC-13]
adrs: ["0011"]
errors: []
files_hint: ["services/core/cmd/api/", "services/core/internal/identity/storage_test.go"]
est: M
owner: "Andrii Opryshko"
status: todo
---

# DM9 - Prove the whole move against a fake Google with two accounts

## Why

The parent test plan asks for these levels; the snapshot has the `identity` ones, not the one in `cmd/api` ([test plan](../test-plan.md)). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

The path through the real Drive adapter between two accounts of a fake Google in `cmd/api`, and the gaps of the test plan: a retry by itself, a restart, the адміністратор off the board, a move of a вимкнене ОСББ.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [ ] Every gap of the test plan has a test.
- [ ] `mise run lint`, `mise run test` and `mise run e2e` are green.

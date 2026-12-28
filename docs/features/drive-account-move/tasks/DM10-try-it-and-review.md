---
id: DM10
title: "Prepare the stand and the guide, and let the owner try real accounts"
layer: docs
ao_layer: docs
context: identity
deps: [DM1, DM9]
acs: [AC-07, AC-15]
adrs: ["0011"]
errors: []
files_hint: ["docs/self-hosting.md"]
est: M
owner: "Andrii Opryshko"
status: todo
---

# DM10 - Prepare the stand and the guide, and let the owner try real accounts

## Why

The owner said the trial on real Google accounts is theirs to make (2026-12-28). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

A local stand with a fake Google (started, open in the task log), a detailed guide for the trial, then the independent review and the draft PR.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [ ] The owner tried a move on two real accounts and said the result.
- [ ] The review is done and `mise run lint`, `mise run test`, `mise run e2e` are green in the PR.

---
id: PS1
title: "Specify samples, layouts and the preview in the parent documents"
layer: docs
ao_layer: docs
context: governance
deps: []
acs: []
adrs: ["0025"]
errors: []
files_hint: [docs/features/board-protocol/, docs/privacy.md]
est: L
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS1 - Specify samples, layouts and the preview in the parent documents

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Commits `518817a` and `dbefb4c`: PRD US-20 and AC-119–AC-135, ADR-0025, T51, data model with six staged migrations, contract delta, test plan, privacy page.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Both commits are on the branch and the draft PR #113 is open
- [x] The owner answered «ок» to the documents, with the rule for scans (task-lead log, `answers.md`)
- [x] `spectral lint` of the delta: 0 errors (PR #113)

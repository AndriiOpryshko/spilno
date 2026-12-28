---
id: PS8
title: "Show and insert tables in the editor"
layer: ui
ao_layer: web
context: governance
deps: [PS7]
acs: [AC-17]
adrs: ["0025"]
errors: []
files_hint: [apps/web/src/features/governance/protocols/decision-text.tsx]
est: S
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS8 - Show and insert tables in the editor

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 3b. The same cells as in the PDF, and a button that inserts a table.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] The same table of cases as in Go [`tables.test.ts` reads `domain/testdata/tables.json`]
- [ ] `mise run test` green

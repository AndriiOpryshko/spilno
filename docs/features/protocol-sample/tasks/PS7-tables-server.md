---
id: PS7
title: "Print tables typed in a text"
layer: ports
ao_layer: http
context: governance
deps: [PS5]
acs: [AC-17]
adrs: ["0025"]
errors: []
files_hint: [services/core/internal/governance/adapters/pdf/printer.go, services/core/internal/governance/adapters/gemini/writer_prompt.go]
est: M
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS7 - Print tables typed in a text

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 3a. Neighbouring `|` lines become a table; the instruction of the model allows them.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Eight and nine columns, a page break, a lone «|» and «|» in a value are tested [`TestSplitTables`, `TestNineColumnsAreLines`, `TestLongTableRepeatsItsHeadingAndLosesNothing`, `TestValueInACell`]
- [ ] `mise run test` green

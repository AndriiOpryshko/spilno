---
id: PG9
title: "Specify the page in the parent documents"
layer: docs
ao_layer: docs
context: governance
deps: ["PG1", "PG2", "PG3", "PG4", "PG5", "PG6", "PG7"]
acs: ["AC-01", "AC-12"]
adrs: ["board-protocol 0007", "board-protocol 0017"]
errors: []
files_hint: ["docs/features/board-protocol/", "docs/features/association-onboarding/PRD.md", "docs/design/stage1-screens-spec.md", "docs/privacy.md"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG9 - Specify the page in the parent documents

> Written after the feature shipped, from PR #110 and its code. Commits: `26f863c`, `edd40c4`, `a0dae17`.

## Why

US-19 and AC-107 to AC-114 are the running record ([board-protocol PRD](../../board-protocol/PRD.md)).

## What

- PRD, CONTEXT, sad, contract, data-model, test plan and T50 of board-protocol; notes in T29, T30, T31, T43 and ADR-0007, ADR-0017.
- The AC-26 note in association-onboarding, the screens spec, the line on the web server log in `docs/privacy.md`.

## Definition of Done

- [x] Commits `26f863c`, `edd40c4`, `a0dae17`
- [x] `mise run lint` at `a0dae17` (PR #110)

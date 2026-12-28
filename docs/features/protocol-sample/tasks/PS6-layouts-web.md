---
id: PS6
title: "Edit layouts and pick one for a чернетка"
layer: ui
ao_layer: web
context: governance
deps: [PS3, PS5]
acs: [AC-05, AC-09, AC-10, AC-11]
adrs: ["0025"]
errors: []
files_hint: [apps/web/src/features/governance/settings/, apps/web/src/features/governance/protocols/protocol-page.tsx, apps/web/src/i18n/uk.ts]
est: M
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS6 - Edit layouts and pick one for a чернетка

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 2b. «Вигляд протоколу» in «Налаштування» with its result beside it; the choice on the protocol page.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Every reason of a refusal is shown at once and what was typed stays [`protocol-layouts.test.tsx` «names every reason of a refusal and keeps what was typed»]
- [ ] Stories pass the a11y check
- [ ] `mise run test` green

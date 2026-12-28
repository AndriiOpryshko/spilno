---
id: PS10
title: "Turn «Шаблони рішень» into «Зразки»"
layer: ui
ao_layer: web
context: governance
deps: [PS6, PS8, PS9]
acs: [AC-04, AC-05, AC-16, AC-18, AC-19]
adrs: ["0025"]
errors: []
files_hint: [apps/web/src/features/governance/settings/template-form.tsx, apps/web/src/features/governance/settings/decision-templates.tsx, apps/web/src/features/governance/protocols/ask-proposal.tsx, apps/web/src/features/governance/protocols/proposal.tsx]
est: M
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS10 - Turn «Шаблони рішень» into «Зразки»

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 4b. Three fields with variables inside a whole protocol; facts from the sample highlighted; several samples picked at once.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] A fact from the sample is highlighted in a proposal [`proposal.test.tsx` «highlights a fact taken from the sample and says «зі зразка»»]
- [ ] Stories pass the a11y check
- [ ] `mise run test` green

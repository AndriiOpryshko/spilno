---
id: PS12
title: "Make samples from an example in one dialog"
layer: ui
ao_layer: web
context: governance
deps: [PS10, PS11]
acs: [AC-06, AC-07, AC-08, AC-15, AC-16]
adrs: ["0025"]
errors: []
files_hint: [apps/web/src/features/governance/settings/, apps/web/src/i18n/uk.ts]
est: L
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS12 - Make samples from an example in one dialog

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 5b. File, pasted text or scan; the exact text to send; the warning for a scan; editable results; keeping the original.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] A failed upload of the original leaves the samples saved and offers to try again [`TestKeepExampleFileFails`; `from-example.test.tsx`, the case that presses `keepAgain`]
- [ ] Stories pass the a11y check
- [ ] `mise run test` green

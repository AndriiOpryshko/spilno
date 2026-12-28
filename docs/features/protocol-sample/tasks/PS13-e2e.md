---
id: PS13
title: "Prove the whole path end to end"
layer: tests
ao_layer: e2e
context: governance
deps: [PS12]
acs: [AC-01, AC-03, AC-04, AC-05, AC-06, AC-07, AC-09, AC-11, AC-12]
adrs: ["0025"]
errors: []
files_hint: [apps/web/e2e/, docs/privacy.md]
est: M
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS13 - Prove the whole path end to end

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 6: one scenario from an example to the PDF of the vote; the privacy page and the (i) texts checked against the real request; statuses of the parent documents.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] The PDF has the layout's heading and the new sum, not the old one [`us20-protocol-sample.spec.ts`]
- [ ] The privacy page matches the request (compared with the code and corrected on 2026-12-28; no test checks it)
- [ ] `mise run e2e` green

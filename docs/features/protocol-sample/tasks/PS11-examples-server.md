---
id: PS11
title: "Take an example apart and compose samples from it"
layer: ports
ao_layer: http
context: governance
deps: [PS9]
acs: [AC-06, AC-07, AC-08, AC-14, AC-15, AC-16, AC-20]
adrs: ["0025"]
errors: [governance.example_invalid, governance.file_invalid, governance.reading_limit_reached, governance.reading_unavailable, governance.reading_timeout, governance.reading_refused, governance.drive_not_connected, governance.storage_unavailable]
files_hint: [services/core/internal/governance/app/, services/core/internal/governance/domain/, services/core/internal/governance/adapters/gemini/, services/core/internal/identity/guard.go]
est: L
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS11 - Take an example apart and compose samples from it

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 5a. `.docx` read in the API without opening anything else; facts replaced; `composeSamples`, `composeSamplesFromScan`, `keepExampleFile`.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] The text sent is exactly the text shown (captured by the fake) [`TestComposeSendsExactlyTheTexts`]
- [x] A scan is not sent before its own press [`TestComposeFromScan`]
- [x] Zip bomb, too many entries, broken XML, outside link and macro are refused or ignored [`TestText`, `TestTextRefuses`, `TestTextBomb`]
- [ ] `mise run test` green

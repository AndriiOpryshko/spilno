---
id: DM1
title: "Specify the move of the files to another account"
layer: docs
ao_layer: docs
context: governance
deps: []
acs: [AC-01, AC-04, AC-09]
adrs: ["0011"]
errors: []
files_hint: ["docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md", "docs/features/association-onboarding/PRD.md", "docs/privacy.md", "docs/self-hosting.md"]
est: M
owner: "Andrii Opryshko"
status: in_progress
---

# DM1 - Specify the move of the files to another account

## Why

The old rule refused another account once a file existed; the owner reversed it (PRD §1). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

ADR 0011, US-13 with AC-60..AC-71 in the parent PRD, Flow 15 in its SAD, the data model, amendments of the older ADRs, the privacy and self-hosting pages.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] ADR 0011 and the parent criteria are written (files on the branch).
- [x] `docs/self-hosting.md` tells how to change the account.
- [ ] The parent data model, contract delta, sync report, staged migration and `docs/self-hosting.md` agree with `left_in_account_email` (PRD §8); `mise run lint` is clean.

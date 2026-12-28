---
id: DM5
title: "Hold the storage in everything that reads or stores a file"
layer: app
ao_layer: app
context: governance
deps: [DM3]
acs: [AC-04, AC-14]
adrs: ["0011"]
errors: [governance.storage_moving, governance.storage_unavailable]
files_hint: ["services/core/internal/governance/app/storage_hold.go", "services/core/internal/governance/app/documents.go", "services/core/internal/governance/app/cases.go", "services/core/internal/governance/app/split.go", "services/core/internal/governance/app/files.go", "services/core/internal/governance/app/poll.go", "services/core/internal/governance/app/final_pdf.go", "services/core/internal/governance/app/proposals.go", "services/core/internal/governance/app/readings.go", "services/core/internal/governance/domain/errors.go"]
est: M
owner: "Andrii Opryshko"
status: in_progress
---

# DM5 - Hold the storage in everything that reads or stores a file

## Why

A change of account during an upload could leave a record pointing to the wrong Drive (T114 of the parent). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

A shared lock at the start and again first in the recording transaction; uploads, splits, deletions and the five PDF actions are refused during a move. The document part is marked done in the task log, to be checked at the end; the PDF part is still open there.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] `TestMovingRefusesWhatAddsOrRemovesAFile` and `TestMoveStartedDuringAnUploadRefusesItAndRemovesTheFile` exist.
- [x] `TestMovingRefusesEveryProtocolPDF` and `TestDownloadResolvesTheStorageUnderTheLock` exist.
- [ ] The PDF part is closed in the task log and `mise run test` is green.

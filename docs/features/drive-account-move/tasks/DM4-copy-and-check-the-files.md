---
id: DM4
title: "Copy every file, check it and swap the ids"
layer: app
ao_layer: app
context: governance
deps: [DM3]
acs: [AC-06, AC-07, AC-08, AC-11, AC-15]
adrs: ["0011"]
errors: []
files_hint: ["services/core/internal/governance/app/file_moves.go", "services/core/internal/governance/adapters/gdrive/files.go", "services/core/internal/governance/adapters/gdrive/folders.go", "services/core/internal/governance/adapters/filesfake/fake.go", "services/core/internal/governance/adapters/filestest/contract.go", "services/core/internal/governance/module.go"]
est: L
owner: "Andrii Opryshko"
status: done
---

# DM4 - Copy every file, check it and swap the ids

## Why

No file may be lost, changed or doubled ([SAD §6](../sad.md#6-runtime-view) Flows 1, 2). Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

`FileMoveService`; in the Drive adapter `ReserveID`, `UploadAs`, `Locate` and the causes «access lost» and «full».

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] `TestMoveCopiesEveryFileIntoTheSameFoldersAndSwitches`, `TestMoveGoesOnAfterAFailureWithoutASecondCopy`, `TestMoveNamesWhyItStopped` exist.
- [x] Signed protocols stay the same: `TestMoveLeavesSignedProtocolsAsTheyAre`.
- [x] The causes are told apart: `TestDriveNamesTheCauseOfAnUnavailableStorage`.
- [ ] `mise run test` is recorded green on the branch.

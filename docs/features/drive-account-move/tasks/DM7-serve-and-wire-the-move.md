---
id: DM7
title: "Serve the move over HTTP and wire the runner"
layer: ports
ao_layer: http
context: identity
deps: [DM5, DM6]
acs: [AC-04, AC-05, AC-12]
adrs: ["0011"]
errors: [identity.board_only, identity.association_disabled, governance.storage_moving]
files_hint: ["services/core/api/openapi.yaml", "services/core/internal/identity/adapters/http/storage.go", "services/core/internal/identity/guard.go", "services/core/internal/governance/adapters/http/documents.go", "services/core/internal/governance/adapters/http/cases.go", "services/core/internal/governance/adapters/http/final_pdf.go", "services/core/cmd/api/main.go"]
est: M
owner: "Andrii Opryshko"
status: in_progress
---

# DM7 - Serve the move over HTTP and wire the runner

## Why

The web app needs the state and three actions; the rights are those of connecting the storage. Criteria: [PRD §5](../PRD.md#5-acceptance-criteria).

## What

`startStorageMove`, `cancelStorageMove`, `completeStorageMove`; the move and the left files in the storage status; the new 409 in governance; the runner started and stopped by `cmd/api`.

Commits: none yet; the work is uncommitted on `feat/drive-account-move`, so the files above stand for it.

## Definition of Done

- [x] The three operations are in the contract, the handler and `namedOperations`.
- [x] The refusals are tested: `TestStorageMoveRightsAndIsolation`.
- [ ] `mise run gen && git diff --exit-code` is recorded clean.

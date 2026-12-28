---
id: DL6
title: "Serve the library: upload, versions, card and confirmation"
layer: app
ao_layer: app
context: governance
deps: [DL3, DL4, DL5]
acs: [AC-01, AC-02, AC-03, AC-05, AC-06, AC-07, AC-08, AC-10, AC-12, AC-13]
adrs: ["0005", "0019"]
errors: [governance.file_invalid, governance.document_superseded, governance.document_card_conflict, governance.storage_unavailable, governance.drive_not_connected, identity.not_current_member]
files_hint: [services/core/internal/governance/app/documents.go, services/core/internal/governance/app/cases.go, services/core/internal/governance/adapters/http/documents.go, services/core/internal/governance/ports/documents.go, services/core/internal/governance/module.go, services/core/internal/governance/documents_endpoints_test.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL6 - Serve the library: upload, versions, card and confirmation

> Written after the feature shipped, from PR #95 and its commits: `e96b632`, `1fa71a0`.

## Why

Serves AC-01, AC-02, AC-03, AC-05, AC-06, AC-07, AC-08, AC-10, AC-12, AC-13 of the [PRD](../PRD.md); SAD §6 Flows 1 and 2 ([sad](../sad.md)); [ADR-0005](../../board-protocol/adr/0005-store-files-in-association-owned-google-drive-folder.md), [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md).

## What

Use cases and handlers. The file goes to Drive between two transactions, and the check for a replaced version is repeated under a row lock. Deleting a справа also deletes the cards of its documents. `1fa71a0` removed repeated helpers.

## Definition of Done

- [x] Upload and its refusals: `TestLibraryUpload`, `TestUploadRefusesAFileNameWithNUL`
- [x] Of two simultaneous writers one succeeds: `TestConcurrentCardSaves`, `TestConcurrentNewVersions`
- [x] No personal data in logs: `TestLibraryLogsNoPersonalData`
- [ ] An unreachable storage tested through the library upload (only the справа upload is, see the test plan)

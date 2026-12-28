---
id: SH6
title: "Expose the opening, the correction and the modes over the API"
layer: ports
ao_layer: http
context: identity
deps: [SH4, SH5]
acs: [AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-10, AC-13, AC-17, AC-18, AC-20, AC-21]
adrs: ["0007", "0008"]
errors: [identity.association_already_connected, identity.application_invalid, identity.not_operator, identity.self_hosted_only, identity.hosted_only, identity.board_only, identity.not_current_member, identity.association_disabled, identity.session_required, identity.storage_has_files, identity.storage_account_personal]
files_hint: [services/core/api/openapi.yaml, services/core/internal/identity/guard.go, services/core/internal/identity/adapters/http/installation.go, services/core/internal/identity/adapters/http/storage.go, services/core/internal/platform/google/consent.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #103"]
updated_at: "2026-12-28"
---

# SH6 - Expose the opening, the correction and the modes over the API

> Written after the work, from PR #100, #103. Commits: `5fe061a`, `b1d5c94`, `17ad188`, `c0db01a`.

## Why

The web app needs the mode, the two new operations and the state of the storage ([contract](../contracts/openapi.yaml)). **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-10, AC-13, AC-17, AC-18, AC-20, AC-21 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

`openAssociation`, `updateAssociation`; `hosted` in the session; `has_files` in the storage status; the account choice in the consent; the guard answers 404 for the parts the mode does not have.

## Definition of Done

- [x] Opening and its refusals: `TestInstallationAdminOpensTheAssociation`, `TestOpeningRefusedOverSeveralAssociations`.
- [x] Every write of the contract by role: `TestInstallationRefusesEveryWriteOfAnAuditorAndTheAdmin`.
- [x] Each mode refuses the other's parts: `TestInstallationHasNoApplicationsAndNoBackOffice`, `TestHostedInstallationHasNoOpeningAndNoEditing`.
- [x] Another account only without files: `TestStorageConnectionRefusesAnotherAccountWhileFilesExist`.
- [x] `mise run gen` leaves no diff (PR #103, Checks).
- [ ] The real Google consent with the account choice: not run (PR #103, Checks).

## Notes

17ad188 (a 500 over several associations) and c0db01a (the account choice only in this mode) are review fixes.

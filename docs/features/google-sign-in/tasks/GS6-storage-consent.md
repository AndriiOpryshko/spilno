---
id: GS6
title: "Let the allowed account hold the files under drive.file only"
layer: app
ao_layer: app
context: identity
deps: [GS5]
acs: [AC-11, AC-11b, AC-12]
adrs: ["0006"]
errors: [identity.storage_account_personal]
files_hint: [services/core/internal/identity/app/storage.go, services/core/internal/identity/storage.go, services/core/internal/platform/google/consent.go, services/core/cmd/api/main.go]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #92"]
updated_at: "2026-12-28"
---

# GS6 - Let the allowed account hold the files under drive.file only

> Written after the feature shipped, from PR #92, its code and the ADR below. Commits: `8e796ba`, `c863f5a`.

## Why

One person runs everything, so their own account may hold the files; the wider scope opened every Google Doc ([ADR 0006](../../../adr/0006-one-google-account-signs-in-and-holds-the-files.md)).
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-11, AC-11b, AC-12.

## What

- The consent asks for `drive.file` only (`8e796ba`).
- `AllowPersonal`: one roster address may be the storage account (`c863f5a`).

## Definition of Done

- [x] AC-11, AC-11b: `TestStorageConnectionAcceptsOnlyTheAllowedPersonalAccount`
- [x] AC-12: `TestConsent_AC1_AuthURLAsksForOfflineConsentOnItsOwnFilesOnly`, `TestConsent_AC5_CompleteChecksTheGrantedScopes`
- [x] PR #92 reports `mise run lint` and the Go part of `mise run test` passed

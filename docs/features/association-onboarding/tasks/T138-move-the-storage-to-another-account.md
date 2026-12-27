---
id: T138
title: "Change the Drive account when files exist and move the files"
layer: "app"
deps: ["T136"]
acs: ["AC-27b"]
files_hint:
  - "services/core/"
  - "apps/web/src/features/identity/storage/"
owner: "Andrii Opryshko"
estimate: "M"
status: "todo"
---

# T138 — Change the Drive account when files exist and move the files

## Scope

Not specified yet.

- Change the Drive account while the association has files, moving every file to the new account.
- Amends [PRD](../PRD.md) AC-27b.
- Close the race of an account change with the very first upload: lock the association's connection in
  `completeStorageConnection` and where an upload is recorded (`documents.go` `Upload`, `cases.go` `AddDocument`,
  `split.go`), and compare the account email. Until then: delete that document and upload it again.

## Definition of Done

- [ ] Acceptance: The storage account changes while files exist, every file is moved to the new account, and AC-27b says so.
- [ ] An account change that completes while a file is uploading leaves no file row pointing to another account's Drive.

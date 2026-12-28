---
id: T138
title: "Change the Drive account when files exist and move the files"
layer: "app"
deps: ["T136"]
acs: ["AC-27b", "AC-33", "AC-60", "AC-61", "AC-62", "AC-63", "AC-64", "AC-65", "AC-66", "AC-67", "AC-68", "AC-69", "AC-70", "AC-71"]
files_hint:
  - "services/core/"
  - "apps/web/src/features/identity/"
  - "apps/web/src/features/governance/"
  - "docs/"
owner: "Andrii Opryshko"
estimate: "L"
status: "in_progress"
---

# T138 — Change the Drive account when files exist and move the files

## Why

An account chosen at the start, often a personal one, could not be left once it held a file.

**Satisfies:** [PRD §5](../PRD.md) US-13, AC-60..AC-71, AC-27b (rewritten), AC-33 (amended) · **Blocked by:** [T136](./T136-set-up-the-association-in-the-browser.md)

## What

- `storage_moves` and `google_connections.moved_from_account_email` (live `00075`), `file_moves` (live `00076`)
  ([repo ADR 0011](../../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md)).
- `startStorageMove`, `cancelStorageMove`, `completeStorageMove`; `StorageConnection.move`, `.left_files` and
  `.moved_from_account_email`;
  `identity.storage_has_files` removed.
- The runner in the API that copies the files; the storage hold that makes files read-only during a move and closes the
  race of a change with an upload (the old «very first upload» of T114).
- «Сховище»: the proposal, progress, unreadable files, cancel, the files left behind with their account, the note about
  the old account.
- Files left behind are kept for good (`file_moves.left_in_account_email`); the backoff is per association; a consent
  with the connected account drops a proposal.
- History of the start, cancel and finish.
- After the review: a finish without the unreadable files checks the copies again before the switch and names the account;
  the start refuses a personal account; reason `refused`; a trashed new root is lost access; a disabled association is
  never switched.

- Protocol PDFs (board-protocol US-18) move like every other file; every action that makes one holds the storage and is
  refused during a move.

Not here: deleting anything on any Drive; a worker job (board-protocol T14).

## Definition of Done

- [ ] Acceptance: The storage account changes while files exist: every file is moved, checked by sha256 and switched at once; missing or changed files are listed and nothing is switched without the person's word; files are view-only and no protocol PDF is made meanwhile.
- [ ] An account change that completes while a file is uploading leaves no file row pointing to another account's Drive.
- [ ] A restart or a Google error in the middle continues the move without duplicates.
- [ ] `mise run lint`, `mise run test` and `mise run e2e` are green.
- [ ] The product owner tries a move on two real Google accounts.

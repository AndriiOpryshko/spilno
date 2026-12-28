---
status: accepted
date: 2026-12-28
---

# 0011 Move the files through spilno when the Drive account changes

## Context and problem statement

The storage account could be changed only before the first file (`identity.storage_has_files`, association-onboarding
[ADR 0008](../features/association-onboarding/adr/0008-let-a-board-member-connect-the-association-storage-in-the-web-app.md)):
another account would leave every file behind. An association that started on a personal Gmail could never leave it.
The product owner decided (2026-12-27, 2026-12-28) that the account may change, with every file moved
([PRD](../features/association-onboarding/PRD.md) US-13, AC-60..AC-71). While files move they are read-only, and spilno
deletes nothing in the old account.

spilno holds the scope `drive.file`: per-file access to the files the app created or the user opened with it, a
non-sensitive scope ([Choose Google Drive API scopes](https://developers.google.com/workspace/drive/api/guides/api-specific-auth)).
The page says nothing explicit about two accounts. That the new account's token does not see the old account's files is
our reading of it, so the bytes go through spilno.

## Decision drivers

- No file is lost or silently replaced; a failure or a restart continues where it stopped, without duplicates.
- The old connection keeps working until every file is copied and checked.
- A signed protocol's snapshot never changes.
- No new scope, no new process, no new dependency.
- One association never sees another's data; logs carry ids and codes only.

## Decision outcome

- **The current connection stays the only working one until the end.** The new account waits in its own table,
  `storage_moves` (identity), with its own encrypted token. Consent with another account while files exist only
  **proposes** a move; a person confirms it. A consent with the connected account drops a proposal.
- **A goroutine of the API copies the files**, one at a time, every row of `files` that no earlier move left behind: it reads the file's name and folders
  from the old Drive, reserves an id in the new account and stores it, then streams the bytes across. It never holds a
  whole file in memory.
- **Every copy is checked** by sha256 and size against our record and against Drive's `sha256Checksum`. When all are
  copied, each copy is read back once more (metadata) before the switch.
- **One transaction switches**: the ids of `files` are swapped, the connection is replaced (the old token row is
  deleted), the files left behind are marked with the old account, the move is deleted and the history is written.
- **State lives in Postgres only** (`storage_moves`, `file_moves`), so a restart continues with the next file.
- **While a move runs** (`running` or `attention`) an upload, a new version, a split, a deletion that touches a stored
  file and an action that makes a protocol's PDF answer `409 governance.storage_moving`. Viewing and downloading work from the old account.
- **The lock** is the `associations` row: a change of the connection or of the move takes `FOR NO KEY UPDATE`, everything
  that uses the storage takes `FOR SHARE` through a hook governance gets from `cmd/api`. An upload checks it twice, when
  it starts and as the first statement of the transaction that records the file, so no row ever points to another
  account's Drive. This also closes the race of a change during the very first upload (T114).

### What Google's rules decide

Documentation read 2026-12-28.

- Ownership of a file cannot be handed over quietly between consumer accounts: the new owner consents to each file
  ([Transfer file ownership](https://developers.google.com/workspace/drive/api/guides/transfer-file)); `files.copy`
  by the new account would need each file shared with it.
- An upload with a pre-generated id can be repeated: «You can safely retry uploads with pre-generated IDs if there's an
  indeterminate server error or timeout», and a repeat of one that succeeded answers 409. Files over 5 MB use a
  resumable upload ([Upload file data](https://developers.google.com/workspace/drive/api/guides/manage-uploads)).
- 403 `userRateLimitExceeded` / `rateLimitExceeded`, 429 and 5xx: exponential backoff,
  `min(2^n + random milliseconds, 32 or 64 s)`; `storageQuotaExceeded` is not helped by a retry alone
  ([Resolve errors](https://developers.google.com/workspace/drive/api/guides/handle-errors)). Workspace users may upload
  750 GB a day ([Usage limits](https://developers.google.com/workspace/drive/api/guides/limits)).
- An OAuth app in «Testing» gets refresh tokens that expire in 7 days and admits at most 100 listed test users
  ([OAuth 2.0](https://developers.google.com/identity/protocols/oauth2),
  [Manage app audience](https://support.google.com/cloud/answer/15549945)): both accounts must be listed, or the app
  published.

### Files that cannot be moved

A file the old account no longer has is `missing`; one whose bytes differ from our record is `changed`, and the new copy
of it is removed; one Drive does not let be downloaded is `refused`. A file in the old account's trash is still there: it is copied like any other. The move copies everything else and stops in `attention` with the list. The person may check again
(only those files are retried), cancel, or finish without exactly the listed files, naming the new account.

A finish does not switch inside the request, since the copies were checked long ago: it records the accepted files as
left in the connected account and returns the move to `running`. The copies are checked again (a lost one is copied
again), then the switch follows; new problems wait for a person again.

### Files left behind

A left file is never forgotten. Its `file_moves` row keeps `left_in_account_email`, the account it stayed in, and is
permanent once the switch is done: a start, a check again and a cancel leave it. Rows left in the currently connected
account exist only between a completion and the switch; a cancel and a check again drop them. The file takes no part in later moves (not counted, not copied,
it blocks nothing), and `StorageConnection.left_files` lists it with its account. A move back **into** that account
deletes the row: the file's old id is right again, and a download checks sha256 anyway. So the folder `spilno` of an old
account may be removed by hand only when no listed file names that account.

### Signed protocols

The snapshot is never touched. The Drive file and revision ids inside it, which board-protocol
[ADR-0007](../features/board-protocol/adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md) puts there, are
history: they name the file as it stood at lock. A pinned file is found by our file id in `files` and checked by
sha256, never by Drive revision.

### Both modes

With `SPILNO_DEV_STORAGE` the files do not depend on an account: another account replaces the connection at once,
with no move and no runner.

The move works with and without `SPILNO_HOSTED=true`: it is per association. The link that starts a change stays where
it is today, on an installation that serves one association.

### Protocol PDFs

The preview and final PDFs of a protocol (board-protocol [ADR-0024](../features/board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md)) are rows of `files`, so they move like
every other file, void ones too, with their folders `spilno/Протоколи/Протокол від <date>/`. Their bytes never change:
the move copies them and lays nothing out again. While a move runs, every action that makes and stores a PDF answers
`409 governance.storage_moving`: starting a vote («Сформувати PDF і почати голосування»), finishing it, changing the
number or the date of a numbered protocol, renumbering. Everything else in protocols works, voting and «Повернути до
формування» included. Each such action takes the storage hold before its other locks, and again first in the
transaction that records the PDF.

«Повернути в чернетку» and the other actions that write nothing to Drive stay allowed.

Every new upload path does the same. Nothing else: the move takes every row of `files` and reads names and folders from
Drive. So every file spilno keeps on Drive **needs a row in `files`**; an object on Drive without one is not moved (a
PDF left unreferenced by a killed process, ADR-0024, is one).

## Consequences and limits

- Good: the account can be changed at any time, and the old account stays a full copy.
- Good: nothing changes for the person until every file is checked; a cancel returns to where it started.
- Bad: one API process is assumed. Two at once could leave a spare copy in the new account.
- Bad: a copy that a person edited or trashed in the new account is copied again, and theirs is left alone.
- Bad: a cancel does not name the move, so a late cancel may stop a newer one; only the copying time is lost.
- Bad: one file at a time in the process: a large library takes long, and a healthy move runs to its end before the
  next association's starts. A stuck one does not hold the others: each association has its own backoff.
- Bad: a goroutine, not a job: no queue, no retry history, no metric of its own.
- Bad: every byte goes through the server, down and up.
- Bad: a reconnect of the new account during a move leaves no history record.
- Bad: after a cancel the copies already made stay in the new account, and a later move copies the files again.
- Bad: `cases.drive_folder_id` and `protocols.drive_folder_id` are written by no code; the move leaves them as they are.
- Bad: one move per association at a time; a вимкнене ОСББ pauses until it is enabled.
- Bad: a left file opens again only after a move back into its account.
- Neutral: spilno does not revoke the old token at Google; the person removes access at
  <https://myaccount.google.com/connections>.
- Neutral: the migrations are `00075` and `00076`; `00072` stays unused.

## Considered alternatives

- Keep the left files only in the move's records: rejected, the next start or a cancel would forget them, and a person
  could delete the folder that holds the only copy.
- A second row in `google_connections`: rejected, every reader takes «the connection of the association», and a proposed
  account must not be one any of them can pick up.
- Google's own copy or ownership transfer: rejected, the new owner accepts each file by hand, or each file is shared
  first; a wider scope or a person's clicks per file.
- A River worker now: rejected, no worker process exists yet (board-protocol T14); the state is in Postgres, so a job can
  take the loop over later.
- The move inside the request: rejected, it outlives any request and a closed tab would stop it.
- Switch file by file with two active accounts: rejected, every read would have to know which account holds that file,
  and a cancel would leave the library split.
- Blocking nothing during the move: rejected, a file added or deleted during the copy would be lost or brought back; the
  product owner chose read-only files.
- Deleting the old files: rejected by the product owner; the old account is the way back if anything is wrong.

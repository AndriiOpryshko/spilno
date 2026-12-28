---
status: Draft
skill: ao-architecture
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [identity, governance]
---

# Software Architecture Document — drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [data model](./data-model.md) · repo ADRs [`docs/adr/`](../../adr/) · the parent [SAD](../association-onboarding/sad.md) (Flow 15 on the branch)

## 1. Introduction and goals

**Intent.** Let an association change its Google Drive account with files in it: copy every file, check it, switch once.

**Top quality goals** (§10): no file lost or silently replaced; continuation without duplicates; signed protocols unchanged.

**Stakeholders.** член правління and адміністратор (run it), ревізор (sees it), the product owner (decided the rules, makes the trial).

## 2. Constraints

- One API process; no worker exists yet (board-protocol T14).
- The Google scope is `drive.file`: spilno reaches only the files it created for that account ([ADR 0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md)).
- Contexts meet only through `module.go` ([ADR 0002](../../adr/0002-bounded-contexts.md)); association data goes through `db.InAssociation`.
- Signed snapshots are immutable ([board-protocol ADR-0007](../board-protocol/adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md)).
- Logs carry ids and codes only.

## 3. Context and scope

| Actor or system | Type | Interaction |
|---|---|---|
| член правління, адміністратор | Person | consent, start, decide, cancel |
| ревізор | Person | sees the state |
| Google Drive, old account | External | files are read |
| Google Drive, new account | External | files are written and checked |

<!-- N/A: a C4 L1 diagram would repeat the table -->

## 4. Solution strategy

**Target surfaces:** `[backend-service, web-frontend]`

1. **The working connection stays alone until the end.** The new account waits in `storage_moves` with its own encrypted key, so no reader can pick it up.
2. **A goroutine of the API copies one file at a time.** State is only in Postgres, so a restart goes on with the next file.
3. **An id is reserved in the new account and stored before the upload.** A repeated upload of the same id is refused by Drive, so there are no duplicates.
4. **One transaction switches everything**: file ids, connection, move, history.
5. **One lock, the association's row.** A change of the storage takes it for update; everything that uses the storage shares it.

## 5. Building block view

| Context | New? | Owns | Provides | Uses |
|---|---|---|---|---|
| `identity` | existing | the connection, the move, the runner (`RunStorageMoves`) | `HoldStorage`, `StorageMoveTarget` | governance's file operations |
| `governance` | existing | `files`, `file_moves`, copying (`FileMoveService`) | `CopyFiles`, `MoveProgress`, `SwitchFiles`, `LeftFiles` | the storage hold |
| `platform/drivemove` | new package | the types both contexts speak | - | - |

`cmd/api/main.go` joins them: `WithStorageHold`, `storageCopier`, and starts the runner; it stops before the database pool closes.
The runner is off with the in-memory development storage (`ReplaceAtOnce`). Web: `StorageMoveSection` and `StorageMoveBanner` in
`features/identity/storage/storage-move.tsx`.

<!-- N/A: a C4 L2 diagram; no container is added -->

## 6. Runtime view

### Flow 1: move and switch

```mermaid
sequenceDiagram
    actor M as член правління or адміністратор
    participant W as web
    participant I as identity
    participant G as governance
    participant O as old Drive
    participant N as new Drive
    participant D as db
    M->>W: consent with another account
    W->>I: complete the consent
    I->>D: files exist, keep a proposed move
    I-->>W: both addresses, count and size
    M->>W: confirm the new address
    W->>I: start the move
    I->>D: lock, state running, history
    loop each file without a copy
        G->>O: read name, folders and state
        G->>N: reserve an id
        G->>D: store the reserved id
        G->>N: stream the bytes under that id
        G->>D: share the lock, move still running, record the copy
    end
    G->>N: check every copy
    I->>D: one transaction, swap ids, replace connection, delete move, history
    W->>I: read the state every 3 s
```

### Flow 2: failure and resume

```mermaid
sequenceDiagram
    participant R as runner in identity
    participant G as governance
    participant N as a Drive account
    participant D as db
    actor M as член правління or адміністратор
    R->>G: copy what is left
    G->>N: a request
    alt no answer, lost access or full Drive
        G-->>R: the cause
        R->>D: save the cause for the screen
        R->>R: wait 1 s, 2 s up to 64 s, then again
        opt access is lost
            M->>R: consent with the old or the new account wakes it
        end
    else the server restarts
        R->>D: find the running move
        R->>G: copy what is left
        G->>N: the reserved id is taken, check that copy and keep it
    end
```

### Flow 3: files that cannot be read, cancel

```mermaid
sequenceDiagram
    actor M as член правління or адміністратор
    participant W as web
    participant I as identity
    participant D as db
    I->>D: everything readable is copied, state attention
    W-->>M: the files with the reason
    alt check again
        M->>I: start again
        I->>D: forget only the problems, state running
    else finish without them
        M->>I: finish, naming the listed files
        alt the list is the same
            I->>D: switch, keep those files as left in the old account
        else the list changed
            I-->>W: refused, nothing changes
        end
    else cancel
        M->>I: cancel
        I->>D: delete the move with its key and the copy records
    end
```

### Flow 4: an upload meets a move

```mermaid
sequenceDiagram
    actor M as член правління
    participant G as governance
    participant S as connected Drive
    participant D as db
    M->>G: add a document or make a protocol PDF
    G->>D: share the lock, read the account
    alt a move runs
        G-->>M: refused, files are moving
    else no move
        G->>S: upload the bytes
        G->>D: share the lock again, first in the recording transaction
        alt a move started or the account changed
            G->>S: remove the uploaded copy
            G-->>M: refused, nothing recorded
        else the same account
            G->>D: record the file
        end
    end
```

### Coverage: AC → flows

| AC | Flow | Note |
|---|---|---|
| AC-01, AC-03, AC-05, AC-07 | Flow 1 | |
| AC-02 | no flow | the existing consent, one guard step in `store` |
| AC-04, AC-14 | Flow 4 | |
| AC-06, AC-11 | Flow 2 | |
| AC-08, AC-09, AC-10 | Flow 3 | |
| AC-12 | no flow | the identity guard (`namedOperations`, `domain/access.go`) |
| AC-13 | Flows 1, 3 | written in the same transaction |
| AC-15 | Flow 1 | only `files` changes |
| AC-16 | no flow | row-level security |

## 7. Deployment view

No new process or container. Every byte of a move passes through the server, down and up. The two migrations run with the
release; nothing is done by hand.

## 8. Crosscutting concepts

| Concept | Convention | Where |
|---|---|---|
| Errors | codes of PRD §5.1 as problem+json | `identity/domain/errors.go`, `governance/domain/errors.go` |
| Authorization | the rights of connecting the storage | `identity/guard.go`, `identity/domain/access.go` |
| Transactions | the three move operations open their own, so the runner is woken after the commit | `outsideIOOperations` |
| Lock order | the storage hold comes before document and protocol locks | `governance/app/storage_hold.go` |
| Integrity | sha256 and size against the record, at the copy and again before the switch; read-only marks are repeated | `governance/app/file_moves.go` |
| Secrets | the new key is encrypted like the old one; the switch and the cancel delete the key that is no longer needed | `identity/app/storage_moves.go` |
| History | section `storage`, new keys `storage_move_to` and `files_left_behind` | [ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) |

## 9. Architecture decisions

| Decision | Status | Where |
|---|---|---|
| Move the files through spilno when the Drive account changes | accepted | `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md`, appears with the merge |
| One Google account signs in and holds the files (amended) | accepted | [repo ADR 0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md) |
| One association per installation (amended) | accepted | [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md) |
| The admin configures the installation in the browser (amended) | accepted | [repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md) |
| Files on the association's Drive (amended) | accepted | [board-protocol ADR-0005](../board-protocol/adr/0005-store-files-in-association-owned-google-drive-folder.md) |
| Immutable signed snapshots (amended) | accepted | [board-protocol ADR-0007](../board-protocol/adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md) |
| A board member connects the storage (amended) | accepted | [association-onboarding ADR-0008](../association-onboarding/adr/0008-let-a-board-member-connect-the-association-storage-in-the-web-app.md) |

The amendments are on the branch; main shows the texts before them.

## 10. Quality requirements

- **QG-1. No file lost.** When a move ends, every file has a checked copy or is listed as left behind. Verify: `TestMoveCopiesEveryFileIntoTheSameFoldersAndSwitches`, `TestMoveLeavesUnreadableFilesForAPersonToAccept`.
- **QG-2. No duplicates.** When an answer is lost, the retry keeps the first copy. Verify: `TestMoveGoesOnAfterAFailureWithoutASecondCopy`.
- **QG-3. Signed records.** The snapshots are the same before and after. Verify: `TestMoveLeavesSignedProtocolsAsTheyAre`.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation |
|---|---|---|
| Never run against real Google accounts | High | the owner's trial before the merge (PRD §8) |
| The whole path through the real Drive adapter with two accounts, and a restart of the server, have no test in the snapshot | Medium | [DM9](./tasks/DM9-server-integration-tests.md) |
| One process, one file at a time; a large library takes long | Low | the state is in Postgres; a worker can take the loop over (ADR 0011) |
| After a cancel the copies stay in the new account and a later move copies again | Low | the person may remove the folder by hand |
| Parent documents behind the code on files left behind | Medium | PRD §8 |

## 12. Glossary

See [CONTEXT](./CONTEXT.md). Technical: **storage hold** — the shared lock on the association's row that every use of the storage takes; **runner** — the goroutine that carries running moves to their end.

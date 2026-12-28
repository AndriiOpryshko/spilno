---
status: Draft
skill: ao-prd
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
ticket: ""
---

# PRD — drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/identity` (storage connection), `services/core/internal/governance` (files).
> **Other channels:** [ADR 0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md), [ADR 0007](../../adr/0007-one-association-per-installation-by-default.md), [ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md), [ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md); on the branch, ADR 0011.

## 1. Context

The documents of an association live on one Google Drive account. After the first file spilno refused any other account, so an
association that began with a personal or a wrong account was tied to it.

The product owner decided on 2026-12-27 that the account may change with files in it, and that every file moves. On 2026-12-28 they
answered the three questions the design needed: the old account is left as it is; files are view-only during the move; the trial
on real Google accounts the owner does in person.

The approach: the new account waits beside the working one, spilno copies the files one by one, checks each against its record, and
only then switches once. No AI takes part.

**Where the running record is:** the [association-onboarding PRD](../association-onboarding/PRD.md) (on the branch: US-13, AC-27b
rewritten, AC-33 amended, AC-60..AC-71). On main it still says that another account is refused. This document gathers the feature.
Neighbours: [self-hosted-setup](../self-hosted-setup/PRD.md) (the «Сховище» tab), [google-sign-in](../google-sign-in/PRD.md)
(the consent and the personal account), [change-history](../change-history/PRD.md) (the «Історія» tab).

**State words:** `built` = the code is in the snapshot; the test is named separately, because the tests are still being added and no run of them is recorded.

## 2. Goals

- An association can leave a storage account at any time without losing a document.
- Nothing changes for the person until every file is checked, and a cancel returns to where it started.
- A failure or a restart never means starting over.

## 3. Non-goals

- Deleting files in the old account — the owner chose «Лишити як є».
- Adding or deleting files during the move — the owner chose «Лише перегляд файлів».
- A worker process — none exists yet (board-protocol T14).
- Revoking the old consent at Google — the person does it in the Google account.

## 4. User stories

### US-01: Move the files to another account
**As a** член правління or the адміністратор
**I want** to change the Google account that holds the files and have every file moved
**So that** the association can leave a personal or a wrong account without losing a document

### US-02: Read the files meanwhile
**As a** член правління
**I want** to open and download files while they move
**So that** the board's work does not stop

### US-03: Go on after a failure
**As the** адміністратор
**I want** the move to continue by itself and to say what is wrong
**So that** I do not start over or guess

### US-04: Decide about unreadable files
**As a** член правління
**I want** to see which files cannot be moved and decide
**So that** nothing is lost silently

### US-05: See and trace the move
**As a** ревізор
**I want** to see the progress and who changed the account
**So that** I can check where the documents are

## 5. Acceptance criteria

### AC-01 (US-01) — happy path: proposal (parent AC-27b, AC-60)
**Given** a connected storage with files
**When** a член правління or the адміністратор completes the consent with another account
**Then** «Сховище» shows both addresses, the number and size of the files, and offers to start or cancel; nothing is copied or blocked and the history gets no entry; a further consent with a third account replaces the proposal, and one with the connected account drops it
**State:** built; server and web tests.

### AC-02 (US-01) — happy path: without files or with the same account (parent AC-27b, AC-33)
**Given** a connected storage
**When** the consent is completed with the same account (letter case ignored), or with another one while there are no files
**Then** the connection is replaced at once, as before
**State:** built; server test exists.

### AC-03 (US-01) — happy path: start (parent AC-61)
**Given** a proposed move
**When** the person confirms it, naming the new address
**Then** the move starts; starting a running move changes nothing; if the proposal now holds another address, the system refuses and starts nothing
**State:** built; server and web tests.

### AC-04 (US-02) — domain invariant: view-only files (parent AC-62)
**Given** a move that runs or waits for a decision
**When** a person uploads, splits or deletes a stored file, or makes a protocol PDF (start or finish of a vote, number, date, renumbering)
**Then** the system refuses with the reason and changes nothing; viewing and downloading work from the old account; a справа without files can be deleted; voting and «Повернути до формування» work
**State:** built; server and web tests.

### AC-05 (US-05) — happy path: progress (parent AC-63)
**Given** a running move
**When** a член правління, the ревізор or the адміністратор opens «Сховище»
**Then** they see both addresses and how many files and megabytes are copied of how many; a notice with the count stands on the association's pages
**State:** built; server and web tests.

### AC-06 (US-03) — error: continue after a failure or a restart (parent AC-64)
**Given** a running move
**When** Google does not answer, or the server restarts
**Then** the move goes on by itself from the first file without a copy, with growing pauses, no file appears twice in the new account, and the screen says what is wrong meanwhile
**State:** built; server tests of a retry and of the reason shown. A retry by itself after a pause and a restart of the server have no test yet.

### AC-07 (US-01) — happy path: the switch (parent AC-65)
**Given** a move whose every file is copied
**When** each copy in the new account matches the record (present, not in the trash, same fingerprint and size)
**Then** the new account becomes the storage at once for every file, protocol PDFs included; the old account's key is deleted from the database; the screen names the old account and says that spilno deleted nothing there
**State:** built; server and web tests, on in-memory storages. No test yet with the real Drive adapter between two accounts.

### AC-08 (US-04) — domain invariant: unreadable files (parent AC-66)
**Given** a move in which some files are gone from the old account or differ from the record
**When** every other file is copied
**Then** the move waits and lists them by name with the reason; the person checks again (only those are read again), finishes without exactly the listed files, or cancels; if the list has changed the system refuses
**State:** built; server and web tests.

### AC-09 (US-04) — traceability: files left behind (parent AC-66, plan amendment 2)
**Given** a move that was finished without some files
**When** anyone opens «Сховище», also after later moves
**Then** each such file is listed with its reason and the account it stayed in, and the screen warns not to delete that folder; the entry goes away when the files move back to that account
**State:** built; server and web tests. The parent documents do not say this yet (§8).

### AC-10 (US-01) — happy path: cancel (parent AC-67)
**Given** a proposed, running or waiting move
**When** the person cancels it
**Then** the new account's key and the record of the copies are deleted, the old account stays the storage, uploads work again, and the copies already made stay in the new account
**State:** built; server and web tests.

### AC-11 (US-03) — error: lost access, full Drive (parent AC-68)
**Given** a running move
**When** access to either account is lost, or the new Drive is full
**Then** the screen says which, the copies are kept and the move keeps trying; a consent with the old or the new account renews its key and the move tries at once; a third account is refused
**State:** built; server, Drive adapter and web tests.

### AC-12 (US-01) — authorization (parent AC-69)
**Given** a storage with or without a move
**When** a person starts, cancels or finishes a move
**Then** a current член правління and the адміністратор off the board may; the ревізор only sees it; a вимкнене ОСББ refuses and its move waits; without a move each action answers that there is none
**State:** built; server and web tests. The адміністратор off the board and a move that waits while the ОСББ is вимкнене have no test yet.

### AC-13 (US-05) — traceability: history (parent AC-70)
**Given** a move
**When** it is started, cancelled or finished
**Then** «Історія» says who and when: the new account at the start and the cancel, the old and the new one at the finish, and the number of files left behind when there are any
**State:** built; server test. No web test of the new labels yet.

### AC-14 (US-02) — domain invariant: an upload racing with a change (parent AC-71)
**Given** an upload or a protocol PDF on its way to Drive
**When** meanwhile a move starts or the account changes
**Then** the file is not recorded, the person is refused and the uploaded copy is removed
**State:** built; server test.

### AC-15 (US-02) — legal competence: signed protocols (parent AC-65, ADR 0011)
**Given** a signed protocol, a legal record nobody may change
**When** its files move
**Then** its snapshot and fingerprint stay the same and its print copy and scan open with the same bytes
**State:** built; server test.

### AC-16 (US-01) — cross-context, isolation (parent AC-58, ADR 0011)
**Given** two associations
**When** one of them moves its files
**Then** the other sees nothing of the move and cannot change it
**State:** built; server tests through the API and of the copy records.

## 5.1 Error catalogue

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.storage_move_running` | conflict | Триває перенесення файлів — підключити можна лише старий або новий акаунт | AC-11 |
| `identity.storage_move_changed` | conflict | Стан перенесення змінився. Оновіть сторінку | AC-03, AC-08 |
| `identity.storage_move_not_found` | not_found | Зміну акаунта не розпочато | AC-12 |
| `governance.storage_moving` | conflict | Триває перенесення файлів на інший акаунт Google Drive. Додавати й видаляти файли можна буде після його завершення. | AC-04, AC-14 |
| `identity.storage_account_personal` | invariant | (existing) the new account is a member's sign-in address | AC-01 |
| `governance.storage_unavailable` | conflict | (existing) the account changed during the upload | AC-14 |
| `identity.board_only` | authorization | (existing) the ревізор changes nothing | AC-12 |
| `identity.association_disabled` | authorization | (existing) Доступ призупинено: <причина> | AC-12 |

Removed: `identity.storage_has_files`.

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| One request to Drive in a move | ≤ 10 min (`moveDriveTimeout`, `cmd/api/main.go`) | constant |
| Pause after a failure | 1 s doubling to 64 s, plus up to 1 s (`moveRetryFirst`, `moveRetryMax`) | constants; no test of the pauses yet |
| Memory | a file is streamed, never read whole (ADR 0011) | code of the copier |
| Progress on the screen | read again every 3 s while running (`StorageMoveBanner`) | web test |
| Duration of a move, latency | TBD, no figure in the sources | - |

## 6.1 Security / privacy

- **Data classification:** confidential: documents with personal data, and access keys of two accounts.
- **Personal data touched:** addresses of the storage accounts, file names, file contents in transit. The server keeps no copy of a file.
- **Authorization impact:** none new; the rights of connecting the storage.
- **Abuse cases:**
  - A member proposes an account of their own: refused when it is a sign-in address of the board; another private address cannot be told apart.
  - A person confirms a proposal somebody replaced meanwhile: the address is named and compared.
  - A file is altered on the old Drive: its copy is not accepted.
  - Personal data in logs: the move logs ids, codes and counts only.
- **Security review:** Required; not done yet.

## 7. Metrics / KPIs

N/A - not recorded at the time: no baseline or target was set. The parent's test is qualitative: every file opens after the move.

## 8. Open questions

- [ ] Does a move work between two real Google accounts? Default now: proven on fakes only; that the two accounts work side by side is a reading of Google's documentation. The owner makes the trial. — owner: Andrii Opryshko, due: before merge
- [ ] The parent documents on the branch are behind the code on files left behind: the data model, the contract delta, its sync report, the staged `file_moves` migration and T138 still describe `moved_from.left_files` and a list that the next move clears; `docs/self-hosting.md` tells the person the same. The code keeps such files for good (`left_in_account_email`, `left_files`). — owner: Andrii Opryshko, due: before the PR is ready
- [ ] Who is the author of an automatic finish after «Перевірити ще раз»? Default now: whoever pressed that button last, because it overwrites the starter; the parent AC-70 says whoever started the move. — owner: Andrii Opryshko, due: review
- [ ] «spilno deletes nothing on any Drive» (parent AC-67) is wider than the code: a wrong copy in the **new** account is removed, and so is an upload overtaken by a move. Default now: the old account's own files are never deleted by the move. — owner: Andrii Opryshko, due: review
- [ ] Merge order and the numbers of the migrations (`00075`, `00076`) hold only until another branch merges first. — owner: Andrii Opryshko, due: merge

## 9. Migration plan

- Two new record kinds and one new field, empty at first. Existing files and connections are untouched.
- No manual step on the server; the first change of account uses them.
- **Reversibility:** a rollback of the release drops a move in progress; the old account is still the storage. After a finished move the records point to the new account. A database backup from before the move knows only the old account, so the old folder should stay while such a backup is needed.

## 10. RBAC and state machine

### Roles and actions

| Role | See the move | Propose, start, check again, finish, cancel | Read files | Add or delete files during a move |
|---|---|---|---|---|
| член правління | ✓ | ✓ | ✓ | ✗ |
| адміністратор | ✓ | ✓ | ✓ | ✗ |
| ревізор | ✓ | ✗ | ✓ | ✗ |

### States

- **None** — one account, the storage.
- **Proposed** — another account consented; nothing is blocked.
- **Running** — files are being copied; files are view-only.
- **Attention** — everything readable is copied; a person decides about the rest; files are view-only.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| None → Proposed | член правління, адміністратор | another account, files exist | AC-01 |
| Proposed → Running | same | the address matches | AC-03 |
| Running → None (switched) | the system | every copy is checked | AC-07 |
| Running → Attention | the system | some files are missing or changed | AC-08 |
| Attention → Running | same people | «Перевірити ще раз» | AC-08 |
| Attention → None (switched) | same people | exactly the listed files are accepted | AC-08 |
| Proposed, Running, Attention → None | same people | cancel | AC-10 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| Running, Attention → Proposed with a third account | one move at a time | AC-11 |
| Proposed, Running → finished by hand | only a waiting move is decided by a person | AC-08 |
| None → Running, finished or cancelled | there is no move | AC-12 |

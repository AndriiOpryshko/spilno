---
status: Draft
skill: ao-prd
retrospective: true
sources: ["PR #112", "docs/adr/0010", "docs/features/association-onboarding (US-12, AC-48, AC-50..AC-59, T140)", "docs/privacy.md", "docs/self-hosting.md", "task-lead log, answers.md, review.md, user-review.md"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
depth: "easy"
ticket: ""
---

# PRD — change-history

> Written after the feature shipped, from PR #112, its code and [association-onboarding PRD](../association-onboarding/PRD.md).

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Other channels:** [repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md), [privacy](../../privacy.md), [self-hosting](../../self-hosting.md)

## 1. Context

The board keeps the association's data, bank account, fund and managing company in «Налаштування». Every save replaced what was there, so nobody could say who changed an account number or what it was before. Decision templates left no trace, and deleting a document also removed the changes of its card.

The product owner had first accepted «no history, the last save wins» and reversed it on 2026-12-27, once the bank account and the fund became editable.

The board, the адміністратор and the ревізор now read one list of changes for the last 3 years: who, when, which field, the old and the new value in full. What the program already kept as versions is shown from those versions; the rest is recorded with the save. Nothing here is written by AI.

**Running record:** [association-onboarding PRD](../association-onboarding/PRD.md) US-12, AC-50..AC-59 stay the source of truth. This document restates them as shipped, with its own numbers, and adds what only the PR, the log and the code say. On a difference the parent wins. PR #109, merged after this one, did not change the history.

**Deviation from the owner's answer:** the required marks were asked for in all six remaining forms and shipped in two, because the server refuses no empty field in the other four (AC-13). The owner was told so at the trial and had no remarks.

## 2. Goals

- A changed value or a deleted document can be traced to a person and a moment.
- The ревізор can check it without asking the board.
- What is kept, and for how long, is told to the people it is about.

## 3. Non-goals

- Changing the Drive account together with its files — a separate PR of the same prompt ([T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md)).
- The history on a hosted installation — its settings page has no tabs, requisites or fund.
- Changes of protocols, meetings and votes — not in the scope the owner chose.
- Reads and sign-ins — this is not an audit log.
- Restoring an old value from the history — not asked for.
- A background job that deletes expired records — there is no worker yet ([board-protocol T14](../board-protocol/tasks/T14-river-worker-jobs.md)).

## 4. User stories

The parent has one story (US-12); it is split here by who gains what.

### US-01: See who changed a setting
**As a** член правління
**I want** to see who changed the association's data, requisites, fund, storage, roster, protocol settings or a template, and what was there before
**So that** a wrong account number can be traced and corrected

### US-02: Trace a document after it is gone
**As a** член правління
**I want** the changes of a document's card to stay after it is deleted or split
**So that** a deletion does not hide what was agreed

### US-03: Check without asking
**As a** ревізор
**I want** to read the same history as the board
**So that** I can check changes on my own

### US-04: Follow the changes off the board
**As an** адміністратор who may not sit on the board
**I want** to read the history, and my own changes to be shown as mine
**So that** the setup I do is as visible as the board's

### US-05: Know what is kept
**As a** член правління
**I want** to be told what the history keeps and for how long
**So that** a deletion does not promise more than it does

## 5. Acceptance criteria

### AC-01 (US-01) — happy path, cross-context (parent AC-50)
**Given** an installation that serves one association
**When** its data, requisites, fund, protocol settings, roster or a decision template is created, changed or deleted, and a person opens «Налаштування» → «Історія»
**Then** an entry says who, when, what it is about and, for each changed field, the old and the new value in full, the IBAN included; newest first

### AC-02 (US-01) — happy path, documents (parent AC-51)
**Given** the document library
**When** a document or a new version is uploaded, its card is saved or a sum is confirmed
**Then** the entry shows the file name and the changed card fields; a new version is worded as one even under the same file name

### AC-03 (US-01) — domain invariant, only real changes (parent AC-52)
**Given** a save, a deletion or a connection
**When** it changes nothing or is refused
**Then** no entry appears, and a real change appears once, also when two people save at the same moment. A template whose basis document only got a newer version has not changed. Connecting the storage is an entry even with the same account

### AC-04 (US-04) — traceability, the author (parent AC-53)
**Given** a change
**When** its author later leaves the board or is renamed
**Then** the entry keeps the name and mail of that moment. The адміністратор off the board is shown as «Адміністратор» with the mail, and without it on a change of the roster or the protocol settings

### AC-05 (US-01) — domain invariant, storage (parent AC-54)
**Given** the storage connection
**When** an account is connected, for the first time or again
**Then** the entry says which account, who and when, and holds no token, key or folder

### AC-06 (US-02) — domain invariant, deleted and split documents (parent AC-55)
**Given** a document with card changes
**When** it is deleted, alone or with its справа, or split
**Then** an entry names the file and the last card values, a split also the new files, and the earlier changes stay with their own time and author until each is 3 years old

### AC-07 (US-05) — domain invariant, 3 years (parent AC-56)
**Given** an entry older than 3 years
**When** anyone opens the history
**Then** it is not listed. A record kept only for the history is deleted when the next one is written or the program starts; versions of the roster, settings and cards, and the uploads, stay as the program's own data

### AC-08 (US-03) — authorization, who reads (parent AC-57)
**Given** the history
**When** a current член правління, the ревізор or the адміністратор opens it
**Then** they read it, and nobody can change an entry or delete one younger than 3 years

### AC-08b (US-03) — authorization, who does not (parent AC-57)
**Given** a person without a session, off the roster or in a вимкнене ОСББ, or a hosted installation
**When** they ask for the history
**Then** it is refused; a hosted installation has no such tab

### AC-09 (US-03) — authorization, isolation (parent AC-58)
**Given** two associations in one database and a person on both rosters
**When** the history of one is read
**Then** nothing of the other is in it

### AC-10 (US-01) — domain invariant, before the update (parent AC-59)
**Given** an installation updated to this version
**When** the board opens the history
**Then** stored versions of the roster, settings, uploads and cards are shown with the authors they know; the association's data, requisites, fund, storage, templates and earlier deletions start empty, and no past author is made up

### AC-11 (US-01) — error, reading further (paging: parent AC-50)
**Given** more than 20 entries
**When** a person presses «Показати ще» and the read fails
**Then** the loaded entries stay, the screen says that the read failed and offers to try again; when it succeeds the next entries are added below

### AC-12 (US-05) — happy path, told before a deletion (no parent AC; came from the review)
**Given** an installation that serves one association
**When** a person is about to delete a document or split a file
**Then** the text says that the file name and the card values stay in «Історія» for 3 years; a hosted installation does not say it

### AC-13 (US-01) — happy path, required marks (parent AC-48 as amended)
**Given** the decision template form or the page numbers of a split
**When** a person fills it in
**Then** the fields the server refuses when empty have a «*» and the form says «* обов’язкове поле»; both areas of a template are marked only while the share is on. The document card, its sums, an agenda item and a decision text have no mark

Legal competence: N/A - the feature takes no decision of the association.

## 5.1 Error catalogue

No new code. A malformed cursor is a validation refusal without a code.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.session_required` | authorization | (existing) the web app opens the sign-in page | AC-08b |
| `identity.not_current_member` | authorization | (existing) the web app opens the «no access» page | AC-08b |
| `identity.association_disabled` | authorization | (existing) the notice of a вимкнене ОСББ | AC-08b |
| `identity.self_hosted_only` | not_found | (existing) no tab leads to it | AC-08b |

## 6. Non-functional requirements

| Aspect | Target | Where it is stated |
|---|---|---|
| Retention | 3 years | `ListChanges` and `PurgeChangeRecords` in `services/core/internal/governance/adapters/postgres/queries/history.sql`; the policy in migration `00073` |
| Page size | 20 by default, at most 100 | `Limit` in `services/core/api/openapi.yaml` |
| Consistency | the entry is in the transaction of the change | [ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) |
| Latency of the list | TBD (§8) | not measured |

## 6.1 Security / privacy

- **Data classification:** Confidential — old and new values in full.
- **Personal data touched:** names, sign-in emails, positions and terms of the roster; address, phone, mail, IBAN and ЄДРПОУ of the association, the fund and the managing company; card texts, also of deleted documents.
- **Deliberately not recorded:** tokens, keys, folder ids and scopes of the Google connection; the internal id of the fee's contract. A value never goes to a log or an error; the start-up purge logs only the association id and the database error code.
- **Authorization impact:** a new read for everyone on the roster and the адміністратор; no new write.
- **Abuse cases:**
  - Reading another association's history: refused, and the query filters by association itself.
  - Hiding a change by editing or deleting its entry: the database lets the program do neither before 3 years.
  - Deleting a document to hide its sums: the last values and the earlier changes stay.
- **Security review:** done before the merge, no blocker (PR #112).

## 7. Metrics / KPIs

N/A - no baseline or target was recorded at the time.

## 8. Open questions

- [ ] T140 is `in_progress` in the parent [task file](../association-onboarding/tasks/T140-history-of-changes.md) and [tracker](../association-onboarding/tasks/tracker.md) although PR #112 is merged and CI and the deploy of the merge commit are green. Default now: none of its scope is missing, only the status, the Definition of Done box and the «T140 in progress» of the tracker's total. — owner: Andrii Opryshko, due: next docs change
- [ ] Four tests are not named in the parent test plan: `TestHistoryOfATemplateWhoseBasisGotAVersion`, `TestHistoryOfAVersionWithTheSameFileName`, `TestHistoryRecordsAreDeletedOnlyWhenExpired`, `TestHistoryListsInTheOrderOfWriting`. Default now: they are in [this one](./test-plan.md). — owner: Andrii Opryshko, due: next docs change
- [ ] After a failed «Показати ще», a failed re-read hides the list until «Спробувати ще», and the retry shows no progress. Deferred by the second review round. — owner: Andrii Opryshko, due: TBD
- [ ] A hand-made cursor with an impossible date probably answers 500 instead of a validation refusal, in every list that uses `decodeCursor` (`services/core/internal/governance/app/meetings.go`). Deferred as older than this feature; not reproduced. — owner: Andrii Opryshko, due: TBD
- [ ] The first review deferred tidying: the repeated «who is this person» query and shared page helpers. — owner: Andrii Opryshko, due: TBD
- [ ] With no change and no restart an expired record stays in the database, unseen. Default now: accepted until there is a worker. — owner: Andrii Opryshko, due: with board-protocol T14
- [ ] No browser spec opens «Історія», and no automated test covers the update of an existing installation (AC-10). — owner: Andrii Opryshko, due: TBD
- [ ] What latency should the list have? Default now: not measured. — owner: Andrii Opryshko, due: TBD
- [ ] Follow-up: the Drive account change with the files ([T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md)) must be an entry of the history too. It also owns the older race of an account change during the first upload. — owner: Andrii Opryshko, due: with T138

## 9. Migration plan

- **New records:** the history of changes that had no versions; it starts empty.
- **Existing records:** untouched; stored versions appear in the list at once (AC-10). No backfill, no manual step.
- **Reversibility:** the earlier program starts with the new table in place (tried before the merge, task-lead log, user-review.md). Removing the table loses the recorded changes, also of deleted documents; the versions stay.
- **Rollout:** one step, with the update of the server.

## 10. RBAC and state machine

### Roles and actions

| Role | Read the history | Make a change that is recorded | Edit or delete an entry |
|---|---|---|---|
| член правління | ✓ | ✓ | ✗ |
| адміністратор | ✓ | ✓; documents and templates only while on the board | ✗ |
| ревізор | ✓ | ✗ | ✗ |

### States

An entry has no states: it is written once, listed for 3 years, then not listed (AC-07).

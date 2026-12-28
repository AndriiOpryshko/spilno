---
status: Draft
skill: ao-prd
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #100", "PR #101", "PR #103", "task-lead log self-hosted", "task-lead log installation-setup"]
feature_size: "M"
stage: "03"
depth: "easy"
ticket: ""
---

# PRD — self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103, their code, the task-lead logs, repo ADR 0007 and 0008 and the PRDs of association-onboarding and board-protocol.

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/identity` (access table, roster memberships, storage connection), `services/core/internal/governance` (roster, protocol settings).
> **Other channels:** [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md), [self-hosting guide](../../self-hosting.md).

## 1. Context

An ОСББ that does not want a third party to hold its records must be able to run spilno itself. Before this feature one server
served many associations, and each came in through a заявка that the оператор reviewed.

One installation now serves one ОСББ by default. The person named at installation is its адміністратор; the адміністратор and
the people on the current roster sign in, and nobody else. The ревізор is a new посада that reads and changes nothing. The
variant with many associations stays behind a setting.

The setup itself moved to the browser. On the перший запуск the адміністратор opens the ОСББ with three values; afterwards its
data, the protocol settings and the storage are in «Налаштування». An адміністратор off the board is told why nothing can be written
and where to go. No AI takes part.

**The full running record stays with the parents:** [association-onboarding PRD](../association-onboarding/PRD.md) (US-10, AC-31..AC-33, AC-27b)
and [board-protocol PRD](../board-protocol/PRD.md) (AC-83). This document has its own numbers and names the parent AC beside each; on a
difference the parent and the code win.

**Deviations along the way** (task-lead logs): PR #100 kept the protocol settings from the адміністратор off the board; the owner
changed that before PR #103. The owner also asked to change the Drive account with files and move them; that was split off as T138.
**Later on main:** PR #106 split «Налаштування» into tabs and let the адміністратор save the requisites and the fund; PR #112
records every opening and correction in the history of changes.

## 2. Goals

- An ОСББ can run spilno by itself, with nobody else operating the system.
- The board and the ревізор each sign in with their own account and rights.
- After the deploy the ОСББ is opened and configured without commands on the server.

## 3. Non-goals

- Access for співвласники — not in the first version (repo ADR 0007).
- Files on the installation's own disk — postponed (repo ADR 0007); they stay on Google Drive.
- Moving files to another Drive account — [T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md), not done.
- Server settings and secrets on screen — the owner asked for user settings, not server ones.
- Developing the variant with many associations — kept working only.
- Google sign-in ([google-sign-in](../google-sign-in/PRD.md)); contacts, accounts and the fund ([association-requisites](../association-requisites/PRD.md)).

## 4. User stories

### US-01: Open the ОСББ in the browser
**As an** адміністратор **I want** to enter the name, ЄДРПОУ and address on the перший запуск **So that** I start without a command on the server.

### US-02: Open the ОСББ on the server
**As an** адміністратор **I want** to open it by a command, with or without its голова **So that** the first term can be set at once.

### US-03: Correct the data of the ОСББ
**As a** член правління or the адміністратор **I want** to change the name, ЄДРПОУ and address **So that** a typo does not stay.

### US-04: Sign in by the roster
**As a** член правління or a ревізор **I want** to sign in while my term lasts **So that** no one has to approve my access.

### US-05: Read as a ревізор
**As a** ревізор **I want** to see everything the board sees **So that** I can check its work without changing it.

### US-06: Manage the installation off the board
**As an** адміністратор who is not on the board **I want** to manage people, settings and the storage, and be told what I cannot do **So that** I finish the setup alone.

### US-07: Keep the installation to one ОСББ
**As an** адміністратор **I want** spilno to refuse a wrong database or an unsafe setting before it serves **So that** nobody's data is opened or lost by an update.

## 5. Acceptance criteria

### AC-01 (US-01) — happy path (parent AC-31)
**Given** an installation without an ОСББ and the адміністратор signed in
**When** they fill in «Назва», «ЄДРПОУ» and «Адреса» under «Відкрийте своє ОСББ» and press «Відкрити ОСББ»
**Then** the ОСББ is created with those values, spaces around them cut off; nobody is on the roster; the адміністратор lands in «Налаштування»

### AC-02 (US-01) — domain invariant, once (parent AC-31b)
**Given** an ОСББ that exists, or is being opened at that moment in the browser or by the command
**When** another opening arrives
**Then** exactly one succeeds, the others are refused and the existing ОСББ is unchanged; in the browser the адміністратор is led into it

### AC-03 (US-01) — authorization (parent AC-31c)
**Given** a signed-in person who is not the адміністратор, or the режим багатьох ОСББ
**When** they try to open an ОСББ this way
**Then** the system refuses, in the режим багатьох ОСББ for everyone and before anything is read, and nothing is created

### AC-04 (US-01, US-03) — error (parent AC-32c)
**Given** the form of the opening or of «Дані ОСББ»
**When** it is sent with an empty name or address (spaces only count as empty) and a ЄДРПОУ that is not 8 digits
**Then** every broken field is named at once and nothing is recorded

### AC-05 (US-02) — happy path (command; parent AC-31, last sentence)
**Given** an installation without an ОСББ
**When** the адміністратор opens it by the command on the server without naming a голова
**Then** the ОСББ is opened with an empty roster; with a голова and the start of the term named, the адміністратор is seated as голова; a term without a голова, or a голова without the start of the term, is refused

### AC-06 (US-03) — happy path (parent AC-32)
**Given** an opened ОСББ
**When** a член правління or the адміністратор saves «Дані ОСББ»
**Then** «Дані ОСББ збережено» is shown, the card and the list of associations have the new values; of two saves the later wins

### AC-07 (US-03) — authorization (parent AC-32b)
**Given** a ревізор, anyone of a вимкнене ОСББ, a person asking about an ОСББ that is not theirs, or the режим багатьох ОСББ
**When** they try to change the data
**Then** the system refuses and nothing changes; the ревізор sees the fields switched off

### AC-08 (US-04) — happy path
**Given** a person whose address is the адміністратор's or stands in a current roster entry, in any letter case
**When** they sign in
**Then** they get a session and land in the ОСББ

### AC-09 (US-04) — authorization
**Given** a person who is on no roster, whose term has ended, or whose address was replaced in the entry
**When** they sign in
**Then** no account and no session is stored, and they see «Немає доступу» with «Увійти іншим акаунтом»

### AC-10 (US-05) — authorization
**Given** a ревізор on the current roster
**When** they open any page of the ОСББ, or send any change
**Then** they read what the board reads, «Лише перегляд» is shown, no page offers a change, and every change is refused

### AC-11 (US-05) — legal competence
**Given** a ревізор on the roster
**When** the board starts a protocol, chooses its головуючий or names the person of a decision
**Then** the ревізор is not on the board of the protocol and is refused as головуючий and as that person: they take no board decisions

### AC-12 (US-06) — domain invariant (roster history)
**Given** an existing roster entry
**When** the посада is changed between голова and член правління, or between the board and the ревізор
**Then** the first is saved; the second is refused with «Ревізора не можна зробити членом правління і навпаки: завершіть цей запис і додайте новий», because the latest посада applies to the whole term

### AC-13 (US-06) — authorization (адміністратор off the board)
**Given** an адміністратор who is not on the board
**When** they work in the ОСББ
**Then** they add and change people, connect the storage, correct the data and save the protocol settings; a protocol or a document they try to create or change is refused

### AC-14 (US-06) — domain invariant (access does not depend on the roster)
**Given** an адміністратор who is also on the roster
**When** the board ends or changes that entry
**Then** the адміністратор still signs in and manages the installation

### AC-15 (US-06) — happy path (hint)
**Given** an адміністратор without a roster entry
**When** they open «Протоколи» or «Документи»
**Then** «Ви адміністратор, але не в правлінні» names the address they signed in with and leads to «Правління»; the board, a ревізор and an адміністратор who is the ревізор do not see it

### AC-16 (US-06) — traceability (parent [board-protocol AC-83](../board-protocol/PRD.md))
**Given** the protocol settings
**When** the адміністратор off the board saves them, and later a член правління does
**Then** the first revision names no author and the second names the член правління

### AC-17 (US-06) — happy path (storage; parent AC-33)
**Given** a connected storage without a file
**When** a член правління or the адміністратор presses «Підключити знову або змінити акаунт»
**Then** Google offers the choice of the account, and another account replaces the connected one, unless it is the personal account of a person on the roster

### AC-18 (US-06) — error (storage with files; parent AC-27b)
**Given** a storage that holds a file of the ОСББ
**When** another account is connected
**Then** it is refused, the message names the connected account, and the files stay readable; the same account can be connected again

### AC-19 (US-07) — error (several associations)
**Given** a database with more than one ОСББ and no режим багатьох ОСББ
**When** the installation starts, or a new version is being deployed over it
**Then** it refuses, names the setting to switch on and shows nothing of the data; the deploy leaves the running version in place

### AC-20 (US-07) — cross-context (what this mode does not have)
**Given** an installation that serves one ОСББ
**When** somebody opens the заявки or the оператор's section, by a link or directly
**Then** no page offers them, their addresses lead to «Немає доступу», and the operations do not exist for anyone

### AC-21 (US-07) — cross-context (режим багатьох ОСББ stays)
**Given** the режим багатьох ОСББ
**When** people work as before
**Then** the заявки work, the оператор has no ОСББ without a roster entry, a посада in the roster form is refused, and «Налаштування» holds only the protocol settings

### AC-22 (US-07) — error (unsafe sign-in)
**Given** the development sign-in, which lets anyone in as anyone, switched on
**When** the installation starts, or is checked, without an address of the same machine set for its site
**Then** it refuses before the database is touched

## 5.1 Error catalogue

Messages are the web app's own texts (`apps/web/src/i18n/uk.ts`) where it has one.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.association_already_connected` | conflict | ОСББ з таким ЄДРПОУ вже є (correction); at the opening the person is led into the ОСББ | AC-02, AC-06 |
| `identity.application_invalid` | validation | one text at each broken field | AC-04 |
| `identity.not_operator` | authorization | Немає доступу | AC-03 |
| `identity.self_hosted_only` | not_found | none in the web app | AC-03, AC-07 |
| `identity.hosted_only` | not_found | none in the web app | AC-20 |
| `identity.board_only` | authorization | Змінювати може лише правління | AC-07, AC-10, AC-13 |
| `identity.not_current_member` | authorization | Немає доступу | AC-07 |
| `identity.association_disabled` | authorization | Доступ призупинено: <причина> | AC-07 |
| `identity.session_required` | authorization | leads to the sign-in | AC-01, AC-06 |
| `identity.storage_has_files` | conflict | У сховищі ОСББ уже є файли — підключіть той самий акаунт, з яким вони були збережені… | AC-18 |
| `identity.storage_account_personal` | invariant | Це особистий акаунт члена правління або ревізора — підключіть акаунт ОСББ | AC-17 |
| `governance.roster_entry_invalid` | validation | Ревізора не можна зробити членом правління і навпаки: завершіть цей запис і додайте новий | AC-12, AC-21 |

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| ОСББ per installation | 1, unless `SPILNO_HOSTED=true` | `TestRunRefusesSeveralAssociations`, `TestCheck` |
| Openings at the same moment | exactly 1 of 4 succeeds | `TestConcurrentOpeningsMakeOneAssociation` |
| Field bounds | name 1–200, address 1–500 characters, ЄДРПОУ 8 digits | `associationIssues` in `internal/identity/domain/filing.go` |
| Latency, throughput, availability | TBD - no target of its own; the parent's §6 applies | N/A |

## 6.1 Security / privacy

- **Data classification:** confidential: the roster holds names and addresses of the board; see [privacy.md](../../privacy.md).
- **Personal data touched:** sign-in addresses, names and terms in the roster; the storage account's address.
- **Authorization impact:** a new посада that only reads, and an адміністратор whose rights do not come from the roster.
- **Abuse cases:**
  - A stranger signs in with a valid Google account: refused before anything is stored (AC-09).
  - A ревізор sends a change past the page: refused for every operation of the contract (AC-10).
  - A server is left with the development sign-in on: it does not start (AC-22).
  - A failed check could print the database's address or password to a public log: only the error class is printed.
- **Security review:** run in PR #100 and #103 (their «Checks»); not run for PR #101, which changes no access rule.

## 7. Metrics / KPIs

N/A - no KPI and no baseline was recorded at the time.

## 8. Open questions

Deferred by the reviews of PR #100 and #103 unless said otherwise; owner of each: Andrii Opryshko.

- [ ] A Drive account changed during the very first upload leaves that file on the old Drive (known limit, repo ADR 0008). Default now: delete the document and upload it again. — due: [T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md)
- [ ] Two current голови are accepted. Default now: the form's hint says to change the previous one first. — due: TBD
- [ ] After a switch to the режим багатьох ОСББ, Google sessions of the board live up to 30 days, and approving a ревізор as голова reuses their entry. Default now: accepted. — due: TBD
- [ ] A refused Google account keeps its grant and an empty folder; the connect link shows a raw error on a refusal. Default now: accepted, older than this feature. — due: TBD
- [ ] An only ОСББ that is вимкнене cannot be enabled here. Default now: switch the режим багатьох ОСББ on for that step ([self-hosting](../../self-hosting.md)). — due: TBD
- [ ] Real Google sign-in, Drive and the account choice were not tried in PR #100 and #103; a later check is not recorded. — due: TBD
- [ ] Doc drift: `identity.board_only` and `identity.hosted_only` are in the code's registry but missing from the parent's §5.1. — due: TBD
- [ ] Doc drift: the live contract's shared refusal `MemberOrDisabled` lists what the адміністратор off the board may do without the requisites and the fund, which the code allows since PR #106. — due: TBD
- [ ] The parent's [T136](../association-onboarding/tasks/T136-set-up-the-association-in-the-browser.md) is `done` with its only DoD box unticked. — due: TBD

## 9. Migration plan

- Existing installation with one ОСББ: works without a manual step; the адміністратор needs no roster entry.
- Existing database with several: refused with the setting to switch on; no association data changes, though a direct start applies pending schema changes first.
- Protocol settings: the author becomes optional (migration 00063); existing revisions keep theirs. Going back is refused while a revision without an author exists, so none is lost silently.
- Rollout: PR #100, then #101 the hint, then #103 the browser setup, all merged 2026-12-27.

## 10. RBAC and state machine

### Roles and actions

| Role | Open the ОСББ | Read | People | Data, protocol settings | Storage | Protocols, documents |
|---|---|---|---|---|---|---|
| адміністратор off the board | ✓ once | ✓ | ✓ | ✓ | ✓ | ✗ |
| член правління (and голова) | ✗ | ✓ | ✓ | ✓ | ✓ | ✓ |
| ревізор | ✗ | ✓ | ✗ | ✗ | ✗ | ✗ |
| anyone else | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |

An адміністратор on the board has both rows. In a вимкнене ОСББ all of them keep only the registry and the downloads.

### States

- **Без ОСББ** — the перший запуск.
- **Відкрите** — the installation serves its ОСББ.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| Без ОСББ → Відкрите | адміністратор | in the browser or by the command, valid values | AC-01, AC-05 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| Відкрите → a second ОСББ | one installation, one ОСББ | AC-02, AC-19 |

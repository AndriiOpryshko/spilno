---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #100", "PR #101", "PR #103", "task-lead log self-hosted", "task-lead log installation-setup"]
feature_size: "M"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend, cli]
contexts: [identity, governance]
---

# Software Architecture Document — self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103, their code, the task-lead logs, repo ADR 0007 and 0008 and the [association-onboarding SAD](../association-onboarding/sad.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · reference context `services/core/internal/identity`

## 1. Introduction and goals

**Intent.** One installation serves one ОСББ by default, is opened and configured in the browser, and lets in only its адміністратор and the current roster.

**Top-3 quality goals** (scenarios in §10):

1. Exactly one ОСББ per installation, also under simultaneous openings.
2. Nobody writes beyond their role, whatever the page shows.
3. An update never replaces a working version with one that cannot serve the database.

**Stakeholders.** адміністратор (installs and configures), член правління (works), ревізор (reads); the owner approves.

## 2. Constraints

**Repo ADRs that bind this feature:** [0002 bounded contexts](../../adr/0002-bounded-contexts.md) · [0003 spec-first codegen](../../adr/0003-spec-first-codegen.md) · [0004 migrations and queries](../../adr/0004-migrations-and-queries.md) · [0006 one Google account](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md) (superseded in part by 0007).

**Technical:** `associations` has no RLS policy, so the id checked by the guard is the only protection of its update. Row-level security hides the board members of another association, also from a transaction that opens a new one.

**Organisational:** the variant with many associations must keep working; a merge deploys to the server, whose one ОСББ had to survive without manual steps.

**Regulatory / legal:** nothing new recorded; personal data as in [privacy.md](../../privacy.md).

## 3. Context and scope

The system boundary does not change: people use the web app, the core API uses Google for sign-in and Drive. New is who is let in and who configures. A context diagram would repeat the parent's §3.

| Actor or system | Type | Interaction |
|---|---|---|
| адміністратор | Person | opens and configures in the browser; may open by the command on the server |
| член правління, ревізор | Person | work or read by the roster |
| Deploy script | System | asks `api check` before it replaces the running version |
| Google | System (external) | sign-in and the storage consent |

## 4. Solution strategy

**Target surfaces:** `[backend-service, web-frontend, cli]`

1. **One code base, a mode set at start.** `SPILNO_HOSTED=true` keeps the old variant; without it one ОСББ is served. The mode reaches the web app as `hosted` of the session (repo ADR 0007).
2. **Access is one pure decision.** `domain.Decide` in `identity` weighs the посада, the адміністратор and the operation; the guard applies it to every association path, so a new write is closed by default (repo ADR 0007).
3. **The адміністратор is a grant from configuration, not a roster entry.** The roster is never asked about them, and records they save name no author (repo ADR 0007, 0008).
4. **One opening path for the browser and the command**, ordered by an advisory lock and checked again under it (repo ADR 0008).

## 5. Building block view

No new context. `identity` owns access and the association's row; `governance` owns the roster and the protocol settings.

| Context | New? | Owns here | Provides via module.go | Uses from others |
|---|---|---|---|---|
| identity | existing | `associations`, sign-in, storage connection | `SoleAssociation`, `OpenAssociation`, `Guard`, `AdmitRoster` | current entry and посада from governance |
| governance | existing | roster entries, `association_settings` | `CurrentMember`, `SeatFirstHead`, `MembershipsOf` | the actor from identity |

**Where things are**

| Part | Path |
|---|---|
| Access decision | `services/core/internal/identity/domain/access.go` |
| Guard, 404 of either mode | `services/core/internal/identity/guard.go` |
| The one association | `services/core/internal/identity/installation.go` |
| Opening and its lock | `services/core/internal/identity/open_association.go`, `adapters/postgres/open_association.go` |
| Mode, `api check`, `api open-association` | `services/core/cmd/api/main.go`, `cmd/api/open_association.go` |
| Посада rules | `services/core/internal/governance/app/roster.go` |
| Rights in the web app | `apps/web/src/features/identity/shell/use-rights.ts` |
| First run, hint | `apps/web/src/features/identity/shell/not-opened-page.tsx`, `admin-board-hint.tsx` |

## 6. Runtime view

**Flow 1: opening the ОСББ in the browser — covers AC-01, AC-02, AC-04**

```mermaid
sequenceDiagram
    actor A as адміністратор
    participant W as web
    participant I as identity
    participant D as db
    A->>W: name, ЄДРПОУ, address
    W->>I: open the association
    I->>D: is there an association already (sees the seeded row's board members)
    I->>I: trim and validate
    I->>D: begin, take the opening lock, check again
    I->>D: create the connected association, record it in the history
    I-->>W: the opened association
    W->>W: drop the cached memberships
    W-->>A: «Налаштування»
```

**Flow 2: a second opening at the same moment — covers AC-02**

```mermaid
sequenceDiagram
    participant X as browser opening
    participant C as command opening
    participant D as db
    X->>D: first check: none
    C->>D: first check: none
    X->>D: takes the opening lock, creates, commits
    C->>D: waits for the lock, checks again
    D-->>C: an association exists
    C-->>C: refused, nothing written
```

The first check stays although the second is under the lock: row-level security hides the seeded row's board members from the second.

**Flow 3: a change by a ревізор or the адміністратор off the board — covers AC-07, AC-10, AC-13, AC-14**

```mermaid
sequenceDiagram
    actor P as person
    participant G as identity guard
    participant R as governance roster
    participant H as handler
    P->>G: a change in an association
    G->>G: is it the адміністратор of this installation's association
    G->>R: current entry and посада today
    G->>G: decide by посада, адміністратор and operation
    alt allowed
        G->>H: run on the scoped transaction
        H-->>P: saved
    else refused
        G-->>P: board only, not a member, or disabled
    end
```

**Flow 4: signing in — covers AC-08, AC-09**

```mermaid
sequenceDiagram
    actor P as person
    participant S as identity sign-in
    participant R as governance roster
    P->>S: back from the provider with a verified address
    alt the адміністратор's address
        S-->>P: session
    else on a current roster
        S->>R: memberships of the address today
        S-->>P: session
    else nobody
        S-->>P: «Немає доступу», no account, no session
    end
```

**Flow 5: deploying over a database with several associations — covers AC-19, AC-22**

```mermaid
sequenceDiagram
    participant S as deploy script
    participant N as new version
    participant D as db
    S->>N: check
    N->>N: refuse an unsafe development sign-in
    N->>D: more than one association?
    alt more than one
        N-->>S: refused, names the setting
        S-->>S: stop, the running version stays
    else none or one
        S->>N: replace the running version
    end
```

### Coverage: AC → flows

| AC | Flow | Note |
|---|---|---|
| AC-01, AC-02, AC-04 | Flow 1, Flow 2 | |
| AC-03 | no flow | refused before Flow 1: by the guard in the режим багатьох ОСББ, by the handler for anyone else |
| AC-05 | Flow 2 | the command shares the path; the голова is seated on the same transaction |
| AC-06 | Flow 3 | then one update on the scoped transaction |
| AC-07, AC-10, AC-13, AC-14 | Flow 3 | |
| AC-08, AC-09 | Flow 4 | |
| AC-11, AC-12 | no flow | rules inside governance |
| AC-15 | no flow | web only |
| AC-16 | Flow 3 | the author is looked up, none is stored for the адміністратор |
| AC-17, AC-18 | [parent Flow 10](../association-onboarding/sad.md) | changed: the consent offers the account choice, the status says whether files exist |
| AC-19, AC-22 | Flow 5 | a direct start does the same check after the migrations |
| AC-20, AC-21 | no flow | the guard answers by the route before anything is read |

## 7. Deployment view

Reuses the core deployment unit. The deploy runs `api check` with the new image before it replaces the containers (`scripts/deploy-vps.sh`). In `infra/vps/compose.yaml` the setting is called `HOSTED`.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json; codes of PRD §5.1; a mode's missing part answers 404 before the session is read | `identity/domain/errors.go`, `guard.go` |
| Authorization | closed by default: the адміністратор off the board may run only named operations | `domain/access.go` |
| Isolation | scoped transactions; `associations` is guarded by the id | [ADR-0003 of the parent](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md) |
| Concurrency | advisory lock at the opening; the last save wins on a correction | repo ADR 0008 |
| Logging | a database failure is logged by its SQLSTATE; `api check` prints no connection details | `cmd/api/open_association.go`, `guard.go` |
| i18n | UI in Ukrainian, texts in `uk.ts` | repo convention |

## 9. Architecture decisions

| # | Decision | Status | Section |
|---|---|---|---|
| [0007](../../adr/0007-one-association-per-installation-by-default.md) | One installation serves one association by default | accepted | §4, §7 |
| [0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md) | The admin configures the installation in the browser | accepted | §4, §6 |
| [parent 0007](../association-onboarding/adr/0007-enforce-a-disabled-association-as-read-only-in-the-identity-middleware.md) | A disabled association is read-only in the middleware | accepted | §6 Flow 3 |
| [parent 0008](../association-onboarding/adr/0008-let-a-board-member-connect-the-association-storage-in-the-web-app.md) | A board member connects the storage in the web app | accepted | §6 coverage |

Later: [0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md) and [0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) amend 0008.

## 10. Quality requirements

**QG-1. One association**
- **When:** two browser and two command openings wait in the database at once.
- **Then:** exactly 1 succeeds and 1 association is stored.
- **How verify:** `TestConcurrentOpeningsMakeOneAssociation`.

**QG-2. No write past the role**
- **When:** a ревізор or the адміністратор off the board calls every association-scoped operation of the contract.
- **Then:** every write outside the адміністратор's named operations is refused.
- **How verify:** `TestInstallationRefusesEveryWriteOfAnAuditorAndTheAdmin`.

**QG-3. A refused update changes nothing**
- **When:** the new version meets several associations.
- **Then:** the check fails without migrating and the old version keeps running.
- **How verify:** `TestCheck`; the deploy itself was run by hand in PR #100, no automated test.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| Account change during the very first upload | Medium | lock in [T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md) | Andrii Opryshko |
| Going back past PR #100 gives a ревізор the board's rights | Medium | end their terms first (task-lead log) | Andrii Opryshko |
| Approving a ревізор as голова after a switch of the mode reuses the entry | Low | deferred in PR #100 | Andrii Opryshko |
| The choice of the account by mode in `run()` has no test | Low | both prompts are tested in `consent_test.go` | Andrii Opryshko |

**Accepted debt:** two variants share the code.

## 12. Glossary

| Term | Meaning |
|---|---|
| Domain terms | [CONTEXT](./CONTEXT.md#glossary) |
| Seeded row | the test association of migration 00004; it does not count until it has a ЄДРПОУ or board members |
| Opening lock | the transaction-level advisory lock that orders openings |

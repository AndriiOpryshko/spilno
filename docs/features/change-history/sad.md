---
status: Draft
skill: ao-architecture
retrospective: true
sources: ["PR #112", "docs/adr/0010", "docs/features/association-onboarding/sad.md (Flow 14)", "task-lead log, plan.md, review.md"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [governance, identity, finance]
---

# Software Architecture Document — change-history

> Written after the feature shipped, from PR #112, its code and [association-onboarding SAD](../association-onboarding/sad.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) · reference context `services/core/internal/governance`

## 1. Introduction and goals

**Intent.** The board, the адміністратор and the ревізор read who changed the association's settings and documents in the last 3 years, with the old and new values (PRD §1).

**Top-3 quality goals** (scenarios in §10):

1. Integrity — a change and its entry commit together, and an entry cannot be altered.
2. Isolation — one association never sees another's entries.
3. Confidentiality — no value and no secret leaves through a log, an error or a record.

**Stakeholders.**

| Role | Interest | Sign-off? |
|---|---|---|
| член правління, адміністратор | trace a change | No |
| ревізор | check changes alone | No |
| Product owner | scope, retention | tried it on a stand, merged PR #112 |

## 2. Constraints

**Technical:** Go modular monolith, Postgres 18 with row-level security, React 19 ([repo ADRs](../../adr/)).

**Rules that shaped it:** contexts meet only through `module.go`; no triggers and no `CHECK` on business rules ([`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)); no personal data in logs; one OpenAPI contract.

**Organisational:** no background worker exists. The server updates itself after a merge, so nothing may need a manual step.

**Regulatory / legal:** personal data kept for 3 years, described in [privacy](../../privacy.md).

## 3. Context and scope

The feature adds no external system. Google appears only as the source of the storage account's address. People reach the history through the web app; the trust boundary is the identity guard (session, roster, association). A C4 context diagram would show nothing new.

## 4. Solution strategy

**Target surface(s):** `[backend-service, web-frontend]`

1. **Show what is already stored, record only what leaves no trace.** The roster, the protocol settings, cards and uploads are append-only rows with an author. Only association data, requisites, fund, storage, templates and deletions go to the new table.
2. **governance owns the history.** It already owns most of the sources, so the list is one query of one context.
3. **Other contexts write through a function.** `cmd/api` hands governance's `RecordChange` to identity and finance; it runs on the transaction of the save.
4. **Retention without a worker.** Expired records go with the next record and at the start of the API; the query never returns them.
5. **One tab in the settings**, read again on every opening.

Reasons and rejected alternatives: [ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md).

## 5. Building block view

| Context | New? | Owns | Provides via module.go | Uses from others |
|---|---|---|---|---|
| governance | existing | `change_records`; the versions of the roster, protocol settings, uploads and cards | `RecordChange`, `PurgeHistory` | — |
| identity | existing | association data, requisites, storage connection | `RecordChanges` (takes the function), `AssociationIDs` | governance: `RecordChange` |
| finance | existing | the fund | `Config.RecordChange` (takes the function) | governance: `RecordChange` |

```mermaid
flowchart LR
    web["web: tab «Історія»"] -->|listChangeHistory| gov
    subgraph core["Core API"]
        main["cmd/api: serveContexts, purgeHistory"]
        idn["identity: data, requisites, storage"] -->|RecordChange| gov["governance: HistoryService"]
        fin["finance: fund"] -->|RecordChange| gov
        main -->|PurgeHistory at start| gov
    end
    gov --> rec[("change_records")]
    gov -->|reads versions| ver[("roster, settings, uploads, cards")]
```

- `app/history.go`: `Record` compares and stores, `Forget` copies before a deletion, `List` pages, `Purge`.
- `ports.Forget`: every repository that deletes documents must take it, so a new way to delete them cannot skip it silently.
- `domain.ChangeFields`: the fields an entry may name, in the order shown; a test holds it equal to the contract's enum.

## 6. Runtime view

**Flow 1: a save and its entry — covers AC-01, AC-03, AC-04, AC-05, AC-07**

```mermaid
sequenceDiagram
    actor M as член правління or адміністратор
    participant W as web
    participant C as identity or finance
    participant G as governance
    participant D as db
    M->>W: save
    W->>C: new values
    Note over C,D: one transaction of the association
    C->>D: lock the association or fund, read the old values
    C->>D: write the new values
    C->>G: record the change (old, new)
    alt nothing differs
        G-->>C: nothing written
    else something differs
        G->>D: read the author's name on the roster
        G->>D: insert the record, delete expired ones
    end
    C-->>W: saved
```

A template is saved by governance itself and is guarded by its revision instead of a lock.

**Flow 2: a deletion or a split — covers AC-06**

```mermaid
sequenceDiagram
    actor M as член правління
    participant G as governance
    participant D as db
    M->>G: delete the document or справа, or split the file
    Note over G,D: one transaction of the association
    G->>D: lock the versions, look for uses
    alt still used by a protocol, a template or the fund
        G-->>M: refused, no entry
    else free
        G->>D: read uploads and card changes of the last 3 years
        G->>D: copy them into the history, same ids, times and authors
        G->>D: add one «deleted» record per document
        G->>D: delete the rows
        G-->>M: deleted
    end
```

**Flow 3: reading, and a failed next page — covers AC-02, AC-08, AC-08b, AC-09, AC-10, AC-11**

```mermaid
sequenceDiagram
    actor R as ревізор
    participant W as web
    participant I as identity guard
    participant G as governance
    participant D as db
    R->>W: open «Історія»
    W->>I: first page
    alt no session, off the roster, вимкнене ОСББ or hosted
        I-->>W: refused
    else may read
        I->>G: list, in the association's transaction
        G->>D: records and versions, newest first, last 3 years
        G-->>W: 20 entries and a cursor
    end
    R->>W: «Показати ще»
    W->>I: next page
    I--xW: the read fails
    W-->>R: loaded entries stay, «Спробувати ще»
```

### Coverage: AC → flows

| AC | Realized by |
|---|---|
| AC-01, AC-03, AC-04, AC-05 | Flow 1 |
| AC-06 | Flow 2 |
| AC-07 | Flow 1 (purge) and Flow 3 (not listed); also at the start of the API |
| AC-02, AC-08, AC-08b, AC-09, AC-10, AC-11 | Flow 3 |
| AC-12, AC-13 | no flow: texts and marks in the web app |

## 7. Deployment view

No new process, queue or storage. The migration runs with the start of the API, and then `purgeHistory` goes over every association; a failure is logged and the API starts anyway.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | existing identity codes; 422 without a code for a bad cursor | PRD §5.1 |
| Authorization | read: anyone on the roster and the адміністратор; self-hosted only | `internal/identity/guard.go`, `selfHostedOnly` |
| Isolation | forced row-level security, and every query branch filters by itself | [CONTEXT](./CONTEXT.md) |
| Immutability | `UPDATE` revoked; a restrictive policy lets a delete reach only expired rows | [data model](./data-model.md) |
| Values | strings; money in kopiyky, areas in hundredths; formatted only in the web app | `ChangeHistoryValue` in the contract |
| Personal data | no value in a log or an error | `app/history.go` |
| Pagination | existing cursor over time and id | contract `Limit`, `Cursor` |

## 9. Architecture decisions

No ADR of its own. The decisions live in:

| ADR | Decision | Status |
|---|---|---|
| [repo 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) | keep the history of changes in governance | accepted |
| [repo 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md), [repo 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md) | what the admin edits, where requisites and fund live; «no history» amended by 0010 | accepted |
| [board-protocol 0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md) | the document library; amended: a deletion copies its changes first | accepted |
| [association-onboarding 0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md) | isolation by row-level security | accepted |

## 10. Quality requirements

**QG-1. Integrity**
- **When:** a save fails, changes nothing, or meets another save.
- **Then:** no entry, no entry, and one entry per real change in the order of writing.
- **How verify:** `TestRecordChange`, `TestConcurrentRequisitesSavesChain`, `TestHistoryListsInTheOrderOfWriting`.

**QG-2. Isolation**
- **When:** a person on two rosters reads one history.
- **Then:** nothing of the other association.
- **How verify:** `TestHistoryIsOneAssociations`.

**QG-3. Confidentiality**
- **When:** the storage is connected or a value cannot be recorded.
- **Then:** no secret in the record, no value in the error.
- **How verify:** `TestHistoryOfTheStorage`, `TestRecordChange`.

Latency: TBD, not measured.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| A new save path that does not call `RecordChange` is missing with no signal | Medium | review; none automatic | Andrii Opryshko |
| A renamed field makes old records lose it | Low | keep the old key (ADR 0010) | Andrii Opryshko |
| Expired records stay while nothing changes and nothing restarts | Low | a job when the worker exists | Andrii Opryshko |
| Known gaps of the list and the cursor | Low | PRD §8 | Andrii Opryshko |

## 12. Glossary

| Term | Meaning |
|---|---|
| історія змін, запис історії, автор зміни, строк історії | [CONTEXT](./CONTEXT.md) |
| recorded | an entry from `change_records`, which holds changed fields only; other entries are computed from two versions |
| purge | the deletion of records older than 3 years |

---
status: Draft
skill: ao-architecture
retrospective: true
sources: ["PR #95", "PR #97", "board-protocol ADR-0019", "board-protocol sad.md"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [governance]
---

# Software Architecture Document — document-library

> Written after the feature shipped, from PR #95, its code and [board-protocol ADR-0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [parent SAD](../board-protocol/sad.md) · repo ADRs [`docs/adr/`](../../adr/)

The parent SAD has no section or flow for the library, so §5 and §6 below are the only description of it.

## 1. Introduction and goals

**Intent.** The board keeps each document once, with its versions, and trusts only sums a person confirmed (PRD §1-§2).

**Top-3 quality goals** (§10):
1. Integrity of the card — no saved revision is edited, and two people never overwrite each other.
2. Isolation — nothing of one association is visible to another.
3. No lost files — a recorded document always has its file.

| Role | Interest | Sign-off? |
|---|---|---|
| член правління | uploads, fills in, confirms, deletes | No |
| ревізор | reads | No |
| Andrii Opryshko | product owner, decider of ADR-0019 | Yes, on ADR-0019 only |

## 2. Constraints

- **Technical:** Go core with chi, oapi-codegen strict server, sqlc and pgx; Postgres 18; React 19 with a generated client.
- **Repo ADRs:** [0002](../../adr/0002-bounded-contexts.md), [0003](../../adr/0003-spec-first-codegen.md), [0004](../../adr/0004-migrations-and-queries.md), [0007](../../adr/0007-one-association-per-installation-by-default.md).
- **Conventions:** `CLAUDE.md`: scoped data through `db.InAssociation`, money in minor units, no personal data in logs.
- **Existing data:** справи with documents were live, and decision values cite document rows (ADR-0019, Context).
- **Regulatory:** documents may hold personal data ([privacy.md](../../privacy.md)).

## 3. Context and scope

The only outside system is the association's Google Drive, which holds the file bytes. Everything else is in Postgres.

| Actor or system | Type | Interaction |
|---|---|---|
| член правління | Person | uploads, fills in, confirms, deletes |
| ревізор, адміністратор off the board | Person | read |
| Google Drive | System (external) | stores the files, moves deleted ones to the trash |

C4 diagrams: N/A - the containers are those of the parent SAD §3 and §5; the feature adds none.

## 4. Solution strategy

**Target surface(s):** `[backend-service, web-frontend]`

1. **A version stays a `case_documents` row and its справа becomes optional.** No row is copied and every foreign key stays valid (ADR-0019, option 1).
2. **The card is append-only.** Every save and confirmation is a full new row; `UNIQUE (document_id, revision)` is the concurrency guard.
3. **The state of the sums is computed in one place.** `domain.DocumentCard` decides it in Go; the result is stored on the revision so that the list can filter by it.
4. **Storage calls stay outside transactions.** The guard's check transaction ends first; the service then opens its own around the Drive call.
5. **The preview is built in the browser** from a `blob:` URL typed by the media type the server sniffed; the API still serves only attachments.

## 5. Building block view

The feature extends `governance`; it adds no context.

| Context | New? | Owns | Provides via module.go | Uses |
|---|---|---|---|---|
| `governance` | existing | document versions, card revisions, files | whether a document exists and can be held (for the фонд, PR #106) | its own roster and storage resolver |
| `identity` | existing | access decisions | the guard in front of every operation | — |

| Part | Where |
|---|---|
| Card rules: limits, confirmation carried or dropped, стан сум | `services/core/internal/governance/domain/document_card.go` |
| Use cases: list, get, upload, save, confirm, delete | `services/core/internal/governance/app/documents.go` |
| Upload checks, orphan clean-up, trash, shared with справи | `services/core/internal/governance/app/cases.go` |
| Storage of versions and cards | `services/core/internal/governance/adapters/postgres/documents.go`, `queries/documents.sql` |
| HTTP | `services/core/internal/governance/adapters/http/documents.go` |
| Unknown outcome of a commit | `services/core/internal/platform/db/db.go`, `ErrCommitUnknown` |
| Screens | `apps/web/src/features/governance/documents/` |

## 6. Runtime view

**Flow 1: Upload a document or a new version — AC-01, AC-02, AC-03, AC-05, AC-06, AC-20**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant F as Google Drive
    participant D as db
    M->>W: Chooses a file
    W->>G: Upload, with the replaced version if any
    G->>D: Check membership, the replaced version, the file (transaction 1)
    alt The file is refused, or the version is already replaced
        G-->>W: file_invalid or document_superseded, nothing stored
    else Accepted
        G->>F: Store the bytes, no transaction open
        F-->>G: File id, revision, checksum
        G->>D: Lock the replaced version, check it again, write file, version and copied card (transaction 2)
        alt Someone replaced it meanwhile
            G->>F: Remove the uploaded file
            G-->>W: document_superseded
        else Outcome of the commit is unknown
            G->>G: Keep the file, log its storage id
            G-->>W: Failure
        else Written
            G-->>W: The document with its card
        end
    end
```

**Flow 2: Save the card and confirm its sums — AC-07, AC-08, AC-09, AC-10, AC-11, AC-12**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: Types the sum, ticks «У сумі є ПДВ 20%»
    W->>W: Splits ПДВ out of the sum
    M->>W: «Зберегти»
    W->>G: Card with the revision the person saw
    G->>D: Lock the version, read the latest card
    alt Another revision is current
        G-->>W: document_card_conflict, typed values stay on screen
    else A field is broken
        G-->>W: Every broken field at once
    else Accepted
        G->>D: Append a revision, unchanged sums keep their confirmation
        G-->>W: The card, «Перевірте суми»
        M->>W: «Підтвердити»
        W->>G: Confirm all sums of that revision
        G->>D: Append a revision with who and when
        G-->>W: The card, «Підтверджено» if the sums add up
    end
```

**Flow 3: Delete a document — AC-17, AC-18, AC-19**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    participant F as Google Drive
    M->>W: «Видалити» and confirms
    W->>G: Delete, by any version
    G->>D: Lock every connected version until no new one appears
    G->>D: Look for items, values, turns, templates, справи and the фонд
    alt Something rests on it
        G-->>W: document_in_use, nothing removed
    else Free
        G->>D: Copy the changes to the history, delete cards, versions, files rows
        G->>F: Move the files to the trash
        opt Drive does not answer
            G->>G: Log the ids, the document stays deleted
        end
        G-->>W: Deleted
    end
```

### Coverage: AC → flow

| AC | Flow | Kind |
|---|---|---|
| AC-01, AC-05 | Flow 1 | flow |
| AC-02, AC-03, AC-06, AC-20 | Flow 1 | branch; storage not connected is refused before transaction 1, an unreachable one as `storage_unavailable` |
| AC-04, AC-15 | — | read of the latest versions by one query, no diagram |
| AC-07, AC-09, AC-10, AC-11 | Flow 2 | flow |
| AC-08, AC-12 | Flow 2 | branch |
| AC-13, AC-14 | — | the guard of `identity` in front of every flow (`services/core/internal/identity/guard.go`) |
| AC-16 | — | download of the file, then a `blob:` URL in the browser |
| AC-17 | Flow 3 | flow |
| AC-18, AC-19 | Flow 3 | branch |

## 7. Deployment view

N/A - reuses the core process, the database and the association's Drive. No new settings (PR #95). Library uploads go
to `spilno/Документи/`; a new version of a справа document stays in the folder of its справа.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json, codes of PRD §5.1 | `internal/governance/domain/errors.go` |
| Authorization | the guard decides per operation; the service also needs a current roster entry to write | `identity/domain`, `app/cases.go` `currentMember` |
| Isolation | `association_id` in every query, row-level security forced | [ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md), migrations 00045, 00054 |
| Concurrency | row lock on the version, then the check; `card_revision` in every write | `app/documents.go` `changeCard`, `record` |
| Immutability | `UPDATE` on card revisions is revoked from the app role | migration 00054 |
| Search | case-insensitive «contains», both sides compared as NFC | `queries/documents.sql` `ListLibraryDocuments` |
| Files | type sniffed from the content, attachment only | [ADR-0005](../board-protocol/adr/0005-store-files-in-association-owned-google-drive-folder.md) |
| Logs | ids and codes only | `TestLibraryLogsNoPersonalData` |

## 9. Architecture decisions

No ADR was written for this folder; the decisions live in the parent and are linked, not copied.

| # | Decision | Status | Section |
|---|---|---|---|
| [0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md) | Start from the protocol and keep documents in an association library | Accepted, amended 2026-12-27 and 2026-12-28 | §4, §5 |
| [0005](../board-protocol/adr/0005-store-files-in-association-owned-google-drive-folder.md) | Store files in the association's Google Drive; amended by 0019 (folder, preview) | Accepted | §3, §7 |
| [0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) | Scope owned rows to one association | see the ADR | §8 |
| [repo 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) | Keep the history of changes, also of deleted documents | see the ADR | §6 Flow 3 |

Not recorded in an ADR: keeping the file when the outcome of a commit is unknown (PR #95, commit `e9d62cb`).

## 10. Quality requirements

**QG-1. Integrity of the card** — **When** two people save one card at once, **then** exactly one succeeds. **Verify:** `TestConcurrentCardSaves`, `TestStaleDocumentCardIsRefused`.

**QG-2. Isolation** — **When** a person asks for another association's document, **then** the answer equals that for a missing one. **Verify:** `TestLibraryIsIsolatedBetweenAssociations`.

**QG-3. No lost files** — **When** the answer to a commit is lost, **then** the file stays. **Verify:** `TestUploadKeepsTheFileWhenTheCommitOutcomeIsUnknown`.

**Latency:** parent PRD §6 gives p95 ≤ 3 s for a 20 MB upload; no measurement for the library is recorded. The list has no target (PRD §8).

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| The name `case_documents` no longer says what it holds (ADR-0019) | Low | accepted; renaming takes a three-step migration | Andrii Opryshko |
| Search has no text index and scans the association's documents | Low now | keyset pages bound the answer, not the scan | Andrii Opryshko |
| Rollback is refused once a library document exists | Medium | dump before the release (PR #95) | Andrii Opryshko |
| A file kept after an unknown commit, or not removed after a failure, needs a person to look at the log | Low | the storage id is logged as an error | Andrii Opryshko |
| No test puts `deleteDocument` through the guard's list of operations with outside calls (`middleware_outside_io_test.go`) | Low | the entry is in `guard.go`; see [test plan](./test-plan.md) | Andrii Opryshko |
| Mobile browsers may not show a PDF inside a page (ADR-0019) | Low | message and download link | Andrii Opryshko |

## 12. Glossary

Domain terms: [CONTEXT.md](./CONTEXT.md).

| Term | Meaning |
|---|---|
| card revision | one full stored state of the картка; the highest number is current |
| superseded | the technical name of замінена версія |
| outside-IO operation | an operation that the guard runs after its own transaction, because it calls an outside service |

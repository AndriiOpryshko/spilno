---
status: Draft
skill: ao-architecture
retrospective: true
sources: ["PR #99", "PR #105", "PR #108", "PR #111", "PR #112", "task-lead log"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [governance]
---

# Software Architecture Document — document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · parent [SAD](../board-protocol/sad.md)

## 1. Introduction and goals

**Intent.** A член правління gets the card of a document filled in from the document itself, and a PDF with several documents
becomes several documents. A person accepts every value (PRD §1–§2).

**Top-3 quality goals** (scenarios in §10):

1. Nothing unaccepted: a model's value reaches no card, чернетка or PDF by itself.
2. A split loses nothing: it is complete or did not happen.
3. An uploaded file is hostile input: it can neither stop the API nor leak through a log.

**Stakeholders.** член правління: reads, saves, splits. ревізор: sees the result. The admin of an installation: owns the key and its cost.

## 2. Constraints

**Technical:** Go modular monolith, chi, oapi-codegen, sqlc with pgx, goose, Postgres 18; React 19 with generated hooks. Added by this feature:
`google.golang.org/genai` and `github.com/pdfcpu/pdfcpu`, each importable by one adapter only (`services/core/.golangci.yml`).

**Repo ADRs that bind it:** [0002](../../adr/0002-bounded-contexts.md) contexts · [0003](../../adr/0003-spec-first-codegen.md) contract first ·
[0004](../../adr/0004-migrations-and-queries.md) goose and sqlc · [0007](../../adr/0007-one-association-per-installation-by-default.md) the ревізор changes nothing.

**Organisational:** no deadline or budget recorded. **Legal:** the file may hold personal data; only a paid Gemini key is acceptable, and spilno
cannot verify it ([privacy.md](../../privacy.md)).

## 3. Context and scope

The trust boundary is crossed twice: a file goes out to Gemini on a press, and an answer comes back as untrusted data.

| Actor or system | Type | Interaction |
|---|---|---|
| член правління | Person | asks for a reading, checks, saves, splits |
| Google Gemini API | System (external) | gets the bytes and media type of one file, returns fields by a JSON schema; no tools |
| Google Drive | System (external) | keeps the files; gives the original, stores the parts, trashes the original |

A context diagram would repeat this table; the containers are in §5.

## 4. Solution strategy

**Target surface(s):** `[backend-service, web-frontend]`

1. **Read in the request, not in a worker.** One person waits for one document for seconds (ADR-0021).
2. **A reading is a record of its own.** The form copies it, a person's save creates the card revision and names the reading (ADR-0021).
3. **Checks are deterministic.** The model returns sums as printed strings; `domain` reads them or refuses, and drops any value a hand-typed card would not accept.
4. **Cut by pages into real documents.** After a split nothing else has to know that the file was one (ADR-0022).
5. **Parse PDFs in a child process** of the same binary, with limits and no environment (ADR-0022).
6. **UI:** the reading panel and the split offer live on the document page; the window after a split is a route of its own that uses the ordinary operations of one document.

## 5. Building block view

The feature extends `governance`; no new context.

| Context | New? | Owns | Provides via module.go | Uses from others |
|---|---|---|---|---|
| governance | existing | `document_readings`, `document_reading_parts`, `document_card_revisions.reading_id` | `WithReader`, `NewGeminiReader`, `NewDevReader`, `RunPDFCommand` | the storage connection and the access guard of `identity` |

```
services/core/internal/governance/
├── domain/document_reading.go     printed sums, checks of a proposal, parts, page ranges
├── app/readings.go, app/split.go  the use cases
├── ports/reader.go, ports/pages.go
├── adapters/gemini/               the only importer of the SDK
├── adapters/pdfpages/             the only importer of pdfcpu; parent and child side
├── adapters/readerfake/           the reader of development, e2e and CI
├── adapters/http/documents.go
└── adapters/postgres/queries/documents.sql
apps/web/src/features/governance/documents/  reading.tsx, split.tsx, split-window.tsx
```

```mermaid
C4Container
    title document-reading — Containers
    Person(member, "член правління")
    System_Boundary(sys, "spilno") {
        Container(web, "Web client", "React", "card form, split offer, window after a split")
        Container(api, "Core API, governance", "Go", "readings, splits, checks")
        Container(pdf, "api pdf-pages", "Go child process", "counts and cuts pages: 768 MB, 10 s, no environment")
        ContainerDb(db, "Database", "Postgres", "readings, parts, cards")
    }
    System_Ext(gemini, "Google Gemini API", "reads one file")
    System_Ext(drive, "Google Drive", "files of the association")
    Rel(member, web, "uses", "HTTPS")
    Rel(web, api, "calls", "OpenAPI, JSON")
    Rel(api, db, "reads and writes", "SQL")
    Rel(api, drive, "takes, stores, trashes files", "HTTPS")
    Rel(api, gemini, "one file on a press", "HTTPS")
    Rel(api, pdf, "file on stdin, answer on stdout")
```

## 6. Runtime view

**Flow 1: read, check, save** — covers AC-01–AC-05, AC-07, AC-10, AC-11

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    participant F as Google Drive
    participant A as Gemini
    M->>W: «Заповнити з документа»
    opt the form has values
        W->>M: «Замінити всі» or «Лише порожні»
    end
    W->>G: read the document
    G->>D: transaction 1: member, version, limits, reading started
    G->>F: take the file, check its digest
    G->>A: the file and the schema of the answer
    A-->>G: a list of documents as printed
    G->>G: check every value, read the sums
    G->>D: transaction 2: reading succeeded
    G-->>W: the document with its reading
    alt one document
        W->>M: the form filled and marked, nothing saved
        M->>W: «Зберегти»
        W->>G: save the card with the reading's id
        G->>D: a new card revision, sums not confirmed
    else several documents
        W->>M: the form as it was, the documents with their pages
    end
```

**Flow 2: a reading that fails or loses its document** — covers AC-06, AC-08, AC-09, AC-15, AC-19

```mermaid
sequenceDiagram
    participant W as web
    participant G as governance
    participant D as db
    participant A as Gemini
    W->>G: read the document
    alt not a current member, a running reading, over the limit, storage not connected
        G-->>W: refused, nothing sent
    else let through
        G->>D: reading started
        G->>A: the file
        alt a limit or an outage
            A-->>G: 429, 500 or 503
            G->>A: once more, if time is left
        end
        A-->>G: an error, or nothing readable
        G->>D: reading failed with a fixed word
        G-->>W: the reason, the form keeps everything
    end
    Note over G,D: the client may leave, the work goes on
    Note over G,D: a document deleted meanwhile took its reading with it
```

**Flow 3: split** — covers AC-12–AC-16

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant P as pdf-pages
    participant F as Google Drive
    participant D as db
    M->>W: check the borders, «Розділити»
    W->>G: split with the reading, the card revision and the pages
    G->>D: check everything, store nothing yet
    G->>F: take the original
    loop each part
        G->>P: cut the pages
        P-->>G: a new PDF
        G->>F: store it
    end
    G->>D: one transaction: check again, new documents, copied readings, links of чернетки, delete the original
    alt recorded
        G->>F: original to the trash
        G-->>W: the new documents
    else refused or failed
        G->>F: remove the new files
        G-->>W: the reason, the original is whole
    end
```

If the answer to the COMMIT is lost, no file is removed and the ids are logged (`TestSplitKeepsTheFilesWhenTheCommitOutcomeIsUnknown`).

**Flow 4: one press for all new documents** — covers AC-17, AC-18

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    M->>W: «Зберегти картки й підтвердити суми»
    W->>W: check every field, send nothing if one is broken
    loop each document
        W->>G: save the card
        G-->>W: its new revision
        opt the sums add up
            W->>G: confirm the sums of that revision
        end
    end
    W->>M: what is done, and each refusal at its document
```

### Coverage: US/AC → flows

| US | AC | Flow |
|---|---|---|
| US-01 | AC-01, AC-02, AC-04, AC-05, AC-10 | 1 |
| US-01 | AC-09 | 2 |
| US-02 | AC-03 | 1 |
| US-03 | AC-07 | 1, 2 |
| US-03 | AC-06, AC-08, AC-19 | 2 |
| US-03 | AC-15 | 2, 3 |
| US-04 | AC-11 | 1 |
| US-04 | AC-12, AC-13, AC-14, AC-16 | 3 |
| US-05 | AC-17, AC-18 | 4 |

## 7. Deployment view

No new container. The PDF child is the API binary run again and needs up to 768 MB for a moment. On a stop the API waits up to 90 s for a running
reading or split (`cmd/api/main.go`; `stop_grace_period: 100s` in `infra/vps/compose.yaml`). Settings: `GEMINI_API_KEY` (empty: reading is off),
`GEMINI_MODEL` (default `gemini-3.8-flash`), `SPILNO_DEV_READER` (a fake, only on localhost and never beside a key). `api check` refuses bad
reader settings before a deploy.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json with the codes of PRD §5.1; provider failures become a fixed class first | `ports/reader.go`, `app/proposals.go` `modelFailed` |
| Authorization | the board only; both operations run outside the guard's transaction | `internal/identity/guard.go` |
| Isolation | explicit filter and forced RLS | parent ADR-0015 |
| Concurrency | the document is locked first, then its protocols in id order; an advisory lock counts the limit | `app/split.go`, `documents.sql` |
| Optimistic guard | `card_revision` on a save and on a split | parent AC-51 |
| Money | integer kopiyky, read from a printed string without a float | `domain.ParsePrintedAmount` |
| Logs | ids, class, duration, tokens, model | ADR-0021 «Logs» |
| Tests | no test or CI job reaches Gemini | [test-plan](./test-plan.md) |

## 9. Architecture decisions

No ADR of its own; the decisions stay with the parent. I / C / A / D: irreversible, crosses a context, has alternatives, touches the database.

| # | Decision | Status | Section | I / C / A / D |
|---|---|---|---|---|
| [0021](../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md) | Read a document in the request and save only what a person accepts | Accepted | §4, §6 | – / – / ✓ / ✓ |
| [0022](../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md) | Split a file that holds several documents by pages | Accepted | §4, §6 | – / – / ✓ / ✓ |
| [0004](../board-protocol/adr/0004-use-gemini-api-for-document-reading-and-drafting.md) | Use the Gemini API behind a port; amended by 0021 | Accepted | §3 | parent |
| [0006](../board-protocol/adr/0006-run-background-work-in-worker-via-river-queue.md) | Background work goes to a worker; amended by 0021, a reading is not a job | Accepted | §4 | parent |

## 10. Quality requirements

**QG-1. Nothing unaccepted** — **When** a reading finishes, **then** the card and every чернетка are unchanged. **Verify:** `TestReadingIsAProposalUntilSaved`.

**QG-2. A split loses nothing** — **When** any step fails, two splits meet, or a writer works at the same time, **then** the original is whole or the split is
complete. **Verify:** `TestSplitDocumentFailures`, `TestSplitTwiceAtOnce`, `TestSplitAgainstWritersAtOnce`.

**QG-3. Bounded time and memory** — **When** a hostile PDF is uploaded, **then** it is refused within 10 s a call and 768 MB, and the API goes on.
**Verify:** `TestHostileFiles`, `TestMemoryBombs`, `TestRunBoundsTheChild`.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| Accuracy on real documents is unknown | High | a person saves and confirms; the comparison test exists and was not run | Andrii Opryshko |
| A careless «Зберегти» accepts a wrong number, date or counterparty | Medium | the mark «Заповнила модель», the document beside the form | Andrii Opryshko |
| A bad file is recognised by two phrases of Google, not verified | Low | any other wording is shown as a refused request | Andrii Opryshko |
| The key may be of an unpaid project | Medium | documentation only | the admin |

**Accepted debt:** the deferred findings of the [review](../board-protocol/_review/review-2026-12-27-t47.md); open ones are in PRD §8.

## 12. Glossary

Domain terms: [CONTEXT.md](./CONTEXT.md). Technical:

| Term | Meaning |
|---|---|
| reading | a row of `document_readings`, прочитання |
| part | a row of `document_reading_parts`, частина файлу |
| class | the fixed word for why a reading failed |

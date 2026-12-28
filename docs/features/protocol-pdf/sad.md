---
status: Draft
skill: ao-architecture
retrospective: true
sources: ["PR #109", "board-protocol sad", "board-protocol ADR-0024", "board-protocol T49"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
prd: "PRD.md"
target_surfaces: [backend-service, web-frontend]
contexts: [governance, identity]
stage: "05"
ticket: "https://github.com/AndriiOpryshko/spilno/pull/109"
---

# Software Architecture Document — protocol-pdf

> Written after the feature shipped, from PR #109, its code and the parent [sad](../board-protocol/sad.md), [ADR-0024](../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md) and [T49](../board-protocol/tasks/T49-protocol-number-pdf-and-vote.md).

## 1. Introduction and goals

**Intent.** The board votes on a stored PDF of its protocol and then signs a numbered one with the same content ([PRD §1-§2](./PRD.md)).

**Top-3 quality goals** (scenarios in §10):

1. Integrity — what was voted on is what is signed.
2. Consistency — the number, the date, the state and the PDF change together or not at all.
3. Isolation — nobody numbers, reads or votes on another association's protocol.

**Stakeholders.** член правління (makes, votes, signs), ревізор and адміністратор (read), Tech lead (approval: N/A - not recorded at the time).

## 2. Constraints

**Technical:** the repo's stack ([repo ADR 0004](../../adr/0004-migrations-and-queries.md) for goose and sqlc); `codeberg.org/go-pdf/fpdf` with Liberation Serif built into the binary (added here, ADR-0024). The API closes a request's reading after 60 s (`cmd/api/main.go`).

**Conventions:** `CLAUDE.md`: contexts meet only through `module.go`; only `adapters/pdf` may import fpdf (depguard rule `fpdf-in-adapter`).

**Organisational:** effort and deadline: N/A - not recorded at the time.

**Regulatory / legal:** the PDF and the зафіксований зміст hold personal data ([privacy.md](../../privacy.md)).

## 3. Context and scope

The files are stored in the association's own Google Drive; spilno keeps the rows. Everything else happens inside the core API.

| Actor or system | Type | Interaction |
|---|---|---|
| член правління | Person | makes the PDF, votes, finishes, corrects, returns |
| ревізор, адміністратор not on the board | Person | read |
| Google Drive | System (external) | keeps every PDF; a rollback in the database does not undo an upload |
| Gemini | System (external) | may ask for a sum in words inside a text proposal; never sees a PDF |

## 4. Solution strategy

**Target surfaces:** `[backend-service, web-frontend]`

1. **The PDF is made in the request.** No queue and no «rendering» state; a page either shows the new state or the old one (ADR-0024).
2. **Print and upload outside any transaction, record in one.** Read → lay out → upload → lock, read again, compare, record. A difference refuses and removes the file. No database connection is held while uploading.
3. **The voted content is a value.** `domain.Printed` is written once with the round. A PDF для підпису is that value plus a number and a date, so cards and texts are never read again.
4. **One path for every numbered PDF.** Finish, number, date and renumbering are one plan → `issue` in `app/final_pdf.go`.
5. **The register's row is the lock of numbering;** the number itself is computed from the protocols.

## 5. Building block view

| Context | New? | Owns | Provides | Uses |
|---|---|---|---|---|
| `governance` | existing | protocol, round, votes, copies, register | its operations | `identity`: the association's requisites |
| `identity` | existing | association, sessions | `AssociationRequisites` in `module.go`, wired in `cmd/api/main.go` | - |

| Block | Responsibility |
|---|---|
| `domain/protocol.go`, `domain/poll.go` | states, revisions, who may vote when |
| `domain/printed.go`, `print_text.go`, `amount_words.go` | the зафіксований зміст, its text pieces, sums in words |
| `app/poll.go` | `Start`, `Vote`, `Return` |
| `app/final_pdf.go`, `app/numbers.go` | `Finish`, `SetNumber`, `SetDate`, `DateChange`, `Renumbering`, `ApplyRenumbering`; the next number |
| `adapters/pdf` | layout: pages, wrapping, blank places, the mark of a preview |
| `adapters/postgres/polls.go`, `queries/*.sql` | rows, locks, guarded updates |
| `adapters/http/polls.go`, `final_pdf.go` | the nine operations and their refusals |
| `apps/web/src/features/governance/protocols` | `poll.tsx`, `number-dialog.tsx`, `date-dialog.tsx`, `renumber.tsx`, `writes.tsx` |

## 6. Runtime view

**Flow 1: open the vote — covers AC-01, AC-02, AC-03, AC-04, AC-21, AC-22**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant I as identity
    participant D as db
    participant F as Google Drive
    M->>W: make the PDF and start voting
    W->>G: open a round at the revision on the screen
    G->>D: read the draft, cards, board, settings
    G->>I: read the requisites
    alt a blocking line, another state or an old revision
        G-->>W: refused, nothing stored
    end
    G->>G: lay out the preview
    G->>F: upload the file
    G->>D: lock meeting, documents, protocol, then read again
    alt something printed changed or recording failed
        G->>F: remove the file
        G-->>W: refused, check and press again
    else the same content
        G->>D: record file, copy, round with content, new state
        G-->>W: protocol in voting
    end
```

From the upload on, the work no longer depends on the connection of the client.

**Flow 2: vote, or return — covers AC-05, AC-06, AC-07, AC-08, AC-18**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: choose an answer
    W->>G: vote in the round
    G->>D: hold the protocol against a change of state
    alt for another member, closed round or wrong state
        G-->>W: refused, no vote
    else own vote
        G->>D: add the vote
        G-->>W: the round with new counts
    end
    M->>W: return to forming
    W->>G: return at the revision on the screen
    G->>D: lock register if a number is held, then protocol
    G->>D: void PDFs, close round, clear number, new state
    G-->>W: чернетка
```

**Flow 3: a numbered PDF — covers AC-09, AC-10, AC-12, AC-13, AC-14, AC-16, AC-17, AC-21, AC-22**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    participant F as Google Drive
    M->>W: finish, change number or date, or accept the new list
    W->>G: the action with what was on the screen
    G->>D: read the plan - protocols, numbers, date, voted content
    alt number taken, list changed, wrong state or old revision
        G-->>W: refused
    end
    G->>G: lay out one PDF per protocol of the plan
    G->>F: upload, at most four at once
    G->>D: lock meeting if the date moves, register, protocols by id
    G->>D: read the plan again
    alt the plan is the same
        G->>D: void old copies, record numbers, copies, states
        G-->>W: new state
    else a finish whose next number was taken meanwhile
        G->>F: remove the files
        G->>G: start over, three tries in all
    else anything else changed or failed
        G->>F: remove the files
        G-->>W: refused, nothing changed
    end
```

### Coverage: US/AC → flows

| Story | ACs in a flow | Not in a flow |
|---|---|---|
| US-01 | AC-01-AC-04, AC-21, AC-22: Flows 1, 3 | AC-26: text layout, `domain/amount_words.go` |
| US-02 | AC-05-AC-08: Flow 2 | - |
| US-03 | AC-09, AC-10: Flow 3 | AC-11: a check of the settings under the register's lock |
| US-04 | AC-12-AC-14: Flow 3 | AC-15: a read before the change |
| US-05 | AC-16, AC-17: Flow 3 | - |
| US-06 | AC-18: Flow 2 | AC-19, AC-20: state checks at the start of an action |
| US-07 | - | AC-23, AC-24: §8; AC-25: a read of the protocol |

## 7. Deployment view

N/A: reuses the core process. The fonts add about 760 KB to the binary (ADR-0024). Migration `00074` runs at the start of the API.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json with codes of [PRD §5.1](./PRD.md#51-error-catalogue) | `domain/errors.go`, `adapters/http/polls.go`, `final_pdf.go` |
| Authorization | the five operations that make a PDF are outside-I/O operations of the guard: the check is done before, without holding a transaction | `identity/guard.go`, `TestFinalPDFOperationsAreOutsideIO` |
| Isolation | explicit `association_id` in each query and row policies | [ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) |
| Concurrency | revision and state in the guarded update; lock order meeting → register → documents by id → protocols by id | T49, `app/poll.go`, `app/final_pdf.go` |
| Outside effects | removal of an unrecorded file after any failure, with its own time limit | `storageCleanupTimeout` in `app/cases.go` |
| Personal data | only ids and codes in logs | `TestPollLogsNoPersonalData` |
| History | the association's «Історія» shows no action on a protocol | [repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) |

## 9. Architecture decisions

No ADR of its own: the feature is recorded in the parent's.

| # | Decision | Role here |
|---|---|---|
| [0024](../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md) | PDF in the request, the vote opens with it, number at the end of the vote | main decision |
| [0009](../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md) | states and revisions | amended: the ways to готовий до підпису |
| [0011](../board-protocol/adr/0011-store-decision-text-as-fragments-with-slot-placeholders.md), [0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) | texts with values of cards | amended: sums in words |
| [0013](../board-protocol/adr/0013-render-signing-copies-from-google-docs-templates.md) | copies from Google Docs templates | replaced by 0024 |
| [0017](../board-protocol/adr/0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md) | number at first print, never reused | the rule is replaced by 0024 |
| [0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md) | text proposals of the model | amended: the model may ask for words |

## 10. Quality requirements

**QG-1. Integrity**
- **When:** a card, the requisites, the settings or the board change after the vote opened
- **Then:** the PDF and every later numbered PDF keep the voted content
- **How verify:** `TestPrintedStaysAsItWas`, `TestSetProtocolDate`

**QG-2. Consistency**
- **When:** the storage or the database fails, or two people act at once
- **Then:** no half-done state, no unrecorded file, no number held twice
- **How verify:** `TestStartPollRoundWhenSomethingFails`, `TestFinalPDFAllOrNothing`, `TestFinishTwoAtOnce`, `TestRenumberingThirdUploadFails`

**QG-3. Isolation**
- **When:** a member of another association asks
- **Then:** not found
- **How verify:** `TestPollIsIsolatedBetweenAssociations`, `TestNumbersAreEachAssociationsOwn`

**Latency:** p95 ≤ 5 s from the parent PRD §6 was not measured. The trial of 2026-12-27 laid out two pages in well under a second (ADR-0024).

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| The process dies between an upload and the record: the file stays on Drive without a row | Low | none in the code; a retry makes a new file | Andrii Opryshko |
| A long renumbering may take minutes in one request | Low | 3 min limit, 4 uploads at once, all or nothing | Andrii Opryshko |
| Four finishes at the same moment: one may be refused after three tries | Low | accepted in review; pressing again works (task-lead log, review.md) | Andrii Opryshko |
| Domain code of the replaced number rule | Low | [PD11](./tasks/PD11-close-review-leftovers.md) | Andrii Opryshko |
| The real Gemini not tried with sums in words; the real Drive confirmed only in the open PR #114 | Medium | [PRD §8](./PRD.md#8-open-questions) | Andrii Opryshko |

## 12. Glossary

Domain terms: [CONTEXT.md](./CONTEXT.md). Technical ones:

| Term | Meaning |
|---|---|
| plan | the protocols of one action with their new numbers and date, computed twice and compared |
| `frozen` | the stored form of зафіксований зміст |
| register | the row of `protocol_registers`, locked while numbers change |

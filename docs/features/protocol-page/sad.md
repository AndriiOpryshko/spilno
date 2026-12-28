---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [governance]
retrospective: true
sources: ["PR #97"]
---

# Software Architecture Document — protocol-page

> Written after the feature shipped, from PR #97, its code and [board-protocol](../board-protocol/sad.md).
>
> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · reference context `services/core/internal/governance`

## 1. Introduction and goals

**Intent.** One page where a член правління makes a protocol: a date opens a чернетка, items rest on library documents, and
the sums of a text are read from the cards.

**Top-3 quality goals** (§10):

1. Agreement: a sum in a text is the sum of the current card.
2. No lost work: of two concurrent changes one is kept and the text of the other stays on the screen.
3. Isolation: another association's ids answer as missing.

**Stakeholders.** Члени правління, the головуючий (PRD §4); the product owner accepted ADR-0020.

## 2. Constraints

**Technical:** the repo stack ([ADR 0001](../../adr/0001-stack.md)); no new dependency was added for the core.

**Repo ADRs that bind this feature:** [0002](../../adr/0002-bounded-contexts.md) contexts ·
[0003](../../adr/0003-spec-first-codegen.md) one contract · [0004](../../adr/0004-migrations-and-queries.md) goose and sqlc.

**Conventions:** `CLAUDE.md` (paths, problems, `db.InAssociation`), `.claude/rules/migrations.md`, `.claude/rules/openapi.md`.

**Organisational:** built on the document library (#95), merged first.
**Regulatory / legal:** personal data never goes to logs (`CLAUDE.md`); real справи and protocols on the server had to survive the migration.

## 3. Context and scope

The page talks only to the core API. Files go through the document library to the association's Google Drive; this feature
adds no external call of its own, except the trash of a deleted document ([document-library](../document-library/PRD.md)).

<!-- C4 L1: N/A - the feature adds no actor and no external system to board-protocol §3. -->

## 4. Solution strategy

**Target surface(s):** `[backend-service, web-frontend]`

1. **Read the card, copy nothing** (ADR-0020). A text holds `{document, field}`; the value, «не підтверджено», «було / стало» and
   «Перед PDF» are computed on every read. No event keeps copies in step.
2. **One guard for every change.** Each use case goes through `DraftService.change`: the state, the revision the person saw,
   the write, then the protocol read again as the answer.
3. **Pure rules in `domain`.** `CheckWording`, `ChangedAmounts`, `BeforePDF` and `HasTypedAmount` know neither the database nor HTTP.
4. **A plain text field in the web.** A value stands in the text as a named token, `[Кошторис № 14: Сума до сплати]`; the same
   text with real values is shown under it (T46 chose this over a rich editor).

## 5. Building block view

The feature extends `governance`; no context was added.

| Context | New? | Owns | Provides to others via module.go | Uses from others |
|---|---|---|---|---|
| governance | existing | protocol, agenda item, its wordings and document links, meeting, library document, card | nothing new | identity: the signed-in person and the association's state (guard) |

| Part | Where |
|---|---|
| Rules | `internal/governance/domain/decision_text.go` |
| Use cases | `internal/governance/app/protocol_page.go`, guard in `app/slots.go`, read in `app/drafts.go` |
| Handlers | `internal/governance/adapters/http/protocol_page.go` |
| Queries | `adapters/postgres/queries/{agenda_items,documents,meetings,protocols}.sql` |
| Page | `apps/web/src/features/governance/protocols/` (`protocol-page`, `agenda-item`, `item-documents`, `decision-text`, `tokens`, `sum-dialog`, `meeting-dialog`, `new-protocol-dialog`, `writes`) |
| «Перед PDF» | `apps/web/src/features/governance/readiness-card.tsx` |

<!-- C4 L2: N/A - the containers are those of board-protocol §5. -->

## 6. Runtime view

**Flow 1: from a date to a text with a sum — covers AC-01, AC-02, AC-03, AC-07, AC-08, AC-14, AC-15**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: meeting date, головуючий
    W->>G: create a protocol
    G->>D: settings, roster on the date
    alt settings missing or головуючий not on the board
        G-->>W: refusal naming the settings or the field
    else
        G->>D: meeting, чернетка and one empty item, one transaction
        G-->>W: protocol with «Перед PDF»
    end
    M->>W: pick or upload documents
    W->>G: link the documents, revision seen
    G->>D: lock the documents, add the links
    G-->>W: protocol with the newest versions
    M->>W: write the text, insert a sum, save
    W->>G: save the wording, revision seen
    G->>G: every value belongs to this item?
    G->>D: append a wording, raise the revision
    G->>D: read the version chain and the cards
    G-->>W: protocol, values of the cards, «Перед PDF»
```

**Flow 2: a change made from an old revision — covers AC-09, AC-13, AC-18, and AC-04, AC-05, AC-06 on the success path**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: save, delete or remove
    W->>G: the change, revision seen
    G->>D: read the protocol
    alt not a чернетка
        G-->>W: refused: signed, or out of чернетка
    else revision differs, or another write wins
        G-->>W: refused: changed meanwhile
        W->>G: read the protocol again
        W-->>M: what was typed stays, with the saved text beside it
    else a value of the document is in the text
        G-->>W: refused: remove the value first
    else the item was voted on
        D-->>G: the votes keep the item
        G-->>W: refused, nothing is written
    else
        G->>D: write and raise the revision, one transaction
        G-->>W: the protocol as it is now
    end
```

**Flow 3: a sum changes on its card — covers AC-10, AC-11, AC-12**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: press a sum in the text, type another
    W->>G: save the card, card revision seen
    G->>D: append a card revision, no write to any protocol
    W->>G: read the protocol again
    G->>D: card revisions of all versions
    G->>G: compare the card now with the card when the wording was saved
    G-->>W: new sum, «не підтверджено», «було / стало»
    M->>W: «Підтвердити»
    W->>G: confirm all sums of the card
    G-->>W: confirmed, the line of «Перед PDF» is gone
```

AC-16 has no flow: it is a migration (§8) and redirects of the web. AC-17 is the guard before every flow. AC-19 and AC-20 are
refusals of the library when a link or a newer version exists.

### Coverage: US/AC → flows

| US | AC | Flow |
|---|---|---|
| US-01 | AC-01, AC-02 | 1 |
| US-01 | AC-17 | guard before 1, 2, 3 |
| US-02 | AC-03 | 1 |
| US-02 | AC-04, AC-05, AC-06, AC-18 | 2 |
| US-03 | AC-07 | 1 |
| US-03 | AC-13 | 2 |
| US-03 | AC-19, AC-20 | none: refusals of the library |
| US-04 | AC-08 | 1 |
| US-04 | AC-09 | 2 |
| US-04 | AC-10, AC-11, AC-12 | 3 |
| US-05 | AC-14, AC-15 | 1 |
| US-06 | AC-16 | none: migration and redirects |

## 7. Deployment view

<!-- N/A: reuses the core and web deployment units; migrations 00056-00058 run when the API starts. -->

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json with the codes of PRD §5.1; a broken field has a pointer and no code | `internal/platform/httpapi`, `pageRefusalOf` |
| Authorization | current roster, association state and board-only writes, before any handler | `internal/identity` guard |
| Isolation | `association_id` in every query, row-level policy, foreign id = missing id | [ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) |
| Concurrency | revision per change; documents are locked in id order while they are linked; the meeting is locked before the protocol | `app/protocol_page.go` |
| Clocks | wordings and card revisions are stamped by the database, because «було / стало» compares them | `newWording` |
| Dates | a meeting made here is at noon Europe/Kyiv, never shown; a move keeps the wall-clock time | `moveMeeting` |
| Migrations | 00056 table, 00057 backfill, 00058 column | [data-model](./data-model.md) |
| Observability | a deleted item logs ids only | `DeleteAgendaItem` |
| i18n | UI copy in `uk.ts` | `apps/web/src/i18n/uk.ts` |

## 9. Architecture decisions
No new ADR was written for this folder; the decisions are those of the parent.

| # | Decision | Status | Section |
|---|---|---|---|
| [0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md) | Start from the protocol; documents belong to the association. Amended in #97: one sum on the card, a document can be deleted | accepted | §4 |
| [0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) | A text reads the card of its document. Amended after the owner tried it: the current card, confirmed or not | accepted | §4 |
| [0011](../board-protocol/adr/0011-store-decision-text-as-fragments-with-slot-placeholders.md) | A text is a list of fragments; 0020 adds one kind | accepted | §4 |
| [0009](../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md) | A revision guards every change; a card change does not raise it | accepted | §8 |
| [0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) | Every query filters by the association | accepted | §8 |

## 10. Quality requirements
**QG-1. Agreement**
- **When:** a card used by two чернетки changes
- **Then:** both show the new sum, no protocol revision changes
- **How verify:** `TestAConfirmedSumFollowsIntoEveryDraft`

**QG-2. No lost work**
- **When:** two changes are made from one revision
- **Then:** exactly one is stored
- **How verify:** `TestConcurrentProtocolChanges`; the typed text in `protocol-page.test.tsx`

**QG-3. Isolation**
- **When:** ids of association A are used on the paths of B
- **Then:** the answer equals that for unknown ids
- **How verify:** `TestProtocolPageIsIsolatedBetweenAssociations`

Latency targets are in PRD §6; no measurement is recorded.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| Every read of a protocol reads the version chain and all card revisions of its documents | Low | a handful of documents per protocol (ADR-0020); not measured | Andrii Opryshko |
| A card change alters every чернетка before anyone confirms it | Medium | the window names the other protocols; «Перед PDF» blocks | Andrii Opryshko |
| «було / стало» can miss one line when two writes meet, or the page was opened before a card change | Low | accepted in ADR-0020; the sum itself is right | Andrii Opryshko |
| Questions of PRD §8 | Open question | TBD | Andrii Opryshko |

**Accepted debt:** the leftovers listed in PR #97 (PRD §8, last row). Pinning the shown values for print was left to #109, which
does it (ADR-0024).

## 12. Glossary
| Term | Meaning |
|---|---|
| fragment | one piece of a text: typed text, a card value, a meeting fact, an earlier слот рішення (later also computed sums and shares) |
| link | the row between an item and a document; a fragment names the link, not the document |
| token | how the web writes a fragment in the text field |

Domain terms: [CONTEXT](./CONTEXT.md).

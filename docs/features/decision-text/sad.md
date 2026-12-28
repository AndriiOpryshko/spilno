---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: "L"
stage: "04-05"
target_surfaces: [backend-service, web-frontend]
contexts: [governance]
retrospective: true
sources: [PR #105, PR #108, PR #111, task-lead log]
---

# Software Architecture Document — decision-text

> Written after the feature shipped, from PR #105, #108 and #111, their code, the task-lead log and [ADR-0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).
> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · parent [SAD](../board-protocol/sad.md) · reference context `services/core/internal/governance`

## 1. Introduction and goals
**Intent.** A член правління gets the three texts of an agenda item proposed from its documents, a comment and a template, and decides what enters the protocol.

**Top-3 quality goals** (scenarios in §10):

1. Traceability — every sum in a proposed text is a reference to a card or arithmetic over cards.
2. Integrity — a proposal changes nothing without a person's action.
3. Privacy — only what the button names leaves, and no text reaches a log.
**Stakeholders.** член правління (asks and decides), ревізор (reads), the owner (accepts the document). Sign-off: none recorded.

## 2. Constraints
**Technical:** the parent's stack ([SAD §2](../board-protocol/sad.md)); the model client of document reading is reused, with one key and one model for both (`GEMINI_API_KEY`, `GEMINI_MODEL`). Without a key proposing is off.

**Repo ADRs that bind this feature:** [0002 bounded contexts](../../adr/0002-bounded-contexts.md) · [0003 spec-first codegen](../../adr/0003-spec-first-codegen.md) · [0004 migrations and queries](../../adr/0004-migrations-and-queries.md)
**Conventions:** `CLAUDE.md`, `.claude/rules/`. **Organisational:** N/A - not recorded at the time.
**Regulatory / legal:** personal data in documents goes to Google only on a press, with a key of a paid project ([docs/privacy.md](../../privacy.md)).

## 3. Context and scope
The trust boundary runs around the core API: everything the model answers is data and is checked before it is stored.

| Actor or system | Type | Interaction |
|---|---|---|
| член правління | Person | asks, answers, takes, rejects, keeps templates |
| ревізор | Person | reads texts and templates |
| Google Gemini | System (external) | wording and references only |
| Google Drive | System (external) | gives the files of the item's documents |
C4 L1 diagram: N/A, the parent's picture with the same two external systems.

## 4. Solution strategy
**Target surface(s):** `[backend-service, web-frontend]`

1. **References instead of numbers.** The model writes `{D1.total}`; spilno resolves it against the item's own documents. A wrong digit has no place to appear except as plain text, which is searched (ADR-0023, option 1).
2. **Two small transactions around one slow request.** The model is asked outside any transaction, as for a reading ([ADR-0021](../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md)); no job, no conversation.
3. **A proposal is a row of its own.** It never writes a wording, so it overwrites nothing; saving a wording or losing a document ends the offer.
4. **Checks in `domain`, free of the provider.** The wire notation lives in the adapter; the pieces, the check, the facts search and the sums are plain Go.
5. **Web computes the same sums** from one shared table of cases, so the screen and the server agree to a kopiyka.

## 5. Building block view
The feature extends `governance`; no new context.

| Context | New? | Owns | Provides via module.go | Uses from others |
|---|---|---|---|---|
| governance | existing | `decision_templates`, `decision_proposals`, new columns of `agenda_item_versions` and of the cards and readings | nothing new for other contexts | identity: member, roster, storage connection |

| Block | Where | Responsibility |
|---|---|---|
| ProposalService | `app/proposals.go` | propose, refine, reject, apply |
| TemplateService | `app/templates.go` | templates, limit of 20, basis document |
| DraftService | `app/protocol_page.go`, `app/drafts.go` | saves the three texts with `proposal_id`, shows the offered proposal |
| answer check | `domain/proposal.go` | references → fragments or «___», remarks |
| mending | `domain/proposal_tidy.go` | opening of the report, joints, currency, look-alikes, invisible characters |
| facts search | `domain/typed_facts.go` | facts typed as text and where the person gave them |
| computed sums | `domain/computed.go`, `apps/web/src/features/governance/protocols/computed.ts` | sum, share, one rounding |
| DecisionWriter port | `ports/writer.go` | what may leave and what comes back |
| Gemini writer | `adapters/gemini/{writer,writer_prompt,notation}.go` | request, schema, `{…}` notation, error classes |
| fake writer | `adapters/readerfake/writer.go` | development, tests, e2e |
| web | `protocols/{ask-proposal,proposal,decision-text}.tsx`, `settings/{decision-templates,template-form}.tsx` | button, block beside the text, templates |
C4 L2 diagram: N/A, no new container.

## 6. Runtime view
**Flow 1: Propose the texts of an item — covers AC-01, AC-03, AC-04, AC-06, AC-11, AC-14, AC-17**
```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    participant S as file storage
    participant A as model
    M->>W: «Запропонувати текст»
    W->>G: propose (comment, template or none)
    G->>D: transaction 1: member, чернетка, input, limit, one per item, record as started
    G->>S: take the files of the item, four at a time
    G->>A: files, card values, comment, texts, templates, instruction apart
    A-->>G: texts with references
    G->>G: resolve references, mend joints, search typed facts
    G->>D: transaction 2: record the checked proposal
    G-->>W: proposal with remarks
    W-->>M: the block beside the person's text
```

The work goes on when the client leaves; the proposal is then read with the protocol.

**Flow 2: The model or the storage fails — covers AC-12, AC-13, AC-23**
```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    participant A as model
    M->>W: «Запропонувати текст»
    W->>G: propose
    alt input, limit or state does not allow it
        G-->>W: refusal with its code, nothing sent or recorded
    else the model fails, refuses, is late or answers nonsense
        G->>D: record as started
        G->>A: request
        A--xG: failure
        G->>D: record the class of the failure
        G-->>W: unavailable, timeout or refused
    end
    W-->>M: what happened, typed text and the earlier proposal stay
```

**Flow 3: Take a proposal — covers AC-02, AC-07, AC-08, AC-15, AC-22**
```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    alt one питання
        M->>W: «Взяти текст», edit, «Зберегти»
        W->>G: save the wording with the id of the proposal
    else several питання
        M->>W: «Створити N пунктів»
        W->>G: apply at the revision
        G->>D: lock the documents, then the protocol at its revision
        alt still offered, documents on the item, revision current
            G->>D: first питання into this item, new items after it, links moved
        else changed meanwhile
            G-->>W: outdated or revision conflict, nothing written
        end
    else rejected
        M->>W: «Відхилити»
        W->>G: stop offering it
    end
    G-->>W: the protocol, or a confirmation
```

**Flow 4: Refine — covers AC-20, AC-21**
```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    participant A as model
    M->>W: answers, «Що змінити», «Оновити пропозицію»
    W->>G: propose with the id of the offered proposal
    G->>D: is it still offered, its template, or none
    G->>A: Flow 1 with the earlier proposal and the person's rounds
    A-->>G: texts with references
    G-->>W: a new proposal, on a failure the earlier one stays
```

### Coverage: AC → flows

| AC | Covered by |
|---|---|
| AC-01, AC-03, AC-04, AC-06, AC-11, AC-14, AC-17 | Flow 1 |
| AC-12, AC-13, AC-23 | Flow 2 |
| AC-02, AC-07, AC-08, AC-15, AC-22 | Flow 3 |
| AC-20, AC-21 | Flow 4 |
| AC-05 | no flow: computed on every read, `domain/computed.go` |
| AC-09, AC-10 | no flow: one write guarded by `revision`, `app/templates.go` |
| AC-16 | every flow: the first check of each use case |
| AC-18, AC-19 | no flow: fields of an existing save |

## 7. Deployment view

<!-- N/A: reuses the core deployment unit --> No new process, queue or setting. The migrations run at the start of the API. The default model became `gemini-3.8-flash` in PR #108; an installation with `GEMINI_MODEL` set keeps its own.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json with the codes of PRD §5.1; the classes of a reading are reused | `domain/errors.go`, `ports/reader.go` |
| Authorization | current член правління writes; the ревізор reads | `app/`, `internal/identity/guard.go` |
| Isolation | `association_id` in every query and forced RLS | [ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) |
| Concurrency | an advisory lock counts the limit and the running proposal; apply is guarded by the protocol revision, a template by its own | `queries/{documents,proposals,decision_templates}.sql` |
| Time | 55 s for storage and model, 4 s to record, detached from the client | `app/readings.go` |
| Untrusted input | instruction travels apart; data is one JSON text; labels `D1`, `T1` instead of ids | `adapters/gemini/writer.go` |
| Logs | ids, class, duration, tokens, model, counts | `finish` in `app/proposals.go` |
| Money | integer kopiykas; one half-up rounding at the end | `domain/computed.go` |
| i18n | UI in Ukrainian | `apps/web/src/i18n/uk.ts` |

## 9. Architecture decisions
No ADR of its own; the decisions live in the parent folder.

| # | Decision | Status | Section | Blast radius (I / C / A / D) |
|---|---|---|---|---|
| [0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md) | The model answers with words and references; spilno computes and a person takes | accepted | §4, §6 | N/A - not recorded at the time |
| [0011](../board-protocol/adr/0011-store-decision-text-as-fragments-with-slot-placeholders.md) | Text as fragments; amended with a computed sum and a share | accepted | §5 | N/A |
| [0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) | Values are bound to cards; amended for computed sums and three texts | accepted | §4 | N/A |
| [0004](../board-protocol/adr/0004-use-gemini-api-for-document-reading-and-drafting.md) | Gemini API; amended, texts are proposed in the request | accepted | §4 | N/A |
| [0021](../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md) | Three steps around the model, error classes, default model | accepted | §6 | N/A |

## 10. Quality requirements
**QG-1. Traceability**
- **When:** the model names a value, or types a fact as text
- **Then:** the value is a reference or «___»; the fact is a remark (AC-03, AC-04, AC-06)
- **How verify:** `TestCheckAnswerPieces`, `TestCheckAnswerSumCountsOnce`, `TestTypedFacts`

**QG-2. Integrity**
- **When:** a proposal finishes, fails, or several питання are taken during another change
- **Then:** nothing but the proposal's row changes, or all of the items appear at once (AC-02, AC-08)
- **How verify:** `TestProposalFailures`, `TestApplyIsAllOrNothing`, `TestConcurrentApply`

**QG-3. Privacy**
- **When:** a text is asked for
- **Then:** the request holds only what the hint names; the log holds no text (AC-23)
- **How verify:** `TestWriteRequestHoldsOnlyWhatIsAllowed`, `TestProposalLog`

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| The right sum from the wrong document | Medium | every document is listed with its sum and use; a person reads the text | Andrii Opryshko |
| The facts search goes by form | Medium | leans to reporting too much; known gaps in [PRD §8](./PRD.md#8-open-questions) | Andrii Opryshko |
| Quality known only from ten invented cases | Medium | `TestProposeByHand`, run by a person with a key | Andrii Opryshko |
| Memory of several proposals at once | Low | none, PRD §8 | Andrii Opryshko |
| A model that takes no thinking level breaks proposals | Low | named in `docs/self-hosting.md` | Andrii Opryshko |

**Accepted debt:** the unused tables of the old conversation stay with their data.

## 12. Glossary
Domain terms: [CONTEXT.md](./CONTEXT.md).

| Term | Meaning |
|---|---|
| fragment | one stored piece of a text: words, a card value, a meeting fact, a computed sum or a share |
| piece | the same as the model writes and reads it, with labels instead of ids |
| reference | `{D1.total}`, `{share(D1.total)}` and the like in the model's string |
| label | `D1`, `T1`: the name of a document or template inside one request |
| round | what a person wrote for one «Оновити пропозицію» |

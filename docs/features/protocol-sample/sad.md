---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [governance, identity]
retrospective: false
state: in progress
snapshot: "e3825cb, 2026-12-28"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Software Architecture Document — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · parent [SAD](../board-protocol/sad.md) · repo ADRs [`docs/adr/`](../../adr/)

## 1. Introduction and goals

The board gets samples of items, layouts of the whole protocol and a preview that is the real PDF. Quality goals, in order:

1. **No old fact unnoticed**: a sum of an example or sample never stands unmarked.
2. **The preview cannot differ from the PDF of the vote.**
3. **Personal data of old protocols stays in spilno**, unless a person sends a scan or leaves a name in the text.

## 2. Constraints

- Go modular monolith, one OpenAPI contract, sqlc and goose ([0001](../../adr/0001-stack.md), [0003](../../adr/0003-spec-first-codegen.md), [0004](../../adr/0004-migrations-and-queries.md)).
- The printer of [protocol-pdf](../protocol-pdf/PRD.md) is the only layout code; no converter and no second renderer.
- Drive and Gemini calls run outside a database transaction (CLAUDE.md of the repo, lead's decision 12).
- Tests, e2e and CI use a fake model and invented documents only.
- Personal data, sample texts and model answers never enter logs, errors, traces or metrics.

## 3. Context and scope

| Actor or system | Type | Interaction |
|---|---|---|
| член правління | Person | writes samples and layouts, gives examples, looks at the preview |
| ревізор | Person | looks only |
| Google Gemini | External | gets the text a person has seen, or a whole scan after its own press |
| Google Drive | External | keeps the original of a sample |

A diagram is left out: the systems are those of the [parent SAD](../board-protocol/sad.md) §3.

## 4. Solution strategy

**Target surface(s):** `[backend-service, web-frontend]`

1. **One printer.** The preview is the printer's PDF with coloured marks. Marks add no words, so lines and pages break the same.
2. **Text with named variables** for items and for the layout. The standard layout is part of the program and is read by the same path as any other.
3. **A sample is `decision_templates` with three more texts**; the parser of proposals does not change, so a variable left in an answer is a bad reference, «___» and a remark.
4. **spilno cleans an example before Google sees it.** Only a scan goes whole.
5. **A vote copies its layout** into the frozen content of the round.
6. **Tables are typed `|` lines**, no new kind of fragment, so values, marks and checks work in a cell unchanged.

## 5. Building block view

Paths are in `services/core/internal` unless said otherwise. «New» means present on the branch.

| Block | Path | State |
|---|---|---|
| marks of an item's texts | `governance/domain/print_preview.go`, `printed.go` (`Mark`) | new |
| drawing the marks | `governance/adapters/pdf/marks.go`, `printer.go` | new |
| preview use case | `governance/app/preview.go`; `app/poll.go` `compose` is shared with the vote | new |
| operation `previewProtocol` | `governance/adapters/http/preview.go`, `services/core/api/openapi.yaml` | new |
| proposals behind a wording | `governance/adapters/postgres/queries/proposals.sql` (`ListProposalQuestions`, `KeepSharedProposals`) | new |
| five problem codes | `governance/domain/errors.go` | new |
| layouts: rules, table, operations | `governance/domain/layout.go`, `app/layouts.go`, `adapters/postgres/layouts.go`, `adapters/http/layouts.go` | new |
| tables in a text | `governance/adapters/pdf`, `apps/web/src/features/governance/protocols/tables.ts`, `text-blocks.tsx` | new |
| samples with texts | `governance/app/templates.go`, `app/proposals.go`, `adapters/gemini` | new |
| reading an example, composing, the original | `governance/adapters/docx`, `domain/example.go`, `app/examples.go`, `adapters/gemini/composer.go` | new |
| preview and settings screens | `apps/web/src/features/governance/protocols`, `settings` | new |
| ревізор may preview an unsaved sample | `identity` guard and access rules | new |

`governance` owns every new table. `identity` gives only access.

## 6. Runtime view

**Flow 1: preview of a чернетка — covers AC-01, AC-02, AC-03, AC-05 (the marks), AC-14** · built

```mermaid
sequenceDiagram
    actor M as член правління or ревізор
    participant W as web
    participant I as identity guard
    participant G as governance
    participant D as db
    participant P as printer
    M->>W: opens the чернетка
    W->>I: ask for the preview, with or without proposals
    alt not on the roster
        I-->>W: identity.not_current_member
    else allowed
        I->>G: preview
        G->>D: read the protocol, cards, offered and taken proposals
        alt not a чернетка
            G-->>W: governance.transition_not_allowed
        else чернетка
            G->>G: mark missing, unconfirmed, «___» and old facts
            G->>P: the same content as for a vote, with marks
            P-->>G: pages
            G-->>W: PDF, not to be stored
            W-->>M: pages beside the texts
        end
    end
```

**Flow 2: sample from an example with text — covers AC-06, AC-07, AC-08, AC-16, AC-20**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant L as Gemini
    participant F as Drive
    M->>W: chooses a file or pastes a text
    W->>G: read the example
    alt cannot be read
        G-->>W: governance.example_invalid
    else read
        G-->>W: layout, questions, facts replaced by variables
        W-->>M: exactly the text that would be sent
        M->>W: «Скласти зразки із цього тексту»
        W->>G: the shown texts
        G->>L: only these texts
        alt no answer
            G-->>W: governance.reading_unavailable, the text stays editable
        else answer
            L-->>G: texts with variables
            G-->>W: texts and every fact that was not sent
        end
        M->>W: «Зберегти»
        W->>G: each sample and the layout
        W->>G: keep the original
        G->>F: store the file
    end
```

**Flow 3: sample from a scan — covers AC-15**. As flow 2 without reading: a warning, a separate press each time, the whole file goes to
Gemini, and every fact left in the answer is reported.

**Flow 4: save a layout or sample — covers AC-04, AC-05, AC-09, AC-10, AC-13, AC-19, AC-21**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: «Зберегти»
    W->>G: text, revision, facts not confirmed
    alt a required part is missing
        G-->>W: governance.layout_invalid, every reason
    else typed facts found
        G-->>W: governance.sample_facts_unconfirmed, each fact
        M->>W: confirms
        W->>G: the same with facts confirmed
    end
    alt changed by somebody else
        G-->>W: governance.layout_conflict or governance.template_conflict
    else saved
        G->>D: the text and a record in the history
        G-->>W: saved
    end
```

**Flow 5: vote with a layout — covers AC-11, AC-12**. The start of a vote ([protocol-pdf](../protocol-pdf/PRD.md)) reads the picked layout or the
default, prints with it and copies its text into the frozen round; later PDFs of that vote read the copy. A layout changed between the PDF and
the transaction answers with a conflict and leaves no file.

**Flow 6: propose by a sample — covers AC-04, AC-17, AC-18**. The flow of [decision-text](../decision-text/PRD.md) with the three texts of the
sample in the request.

### Coverage: AC → flows

| AC | Flow | AC | Flow | AC | Flow |
|---|---|---|---|---|---|
| AC-01 | 1 | AC-08 | 2 | AC-15 | 3 |
| AC-02 | 1 | AC-09 | 4 | AC-16 | 2 |
| AC-03 | 1 | AC-10 | 4 | AC-17 | 6 |
| AC-04 | 4, 6 | AC-11 | 5 | AC-18 | 6 |
| AC-05 | 1, 4 | AC-12 | 5 | AC-19 | 4 |
| AC-06 | 2 | AC-13 | 4 | AC-20 | 2 |
| AC-07 | 2 | AC-14 | 1 | AC-21 | 4 |

## 7. Deployment view

<!-- N/A: reuses the core deployment unit and the web build -->
The worker of the PDF library is to be served from our own origin (ADR-0025).

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json with the codes of PRD §5.1 | `governance/domain/errors.go` |
| Authorization | the board writes, the ревізор reads; one exception for the preview of an unsaved sample | PRD §10 |
| Isolation | `association_id` in every query and forced row-level security | [CONTEXT](./CONTEXT.md) |
| Concurrency | `revision` of a layout and sample, `protocol_revision` of a protocol | [board-protocol ADR-0009](../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md) |
| History | samples and layouts field by field, old and new text | [repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) |
| Untrusted files | size and unpacked size counted while reading; links, macros and embedded files never opened | ADR-0025 |
| Caching | the preview is answered with `Cache-Control: no-store` | `adapters/http/preview.go` |

## 9. Architecture decisions

| Decision | Status | Where |
|---|---|---|
| Samples and the layout are text with named variables; the preview is the real PDF | Accepted on the branch, appears with the merge | `docs/features/board-protocol/adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md` |
| The PDF is made in the request (amended by 0025: the layout is no longer fixed) | see file | [ADR-0024](../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md) |
| Texts are proposed from documents, a comment and a template (amended by 0025: what a template is) | see file | [ADR-0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md) |
| Values in a text are bound to cards | see file | [ADR-0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) |
| Rows belong to one association | see file | [ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) |

## 10. Quality requirements

- **QG-1. Old facts.** When a fake model puts an old sum back at any step, then it is reported and marked at each step. Verify: `TestAnOldFactOfAnExampleStaysMarked`, `TestPreviewMarksAnOldSumFromASample`.
- **QG-2. Same pages.** When a чернетка is previewed and then voted on, then words, places and pages are equal. Verify: `TestPreviewIsThePDFOfTheVote`, `sameAsMarked` over the printer's cases.
- **QG-3. Privacy.** When any step runs, then no text is in the log, and Gemini gets exactly the shown text. Verify: `TestComposeSendsExactlyTheTexts`, `TestPreviewLogsNoText`, `TestSamplesLogNoText`, `TestProtocolLayoutsLogNoText`.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| An unusual name stays in the text for Google | High | the person sees the exact text and the screen says that it may miss a name | Andrii Opryshko |
| A scan goes whole | High | a warning and a press each time | Andrii Opryshko |
| The standard layout as text moves something in the PDF | Medium | compare words and places with the old printer before its fixed code is deleted (T51) | Andrii Opryshko |
| Changing the default changes the чернетки that follow it | Low | accepted in ADR-0025 | Andrii Opryshko |
| Everything in one PR | Medium | steps as separate commits that build and pass | Andrii Opryshko |

## 12. Glossary

Terms are in [CONTEXT](./CONTEXT.md). «Marks» are the colours of the preview: proposal, unsure (missing, unconfirmed, «___», empty) and fact (may be an old one).

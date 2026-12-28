---
skill: ao-break-tasks
slug: "decision-text"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "../board-protocol/adr/"
contract: "contracts/"
feature_size: "L"
updated_at: "2026-12-28"
retrospective: true
sources: [PR #105, PR #108, PR #111, task-lead log]
---

# Epic - decision-text

> Written after the feature shipped, from the commits of PR #105, #108 and #111 and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md), the task it was run under.
> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Tests:** [test-plan](../test-plan.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

A член правління gets the three texts of an item proposed from its documents, a comment and a template, with sums that only come from cards, and nothing enters the protocol without a press.

## Scope

- **In:** US-01 – US-07; context `governance`; surfaces backend-service, web-frontend.
- **Out:** PRD §3: the PDF, reading a file, a chat, charter checks.

## Task map

```mermaid
flowchart LR
    subgraph migration
        DT1["DT1 contract and tables"]
    end
    subgraph domain
        DT2["DT2 counterparty code"]
        DT3["DT3 three texts and computed sums"]
        DT5["DT5 gemini writer and answer check"]
    end
    subgraph app
        DT4["DT4 decision templates"]
        DT6["DT6 propose reject apply"]
        DT9["DT9 review and first hand run"]
        DT10["DT10 references in one string"]
    end
    subgraph web
        DT7["DT7 web three texts"]
        DT8["DT8 web templates and proposal"]
    end
    DT1 --> DT2
    DT1 --> DT3
    DT1 --> DT4
    DT3 --> DT4
    DT3 --> DT5
    DT4 --> DT6
    DT5 --> DT6
    DT2 --> DT7
    DT3 --> DT7
    DT6 --> DT8
    DT7 --> DT8
    DT6 --> DT9
    DT9 --> DT10
```

## Tasks

| # | Task | Layer | Context | Blocked by | ACs | Est |
|---|---|---|---|---|---|---|
| [DT1](./DT1-contract-and-tables.md) | Add the contract and tables of proposed texts, drop the conversation | migration | governance | - | AC-01, AC-18 | L |
| [DT2](./DT2-counterparty-code.md) | Keep the counterparty's ЄДРПОУ on a document card | domain | governance | DT1 | AC-19 | S |
| [DT3](./DT3-three-texts-and-computed-sums.md) | Store three texts of an item and sums computed from cards | domain | governance | DT1 | AC-04, AC-05, AC-18 | M |
| [DT4](./DT4-decision-templates.md) | Keep decision templates of an association | app | governance | DT1, DT3 | AC-09, AC-10, AC-16 | M |
| [DT5](./DT5-gemini-writer-and-answer-check.md) | Ask Gemini for item texts and check its answer | domain | governance | DT3 | AC-03, AC-04, AC-06, AC-17 | L |
| [DT6](./DT6-propose-reject-apply.md) | Propose, refine, reject and apply the texts of an item | app | governance | DT4, DT5 | AC-01, AC-02, AC-07, AC-08, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-20, AC-22, AC-23 | L |
| [DT7](./DT7-web-three-texts.md) | Edit three texts of an item and the ЄДРПОУ in the web | web | governance | DT2, DT3 | AC-04, AC-05, AC-18, AC-19 | M |
| [DT8](./DT8-web-templates-and-proposal.md) | Manage templates and show the proposal beside the person's text | web | governance | DT6, DT7 | AC-01, AC-02, AC-06, AC-07, AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-16, AC-20, AC-22 | L |
| [DT9](./DT9-review-and-first-hand-run.md) | Close what the review and the first hand run found | app | governance | DT6 | AC-01, AC-02, AC-04, AC-06, AC-20 | L |
| [DT10](./DT10-references-in-one-string.md) | Write a proposed text as one string with references | app | governance | DT9 | AC-03, AC-06, AC-13, AC-21 | L |

`est` is not a recorded estimate. It is derived from changed lines, without generated code and documents: S under 300, M up to 1000, L above. The tasks group the commits by logical change after the fact; T48 was one task with five waves (task-lead log, `decision-text/plan.md`).

A layer names where most of the change lies: DT2–DT6 also hold their queries and handlers, DT9 and DT10 their web part.

## Parallel branches

Waves 2–4 of the plan ran one server and one web executor side by side: DT2 and DT3 with DT7, DT4 with the templates page of DT8, DT5 and DT6 with its proposal.

## Self-check

`check-tasks.mjs`, 2026-12-28: tasks=10, phases=6, longest_chain=6, parallel_width=3; ACs covered 23/23; error codes used 17/17; OK.

## Risks / hard rules

- The model never decides a sum; every reference is checked against the item (ADR-0023).
- Every query filters by `association_id` (ADR-0015); no text in a log.
- A paid request to the real model only by a person, never in CI.

## Notes

- T48 stays the running record; its DoD boxes were not ticked when it was set to `done` (PRD §8).
- Contract verdict: PASS (with deferrals), [api-sync-report](../contracts/api-sync-report.md).

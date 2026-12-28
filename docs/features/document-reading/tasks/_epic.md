---
skill: ao-break-tasks
retrospective: true
sources: ["PR #99", "PR #108", "PR #111", "task-lead log"]
slug: "document-reading"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "../board-protocol/adr/"
contract: "contracts/"
feature_size: "M"
updated_at: "2026-12-28"
---

# Epic - document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **ADRs:** [parent adr/](../../board-protocol/adr/) · **Data model:** [data-model](../data-model.md) ·
> **Contract:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Tests:** [test-plan](../test-plan.md) ·
> **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

A член правління checks the values a model read instead of typing them, and a PDF with several documents becomes several documents
(PRD §2). The work was planned and tracked as one task, [T47](../../board-protocol/tasks/T47-gemini-reads-a-document.md); the ten tasks below
group its commits after the fact.

## Scope

- **In:** US-01–US-05; context governance; surfaces backend-service and web-frontend.
- **Out:** PRD §3; the library and the card ([document-library](../../document-library/PRD.md)); texts of an item ([decision-text](../../decision-text/PRD.md)).

## Task map

```mermaid
flowchart LR
    subgraph migration
        DR1["DR1 reading-tables"]
    end
    subgraph domain
        DR2["DR2 proposal-checks"]
    end
    subgraph infra
        DR3["DR3 gemini-adapter"]
        DR4["DR4 pdf-pages-adapter"]
    end
    subgraph app
        DR5["DR5 read-use-case"]
        DR6["DR6 split-use-case"]
    end
    subgraph http
        DR7["DR7 contract-and-handlers"]
    end
    subgraph web
        DR8["DR8 web-reading"]
        DR9["DR9 web-split"]
    end
    subgraph e2e
        DR10["DR10 e2e"]
    end
    DR2 --> DR3
    DR1 --> DR5
    DR2 --> DR5
    DR1 --> DR6
    DR2 --> DR6
    DR4 --> DR6
    DR5 --> DR6
    DR5 --> DR7
    DR6 --> DR7
    DR7 --> DR8
    DR7 --> DR9
    DR8 --> DR9
    DR8 --> DR10
    DR9 --> DR10
```

## Tasks

| # | Task | Layer | Blocked by | ACs | Est | Lines added |
|---|---|---|---|---|---|---|
| DR1 | Store readings, their parts and the link from a card | migration | - | AC-04, AC-07, AC-11 | M | 474 |
| DR2 | Check what a model says like a hand-typed card | domain | - | AC-05, AC-10, AC-11, AC-12 | M | 459 |
| DR3 | Read a file with Gemini behind a port | infra | DR2 | AC-01, AC-06, AC-10, AC-11, AC-19 | L | 1786 |
| DR4 | Count and cut PDF pages in a bounded child process | infra | - | AC-12, AC-13 | L | 1616 |
| DR5 | Read a document and keep the answer as a proposal | app | DR1, DR2 | AC-01, AC-02, AC-04, AC-06, AC-07, AC-08, AC-09, AC-15, AC-19 | L | 1056 |
| DR6 | Split a file into separate documents | app | DR1, DR2, DR4, DR5 | AC-12, AC-13, AC-14, AC-15, AC-16, AC-19 | L | 1179 |
| DR7 | Serve reading and splitting over HTTP | http | DR5, DR6 | AC-06, AC-09, AC-13, AC-15, AC-16 | M | 398 |
| DR8 | Fill the card form with a reading | web | DR7 | AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08 | L | 1180 |
| DR9 | Offer the split and confirm all new documents in one window | web | DR7, DR8 | AC-11, AC-12, AC-13, AC-17, AC-18 | L | 1227 |
| DR10 | Walk reading and splitting in a browser | e2e | DR8, DR9 | AC-01, AC-03, AC-05, AC-06, AC-08, AC-12, AC-13, AC-17 | M | 479 |

**`est` is not effort.** No hours were recorded. It is derived from the lines PR #99 added in the task's files, tests included and generated code
excluded: S under 300, M under 1000, L from 1000.

## Parallel branches

By the task-lead log (plan.md): the core first, then the Gemini adapter and the web form side by side, then e2e; after the owner's first remark the
contract and the page cutter, then the split and its screen side by side, then e2e; after the third remark the one window.

## Self-check

`check-tasks.mjs docs/features/document-reading`, 2026-12-28:

tasks=10 phases=7 longest_chain=7 parallel_width=3
Stage-1 ACs covered 19/19; error codes used 16/16

| AC | Tasks |
|---|---|
| AC-01 | DR3, DR5, DR8, DR10 |
| AC-02 | DR5, DR8 |
| AC-03 | DR8, DR10 |
| AC-04 | DR1, DR5, DR8 |
| AC-05 | DR2, DR8, DR10 |
| AC-06 | DR3, DR5, DR7, DR8, DR10 |
| AC-07 | DR1, DR5, DR8 |
| AC-08 | DR5, DR8, DR10 |
| AC-09 | DR5, DR7 |
| AC-10 | DR2, DR3 |
| AC-11 | DR1, DR2, DR3, DR9 |
| AC-12 | DR2, DR4, DR6, DR9, DR10 |
| AC-13 | DR4, DR6, DR7, DR9, DR10 |
| AC-14 | DR6 |
| AC-15 | DR5, DR6, DR7 |
| AC-16 | DR6, DR7 |
| AC-17 | DR9, DR10 |
| AC-18 | DR9 |
| AC-19 | DR3, DR5, DR6 |

phases: 1:[DR1 DR2 DR4] 2:[DR3 DR5] 3:[DR6] 4:[DR7] 5:[DR8] 6:[DR9] 7:[DR10]

- WARN  DR3: no ao_layer (layer-order and org-filter checks skip it)
- WARN  DR4: no ao_layer (layer-order and org-filter checks skip it)

OK: 0 errors, 2 warnings

## Risks / hard rules

- Only `adapters/gemini` imports the Gemini SDK, only `adapters/pdfpages` imports pdfcpu (depguard).
- No SDK error, answer or file name reaches a log.
- A reading never writes a card.

## Notes

- DR3 and DR4 have no `ao_layer`: the skill has none for an adapter of an outside service, hence two warnings of the checker.
- Commits that fit no task: 2e7881a, a3a81a0, 08d3ec6 (plan and ADRs), 585d3c0, fbc9f43, db8508a (ticks of T47), the merges of `main`.
- The review ran in two rounds; findings, decisions and deferrals are in the [parent review](../../board-protocol/_review/review-2026-12-27-t47.md).

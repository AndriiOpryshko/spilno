---
skill: ao-break-tasks
slug: "protocol-page"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "../board-protocol/adr/"
contract: "contracts/"
feature_size: "M"
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# Epic - protocol-page

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).
>
> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **ADRs:** [board-protocol/adr](../../board-protocol/adr/) ·
> **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) ·
> **Context:** [CONTEXT.md](../CONTEXT.md) · **Tests:** [test-plan](../test-plan.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

A protocol is made on one page from a date to a text whose sums follow their documents.

## Scope

- **In:** US-01 to US-06; context governance; core and web.
- **Out:** PRD §3.

## Task map

The tasks are the logical changes of the merged commits, not a plan that was followed. Edges say what a change rests on.

```mermaid
flowchart LR
    subgraph domain
        PP1["PP1 decision text rules"]
    end
    subgraph migration
        PP2["PP2 contract and tables"]
    end
    subgraph app
        PP3["PP3 page use cases"]
    end
    subgraph web
        PP4["PP4 start from protocols"]
        PP5["PP5 protocol page screen"]
        PP6["PP6 values in the text"]
        PP8["PP8 current card and deletion"]
        PP9["PP9 review fixes"]
    end
    subgraph e2e
        PP7["PP7 e2e through the page"]
    end
    subgraph docs
        PP10["PP10 parent docs"]
    end
    PP1 --> PP3
    PP2 --> PP3
    PP3 --> PP4
    PP3 --> PP5
    PP5 --> PP6
    PP4 --> PP7
    PP6 --> PP7
    PP3 --> PP8
    PP6 --> PP8
    PP8 --> PP9
    PP9 --> PP10
```

## Tasks

| # | Task | Layer | Context | Blocked by | ACs | Est |
|---|---|---|---|---|---|---|
| PP1 | Add the rules of a decision text on document cards | domain | governance | - | AC-08, AC-10, AC-11, AC-14, AC-15 | M |
| PP2 | Add the contract and the tables of the page | migration | governance | - | AC-07, AC-16 | M |
| PP3 | Make and edit a protocol through the API | app | governance | PP1, PP2 | AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08, AC-09, AC-10, AC-11, AC-13, AC-14, AC-17, AC-18, AC-20 | L |
| PP4 | Start the work from the list of protocols | web | governance | PP3 | AC-01, AC-02, AC-16 | L |
| PP5 | Show and edit a protocol on one page | web | governance | PP3 | AC-04, AC-05, AC-07, AC-08, AC-09, AC-13, AC-14, AC-18 | L |
| PP6 | Put values of document cards into the text | web | governance | PP5 | AC-08, AC-10, AC-11, AC-12, AC-15 | L |
| PP7 | Take the browser specs through the page | e2e | governance | PP4, PP6 | AC-01, AC-07, AC-08, AC-10, AC-11, AC-12, AC-13, AC-15, AC-16 | M |
| PP8 | Show the sum of the card at once, delete documents, confirm in one press | web | governance | PP3, PP6 | AC-10, AC-11, AC-12, AC-19 | L |
| PP9 | Close the races and the lost input found in review | web | governance | PP8 | AC-04, AC-08, AC-09, AC-10, AC-14 | M |
| PP10 | Record the page in the board-protocol documents | docs | governance | PP9 | - | S |

**Est** is derived after the fact from the added lines of hand-written code in the commits (generated files and documents left
out): S up to 300, M up to 1 000, L above. PP4 is L for the 4 147 lines it removed. It is not a record of hours.

## Self-check

`check-tasks.mjs docs/features/protocol-page`, 0 ERROR:

```
tasks=10 phases=7 longest_chain=7 parallel_width=2
Stage-1 ACs covered 20/20; error codes used 11/11
phases: 1:[PP1 PP2] 2:[PP3] 3:[PP4 PP5] 4:[PP6] 5:[PP7 PP8] 6:[PP9] 7:[PP10]
OK
```

## Risks / hard rules

- Every query filters by `association_id` (ADR-0015); a card change writes nothing to a protocol (ADR-0020).
- Migrations 00056-00058 are on main and are not edited.

## Notes

- PP3 holds queries, use cases and handlers, and PP8 and PP9 hold core and web together, because their commits do; `ao_layer` names the main part.
- Replaced tasks of the parent: T17, T23, T37, T38 and the needs-review event of T21.
- Contract verdict: [api-sync-report](../contracts/api-sync-report.md). Open questions: PRD §8.

---
skill: ao-break-tasks
slug: "protocols-page"
prd: "PRD.md"
sad: "sad.md"
contract: "contracts/"
feature_size: "S"
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110", "task-lead log protocols-page"]
---

# Epic - protocols-page

> Written after the feature shipped, from PR #110, its commits, the task-lead log and [T50](../../board-protocol/tasks/T50-one-protocols-page.md).

> **PRD:** [PRD.md](../PRD.md) · **Design:** [sad.md](../sad.md) · **ADRs:** [sad §9](../sad.md#9-architecture-decisions) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

One page «Протоколи» with the search of the реєстр on the list of all protocols (PRD §2). In the parent it is one task, T50; here it is split by the changes really made.

## Scope

- **In:** US-01 to US-04; context governance; surfaces backend-service and web-frontend; the log filter of the proxy.
- **Out:** the page of one protocol, the PDF, numbering, signing and withdrawing (PRD §3).

## Task map

```mermaid
flowchart LR
    PG1["PG1 Search the protocol list like the реєстр"]
    PG2["PG2 Keep protocols and their registry on one page"]
    PG3["PG3 Show no number for a withdrawn protocol"]
    PG4["PG4 Filter the protocol list by status"]
    PG5["PG5 Compare text in one form and refuse broken text"]
    PG6["PG6 Check the date of a new protocol on the server"]
    PG7["PG7 Keep search text out of the proxy error log"]
    PG8["PG8 Let web tests end after the last load"]
    PG9["PG9 Specify the page in the parent documents"]
    PG1 --> PG2
    PG1 --> PG3
    PG2 --> PG4
    PG1 --> PG5
    PG3 --> PG5
    PG2 --> PG6
    PG4 --> PG6
    PG1 --> PG9
    PG2 --> PG9
    PG3 --> PG9
    PG4 --> PG9
    PG5 --> PG9
    PG6 --> PG9
    PG7 --> PG9
```

The edges show which change builds on which, read from the diff. The plan of the time had three parts: API, web with e2e, documents (task-lead log, plan.md).

## Tasks

| # | Task | Est | Changed lines |
|---|---|---|---|
| [PG1](./PG1-search-the-protocol-list.md) | Search the protocol list like the реєстр | L | 455 |
| [PG2](./PG2-one-page-with-two-tabs.md) | Keep protocols and their registry on one page | L | 540 |
| [PG3](./PG3-no-number-for-withdrawn.md) | Show no number for a withdrawn protocol | M | 283 |
| [PG4](./PG4-status-filter.md) | Filter the protocol list by status | S | 134 |
| [PG5](./PG5-compare-and-refuse-text.md) | Compare text in one form and refuse broken text | M | 152 |
| [PG6](./PG6-check-the-date-on-the-server.md) | Check the date of a new protocol on the server | S | 138 |
| [PG7](./PG7-keep-search-text-out-of-the-proxy-log.md) | Keep search text out of the proxy error log | S | 10 |
| [PG8](./PG8-let-web-tests-end-cleanly.md) | Let web tests end after the last load | S | 27 |
| [PG9](./PG9-specify-in-board-protocol.md) | Specify the page in the parent documents | M | 368 |

`est` is not a record of effort: it comes from the lines added and removed in the commits, without generated code: S up to 150, M up to 400, L above.

## Trial and review

- The owner tried the page twice: the first round gave PG3 and PG4, the second no comments (user-review.md).
- Round 1 of the review, on `2a2c695`, found no blocker and no leak between associations; its applied findings are PG5, PG6, PG7 and part of PG9.
- Round 2, over the fixes, found no blocker; the rest was deferred ([PRD §8](../PRD.md#8-open-questions)).

## Self-check

`check-tasks.mjs`, 2026-12-28: 9 tasks, 12 of 12 ACs and 4 of 4 error codes covered, 0 errors, 1 warning (PG8 has no `ao_layer`).

## Risks / hard rules

- Every query filters by association; typed text is never logged ([sad §8](../sad.md#8-crosscutting-concepts)).

## Notes

- PG8 has no AC and no `ao_layer`: it only made CI stable.
- Later changes on the same page: [protocol-pdf](../../protocol-pdf/PRD.md) (PR #109).

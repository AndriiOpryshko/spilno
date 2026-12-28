---
skill: ao-break-tasks
slug: "document-library"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "../board-protocol/adr/"
contract: "contracts/"
feature_size: "M"
retrospective: true
sources: ["PR #95", "PR #97"]
updated_at: "2026-12-28"
---

# Epic - document-library

> Written after the feature shipped, from the commits of PR #95 and PR #97 and [T45](../../board-protocol/tasks/T45-document-library-and-card.md).

> **PRD:** [PRD.md](../PRD.md) · **Design:** [sad.md](../sad.md) · **ADRs:** [board-protocol/adr](../../board-protocol/adr/) ·
> **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) ·
> **Context:** [CONTEXT.md](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

Documents of the association live in one library with versions, and only sums a person confirmed count as confirmed (PRD §2).
At the time the work was one task, T45; the ten tasks below group its commits by logical change and were not planned this way.

## Scope

- **In:** US-01..US-06; context `governance`; surfaces `[backend-service, web-frontend]`.
- **Out:** reading and splitting by a model, documents on agenda items (PRD §3).

## Task map

```mermaid
flowchart LR
    subgraph wiring
        DL3["DL3 add operations to the contract"]
    end
    subgraph migration
        DL2["DL2 migrate documents and cards"]
    end
    subgraph domain
        DL4["DL4 model the card"]
    end
    subgraph sqlc
        DL5["DL5 store and search documents"]
    end
    subgraph app
        DL6["DL6 serve the library"]
        DL7["DL7 keep the file on an unknown commit"]
        DL10["DL10 delete documents and confirm one sum"]
    end
    subgraph web
        DL8["DL8 build the library and card screens"]
        DL9["DL9 show the file beside the card"]
    end
    subgraph docs
        DL1["DL1 plan the library"]
    end
    DL2 --> DL5
    DL4 --> DL5
    DL3 --> DL6
    DL4 --> DL6
    DL5 --> DL6
    DL6 --> DL7
    DL6 --> DL8
    DL8 --> DL9
    DL7 --> DL10
```

The arrows show what each change builds on, not the order of the commits. DL1 stands alone: the checker lets no code task
depend on a docs task. The screens of DL10 build on DL8, which the layer order cannot express either.

## Tasks

| # | Task | Layer | Context | Blocked by | ACs | Est |
|---|---|---|---|---|---|---|
| [DL1](./DL1-plan-the-library.md) | Record the decision and the criteria of the document library | docs | governance | - | AC-01, AC-05, AC-10 | M |
| [DL2](./DL2-migrate-documents-and-cards.md) | Make the справа of a document optional and add card revisions | migration | governance | - | AC-01, AC-04, AC-07 | M |
| [DL3](./DL3-add-operations-to-the-contract.md) | Add the library operations to the live contract | wiring | governance | - | AC-01, AC-07, AC-10, AC-14, AC-15 | M |
| [DL4](./DL4-model-the-card.md) | Model the card, its confirmations and the state of its sums | domain | governance | - | AC-05, AC-08, AC-10, AC-11 | M |
| [DL5](./DL5-store-and-search-documents.md) | Store versions and cards, list and search the library | sqlc | governance | DL2, DL4 | AC-04, AC-13, AC-15 | M |
| [DL6](./DL6-serve-the-library.md) | Serve the library: upload, versions, card and confirmation | app | governance | DL3, DL4, DL5 | AC-01, AC-02, AC-03, AC-05, AC-06, AC-07, AC-08, AC-10, AC-12, AC-13 | L |
| [DL7](./DL7-keep-the-file-on-an-unknown-commit.md) | Keep the uploaded file when the outcome of the commit is unknown | app | governance | DL6 | AC-20 | M |
| [DL8](./DL8-build-the-library-and-card-screens.md) | Build the library and the card page | web | web | DL6 | AC-01, AC-02, AC-05, AC-07, AC-08, AC-11, AC-12, AC-15 | L |
| [DL9](./DL9-show-the-file-beside-the-card.md) | Show the file beside its card | web | web | DL8 | AC-16 | S |
| [DL10](./DL10-delete-documents-and-confirm-one-sum.md) | Delete a document and confirm the sums with one press | app | governance | DL7 | AC-06, AC-09, AC-10, AC-17, AC-18, AC-19 | L |

**Est** is derived from the size of the diff, not from time spent: added hand-written lines (tests included, generated code
left out) up to 150 = S, up to 600 = M, more = L. DL10 shares its commit with the protocol page, so its size is an upper bound.
One commit may serve several tasks (`e96b632`, `e5778e2`, `4a7e028`).

## Parallel branches

No dependency: DL1, DL2, DL3, DL4. DL7 and DL8 follow DL6 side by side. Longest chain: 5 (DL2 or DL4 → DL5 → DL6 → DL7 → DL10, or … → DL8 → DL9).

## Self-check

```
tasks=10 phases=5 longest_chain=5 parallel_width=4
Stage-1 ACs covered 20/20; error codes used 10/10

| AC | Tasks |
|---|---|
| AC-01 | DL1, DL2, DL3, DL6, DL8 |
| AC-02 | DL6, DL8 |
| AC-03 | DL6 |
| AC-04 | DL2, DL5 |
| AC-05 | DL1, DL4, DL6, DL8 |
| AC-06 | DL6, DL10 |
| AC-07 | DL2, DL3, DL6, DL8 |
| AC-08 | DL4, DL6, DL8 |
| AC-09 | DL10 |
| AC-10 | DL1, DL3, DL4, DL6, DL10 |
| AC-11 | DL4, DL8 |
| AC-12 | DL6, DL8 |
| AC-13 | DL5, DL6 |
| AC-14 | DL3 |
| AC-15 | DL3, DL5, DL8 |
| AC-16 | DL9 |
| AC-17 | DL10 |
| AC-18 | DL10 |
| AC-19 | DL10 |
| AC-20 | DL7 |

phases: 1:[DL1 DL2 DL3 DL4] 2:[DL5] 3:[DL6] 4:[DL7 DL8] 5:[DL10 DL9]

OK
```

## Risks / hard rules

- Every query filters by `association_id` (ADR-0015); card revisions are never updated (ADR-0019).
- No storage call inside a transaction; no personal data in logs.

## Notes

- The Definition of Done of T45 has no box ticked although the task is done; the boxes here are ticked only where a test or commit proves them.
- Reviews of PR #95 are listed in its body; they left no file in `_review/`.

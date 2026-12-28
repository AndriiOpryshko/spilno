---
skill: ao-break-tasks
slug: "contracts-missing-uah"
prd: "PRD.md"
sad: "sad.md"
feature_size: "XS"
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71", "PR #75", "issue #70"]
---

# Epic - contracts-missing-uah

> Written after the feature shipped, from PR #71, PR #75, issue #70, their code and commits.

> **PRD:** [PRD.md](../PRD.md) · **Design:** [sad.md](../sad.md) · **Contract:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

The головуючий lists the contracts in EUR or USD that still wait for their hryvnia equivalent (PRD §2).

## Scope

- **In:** one optional parameter of `listContracts`, context `finance` (PR #71), and the record of its reviews (PR #75).
- **Out:** a screen, a retry job, an index (PRD §3).

## Task map

The tasks are the changes really made, grouped from the commits; there was no plan by task at the time.

```mermaid
flowchart LR
    subgraph sqlc
        MU1["MU1 query filter"]
    end
    subgraph app
        MU2["MU2 filter on every page"]
    end
    subgraph http
        MU3["MU3 contract and handler"]
    end
    subgraph e2e
        MU4["MU4 isolation test"]
    end
    subgraph docs
        MU5["MU5 reviews recorded"]
    end
    MU1 --> MU2
    MU2 --> MU3
    MU3 --> MU4
    MU3 --> MU5
    MU4 --> MU5
```

## Tasks

| # | Task | Layer | Blocked by | ACs | Est | Commits |
|---|---|---|---|---|---|---|
| [MU1](./MU1-filter-the-contract-query-by-a-missing.md) | Filter the contract query by a missing equivalent | sqlc | - | AC-01, AC-02, AC-03 | M | `bca8f5a` |
| [MU2](./MU2-pass-the-filter-to-the-repository-on.md) | Pass the filter to the repository on every page | app | MU1 | AC-01, AC-03 | S | `21e84df` |
| [MU3](./MU3-take-uah-equivalent-missing-on-listcontracts-and.md) | Take uah_equivalent=missing on listContracts and refuse any other value | http | MU2 | AC-01, AC-02, AC-03, AC-05 | M | `631777d`, `21e84df`, `fb25840` |
| [MU4](./MU4-prove-that-the-filtered-list-stays-inside.md) | Prove that the filtered list stays inside its association | e2e | MU3 | AC-04 | S | `0f347b3`, `1359725` |
| [MU5](./MU5-record-the-code-review-and-the-security.md) | Record the code review and the security review | docs | MU3, MU4 | AC-04, AC-05 | S | `665d46c` |

`Est` is not an estimate made at the time and not hours: it is derived from the size of the diff, tests included, generated
code left out. S is up to about 150 changed lines, M up to about 400, L more.

## Parallel branches

None: one chain. In time the contract (`631777d`) came first, with a handler that did not filter yet; here it belongs to MU3 with the handler.

## Self-check

`check-tasks.mjs`, 2026-12-28:

```text
tasks=5 phases=5 longest_chain=5 parallel_width=1
Stage-1 ACs covered 5/5; error codes used 2/2
phases: 1:[MU1] 2:[MU2] 3:[MU3] 4:[MU4] 5:[MU5]
OK
```

| AC | Tasks |
|---|---|
| AC-01 | MU1, MU2, MU3 |
| AC-02 | MU1, MU3 |
| AC-03 | MU1, MU2, MU3 |
| AC-04 | MU4, MU5 |
| AC-05 | MU3, MU5 |

## Risks / hard rules

- Every read filters by `association_id` inside `db.InAssociation`.
- An unknown filter value must never answer the full list.

## Notes

- Merge commits: `4c8ea59` (#71), `915b429` (#75).
- No migration, so no data model here: see the [parent's](../../contract-uah-equivalent/data-model.md).
- The older [review report](../review-report.md) and [`_review/`](../_review/security-2026-12-01.md) are untouched.
- The test plan is inline in PRD §5 (size XS).

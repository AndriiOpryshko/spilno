---
skill: ao-break-tasks
slug: "association-requisites"
retrospective: true
sources: ["PR #106", "PR #107", "association-onboarding T137, T139", "task-lead logs association-requisites, required-marks"]
prd: "PRD.md"
sad: "sad.md"
feature_size: "M"
updated_at: "2026-12-28"
---

# Epic - association-requisites

> Written after the feature shipped, from PR #106 and #107, their commits, the task-lead logs and tasks [T137](../../association-onboarding/tasks/T137-association-contacts-accounts-fund.md) and [T139](../../association-onboarding/tasks/T139-mark-required-fields-in-the-remaining-forms.md).

> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **ADR:** [0009](../../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md) · **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Tests:** [test-plan](../test-plan.md) · **Context:** [CONTEXT](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker](./tracker.md)

## Goal

The board and the адміністратор of a self-hosted installation keep the contacts, accounts, fund, managing company and agreement of the ОСББ in one place, and forms show which fields are required (PRD §2).

## Scope

- **In:** US-01..US-05; contexts identity, finance, governance (all existing); API and web app.
- **Out:** PRD §3.

The work was planned and done as two tasks of the parent, T137 (PR #106) and T139 (PR #107). The ten tasks here group the commits by logical change; they are not a plan that existed at the time.

## Task map

```mermaid
flowchart LR
    subgraph migration
        AR1["AR1 tables"]
    end
    subgraph domain
        AR2["AR2 fund rules"]
    end
    subgraph http
        AR3["AR3 requisites, guard"]
        AR6["AR6 fund API, wiring"]
    end
    subgraph app
        AR4["AR4 fund save"]
    end
    subgraph sqlc
        AR5["AR5 linked documents"]
    end
    subgraph web
        AR7["AR7 settings tabs"]
        AR8["AR8 required marks"]
    end
    subgraph e2e
        AR9["AR9 end to end"]
    end
    subgraph docs
        AR10["AR10 docs"]
    end
    AR1 --> AR3
    AR1 --> AR4
    AR2 --> AR4
    AR1 --> AR5
    AR4 --> AR6
    AR5 --> AR6
    AR3 --> AR7
    AR6 --> AR7
    AR7 --> AR8
    AR7 --> AR9
    AR8 --> AR10
    AR9 --> AR10
```

## Size

`est` is derived from the diff without generated code: S up to 200 changed lines, M up to 800, L above. It is not an estimate made before the work nor the time spent.

## Self-check

| AC | Tasks |
|---|---|
| AC-01 | AR3, AR7, AR9 |
| AC-02 | AR3, AR7 |
| AC-03 | AR1, AR3, AR6 |
| AC-04 | AR4, AR6, AR7, AR9 |
| AC-05 | AR4, AR6 |
| AC-06 | AR2, AR4, AR6, AR7 |
| AC-07 | AR2, AR7 |
| AC-08 | AR2, AR4, AR6 |
| AC-09 | AR7, AR9 |
| AC-10 | AR5, AR6 |
| AC-11 | AR3, AR6, AR7, AR9 |
| AC-12 | AR3, AR6, AR7 |
| AC-13 | AR3, AR4, AR5 |
| AC-14 | AR2, AR6 |
| AC-15 | AR7 |
| AC-16 | AR8 |
| AC-17 | AR8 |
| AC-18 | AR8 |
| AC-19 | AR7 |

## What the reviews found

- **PR #106, first part** (task-lead log, association-requisites/review.md): eight reviewers, no blocker; two races, missing isolation tests, a NUL answering 500 and a missing upper bound were fixed in 1c2f434, 1102e4e and d740135, the docs in 0d23ba6. A second round found nothing important.
- **4c55e57 (tabs and flags)** was merged before its review. It was reviewed in PR #107: one important finding, fixed in 0447892 and 9c9ca04.
- **PR #107** (task-lead log, required-marks/review.md): no blocker; fixes in 9c9ca04, a403740, 1c84c06.
- Deferred items: [PRD §8](../PRD.md#8-open-questions).

## Risks / hard rules

- Every query of a scoped table filters `association_id` and runs in `db.InAssociation`.
- Money is an integer in kopiyky; the fee lives only in its contract.
- No import and no foreign key across contexts.
- No value of these records in a log or an error text.

## Notes

- `dc4b03c` (a line in `CLAUDE.md`) belongs to [self-hosted-setup](../../self-hosted-setup/PRD.md) and is in no task.
- Merge commits: 7d51d06 (#106), 74dd088 (#107).

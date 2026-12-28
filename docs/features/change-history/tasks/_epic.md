---
skill: ao-break-tasks
slug: "change-history"
retrospective: true
sources: ["PR #112", "task-lead log, plan.md, review.md"]
prd: "PRD.md"
sad: "sad.md"
adr_dir: "../../adr/"
contract: "contracts/"
feature_size: "M"
updated_at: "2026-12-28"
---

# Epic - change-history

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md).

> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **ADR:** [repo 0010](../../../adr/0010-keep-the-history-of-changes-in-governance.md) · **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

The board, the адміністратор and the ревізор can trace a changed setting or a deleted document to a person and a moment, for 3 years (PRD §2).

## Scope

- **In:** US-01..US-05; contexts governance, identity, finance; surfaces backend-service and web-frontend.
- **Out:** the Drive account change ([T138](../../association-onboarding/tasks/T138-move-the-storage-to-another-account.md)), the hosted installation, a purge job (PRD §3).

## Task map

```mermaid
flowchart LR
    CH1["CH1 create change records"]
    CH2["CH2 name the history fields"]
    CH3["CH3 query the history"]
    CH4["CH4 record list and forget"]
    CH5["CH5 list change history operation"]
    CH6["CH6 record identity and finance"]
    CH7["CH7 history tab"]
    CH8["CH8 required marks"]
    CH9["CH9 describe the history"]
    CH1 --> CH3
    CH2 --> CH3
    CH2 --> CH4
    CH3 --> CH4
    CH4 --> CH5
    CH4 --> CH6
    CH5 --> CH7
    CH6 --> CH9
    CH7 --> CH9
    CH8 --> CH9
```

## Tasks

| # | Task | Layer | Context | Blocked by | ACs | Est |
|---|---|---|---|---|---|---|
| [CH1](./CH1-create-change-records.md) | Create the append-only change_records table | migration | governance | - | AC-07, AC-08, AC-09 | S |
| [CH2](./CH2-name-the-history-fields.md) | Name the sections, actions and fields of an entry | domain | governance | - | AC-01 | S |
| [CH3](./CH3-query-the-history.md) | Query the records together with the stored versions | sqlc | governance | CH1, CH2 | AC-02, AC-04, AC-07, AC-09, AC-10 | M |
| [CH4](./CH4-record-list-and-forget.md) | Record template changes and keep the changes of deleted documents | app | governance | CH2, CH3 | AC-01, AC-02, AC-03, AC-04, AC-06, AC-07 | M |
| [CH5](./CH5-list-change-history-operation.md) | Serve listChangeHistory on a self-hosted installation | http | governance | CH4 | AC-08, AC-08b, AC-11 | M |
| [CH6](./CH6-record-identity-and-finance.md) | Record changes of the association, fund and storage; purge at start | app | identity | CH4 | AC-01, AC-03, AC-05, AC-07 | M |
| [CH7](./CH7-history-tab.md) | Show the history in the settings | web | governance | CH5 | AC-01, AC-02, AC-04, AC-08, AC-11, AC-12 | M |
| [CH8](./CH8-required-marks.md) | Mark the required fields of the split and the template form | ui | governance | - | AC-13 | S |
| [CH9](./CH9-describe-the-history.md) | Describe the history in the ADR, the parent documents and the guides | docs | governance | CH6, CH7, CH8 | AC-07, AC-12 | M |

The tasks group the commits by logical change; one commit can serve several tasks (`e632e91` holds CH1..CH5). The edges are reconstructed from what uses what, not from a recorded order.

**Estimates are derived, not recorded:** from the hand-written lines changed, without tests and generated code: S up to 100, M up to 400, L above.

## Parallel branches

The plan ran the required marks beside the backend (task-lead log, plan.md): CH8 has no dependency. Longest chain: CH1 → CH3 → CH4 → CH5 → CH7 → CH9.

## Self-check

`check-tasks.mjs`: 0 errors, 1 warning (CH8, see Notes).

- tasks=9 phases=6 longest_chain=6 parallel_width=3
- Stage-1 ACs covered 14/14; error codes used 4/4

| AC | Tasks |
|---|---|
| AC-01 | CH2, CH4, CH6, CH7 |
| AC-02 | CH3, CH4, CH7 |
| AC-03 | CH4, CH6 |
| AC-04 | CH3, CH4, CH7 |
| AC-05 | CH6 |
| AC-06 | CH4 |
| AC-07 | CH1, CH3, CH4, CH6, CH9 |
| AC-08 | CH1, CH5, CH7 |
| AC-08b | CH5 |
| AC-09 | CH1, CH3 |
| AC-10 | CH3 |
| AC-11 | CH5, CH7 |
| AC-12 | CH7, CH9 |
| AC-13 | CH8 |

## Reviews

Two rounds before the merge, no blocker (PR #112). Fixes of the first: `0a264fb`, `fb7e39d`, `64a9ceb`; the second corrected wording only. Deferred findings are in [PRD §8](../PRD.md).

## Risks / hard rules

- No value of an entry in a log, an error or a metric.
- Every branch of the list query filters `association_id` itself.
- No trigger; no import between contexts.

## Notes

- CH8 has no `ao_layer`: the marks needed no new operation, and the checker would ask a `web` task for one.
- [T140](../../association-onboarding/tasks/T140-history-of-changes.md) stays the task of record; its status was not updated after the merge.

---
skill: ao-break-tasks
slug: "protocol-pdf"
retrospective: true
sources: ["PR #109", "PR #114 (open)", "board-protocol T49", "task-lead log, review.md, user-review.md"]
prd: "PRD.md"
sad: "sad.md"
contract: "contracts/"
feature_size: "L"
updated_at: "2026-12-28"
---

# Epic - protocol-pdf

> Written after the feature shipped, from PR #109, its commits and [T49](../../board-protocol/tasks/T49-protocol-number-pdf-and-vote.md), which was the task the work ran on.

> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker](./tracker.md)

## Goal

The board votes on a stored PDF of its protocol, and a finished vote gives the number and the PDF to sign.

## Scope

- **In:** US-01–US-07; context `governance`, requisites from `identity`; core API and web.
- **Out:** PRD §3.

## Task map

```mermaid
flowchart LR
    PD1["PD1 Record the rules of the number, the PDF and the vote"]
    PD2["PD2 Let a print copy have no number"]
    PD3["PD3 Hold the states, the voted content and the sums in words"]
    PD4["PD4 Lay out a protocol as a PDF"]
    PD5["PD5 Store rounds, votes, copies and numbers"]
    PD6["PD6 Open the vote with a preview, vote, return"]
    PD7["PD7 Finish the vote, change the number or the date, renumber"]
    PD8["PD8 Answer the nine operations"]
    PD9["PD9 Vote, number, date and renumbering on the pages"]
    PD10["PD10 Walk the whole path in the browser"]
    PD11["PD11 Close what the review of PR #109 left"]
    PD3 --> PD4
    PD2 --> PD5
    PD3 --> PD6
    PD4 --> PD6
    PD5 --> PD6
    PD6 --> PD7
    PD6 --> PD8
    PD7 --> PD8
    PD8 --> PD9
    PD9 --> PD10
    PD8 --> PD11
```

## How the work was cut

The tasks are the logical changes of the PR, grouped by layer; they were not planned like this. The work went in two rounds: `96e1685`–`89fe968` gave the number at creation, `6e0779b`–`2770b6b` moved it to the end of the vote. `643c1f6` and `1e439e4` answer the reviews.

`est` comes from the hand-written lines added: S below 300, M below 700, L from 700. Hours were not recorded.

## Reviews

From the task-lead log, review.md, and PR #109:

- First round on `8a68495`: eight reviewers (requirements, code, security, two for simplicity, isolation, races, web contract). No blockers. Fixed in `643c1f6` and `1e439e4`.
- Second round on `017ce49`: nothing blocking or significant; three small items went to [PD11](./PD11-close-review-leftovers.md).
- The owner tried the second build on 2026-12-28 and answered «все ок».

## Follow-ups

- PR #114 (open): PD11.
- PR #113 (open): samples and layout, [protocol-sample](../../protocol-sample/PRD.md).
- T29 and T30 of the parent: signing and withdrawal.

## Notes

- `check-tasks` warns that PD4 has no `ao_layer`: the PDF adapter fits none of its layers.
- On `main` the parent tracker still says `review` for T49; PR #114 closes it.

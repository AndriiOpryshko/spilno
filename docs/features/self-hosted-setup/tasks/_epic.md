---
skill: ao-break-tasks
slug: "self-hosted-setup"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "docs/adr/"
contract: "contracts/"
feature_size: "M"
retrospective: true
sources: ["PR #100", "PR #101", "PR #103"]
updated_at: "2026-12-28"
---

# Epic - self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103, their code and the task-lead logs.

> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **ADRs:** [repo ADRs](../../../adr/) · **Data model:** [data-model](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker](./tracker.md)

## Goal

An ОСББ runs its own installation: its адміністратор opens and configures it in the browser, the board works, the ревізор reads, nobody else gets in.

## Scope

- **In:** PRD US-01..US-07; contexts `identity`, `governance`; surfaces API, web, command.
- **Out:** PRD §3; moving the storage ([T138](../../association-onboarding/tasks/T138-move-the-storage-to-another-account.md), todo).

## Task map

```mermaid
flowchart LR
    subgraph migration
        SH1["SH1 Make the author of the protocol settings optional"]
    end
    subgraph domain
        SH2["SH2 Decide access for the ревізор and the адміністратор"]
    end
    subgraph sqlc
        SH3["SH3 Read the one association and open it under a lock"]
    end
    subgraph app
        SH4["SH4 Admit the roster, check the installation at start, open by the command"]
        SH5["SH5 Keep the ревізор off the board and save settings without an author"]
    end
    subgraph http
        SH6["SH6 Expose the opening, the correction and the modes over the API"]
    end
    subgraph web
        SH7["SH7 Show one ОСББ, view-only access and the hint"]
        SH8["SH8 Open and configure the ОСББ in the browser"]
    end
    subgraph e2e
        SH9["SH9 Run the default mode end to end in CI"]
    end
    subgraph docs
        SH10["SH10 Describe the installation and record the decisions"]
    end
    SH1 --> SH3
    SH2 --> SH4
    SH3 --> SH4
    SH1 --> SH5
    SH4 --> SH6
    SH5 --> SH6
    SH6 --> SH7
    SH6 --> SH8
    SH7 --> SH8
    SH8 --> SH9
    SH9 --> SH10
```

## Tasks

| # | Task | Layer | Context | Blocked by | ACs | Est |
|---|---|---|---|---|---|---|
| [SH1](./SH1-make-the-author-of-the-protocol-settings-optional.md) | Make the author of the protocol settings optional | migration | governance | - | AC-16 | S |
| [SH2](./SH2-decide-access-for-the-auditor-and-the-admin.md) | Decide access for the ревізор and the адміністратор | domain | identity | - | AC-07, AC-10, AC-13 | S |
| [SH3](./SH3-read-the-one-association-and-open-it-under-a-lock.md) | Read the one association and open it under a lock | sqlc | identity | SH1 | AC-02, AC-06, AC-19 | M |
| [SH4](./SH4-admit-the-roster-check-the-installation-at-start-open-by-the-command.md) | Admit the roster, check the installation at start, open by the command | app | identity | SH2, SH3 | AC-05, AC-08, AC-09, AC-14, AC-19, AC-22 | L |
| [SH5](./SH5-keep-the-auditor-off-the-board-and-save-settings-without-an-author.md) | Keep the ревізор off the board and save settings without an author | app | governance | SH1 | AC-11, AC-12, AC-16, AC-21 | M |
| [SH6](./SH6-expose-the-opening-the-correction-and-the-modes-over-the-api.md) | Expose the opening, the correction and the modes over the API | http | identity | SH4, SH5 | AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-10, AC-13, AC-17, AC-18, AC-20, AC-21 | L |
| [SH7](./SH7-show-one-association-viewonly-access-and-the-hint.md) | Show one ОСББ, view-only access and the hint | web | identity | SH6 | AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-20 | L |
| [SH8](./SH8-open-and-configure-the-association-in-the-browser.md) | Open and configure the ОСББ in the browser | web | identity | SH6, SH7 | AC-01, AC-02, AC-04, AC-06, AC-07, AC-16, AC-17, AC-18, AC-21 | L |
| [SH9](./SH9-run-the-default-mode-end-to-end-in-ci.md) | Run the default mode end to end in CI | e2e | identity | SH8 | AC-01, AC-06, AC-08, AC-09, AC-10, AC-16, AC-20 | M |
| [SH10](./SH10-describe-the-installation-and-record-the-decisions.md) | Describe the installation and record the decisions | docs | identity | SH9 | AC-05, AC-19 | M |

The tasks group the commits by logical change; one commit often serves several tasks (`5fe061a` and `b1d5c94` most of all). The order is the layer order, not the calendar one: PR #100, #101, #103. `Est` is not a record of hours: it is derived now from the size of the change (S: one or two files, M: a few, L: many files or both PRs). The running record is the parent's: only PR #103 had a task there, [T136](../../association-onboarding/tasks/T136-set-up-the-association-in-the-browser.md).

## Self-check

`check-tasks.mjs` on 2026-12-28:

tasks=10 phases=8 longest_chain=8 parallel_width=2
Stage-1 ACs covered 22/22; error codes used 12/12

| AC | Tasks |
|---|---|
| AC-01 | SH6, SH8, SH9 |
| AC-02 | SH3, SH6, SH8 |
| AC-03 | SH6 |
| AC-04 | SH6, SH8 |
| AC-05 | SH4, SH10 |
| AC-06 | SH3, SH6, SH8, SH9 |
| AC-07 | SH2, SH6, SH8 |
| AC-08 | SH4, SH9 |
| AC-09 | SH4, SH7, SH9 |
| AC-10 | SH2, SH6, SH7, SH9 |
| AC-11 | SH5, SH7 |
| AC-12 | SH5, SH7 |
| AC-13 | SH2, SH6, SH7 |
| AC-14 | SH4 |
| AC-15 | SH7 |
| AC-16 | SH1, SH5, SH8, SH9 |
| AC-17 | SH6, SH8 |
| AC-18 | SH6, SH8 |
| AC-19 | SH3, SH4, SH10 |
| AC-20 | SH6, SH7, SH9 |
| AC-21 | SH5, SH6, SH8 |
| AC-22 | SH4 |

phases: 1:[SH1 SH2] 2:[SH3 SH5] 3:[SH4] 4:[SH6] 5:[SH7] 6:[SH8] 7:[SH9] 8:[SH10]

Result: OK, 0 errors

## Risks / hard rules

- An installation without the many-associations mode never serves two (SAD §10 QG-1).
- `associations` has no row-level policy: an update is guarded by the id alone.
- The check before the opening lock must stay: under the lock the seeded row's board members are invisible.

## Notes

- What the reviews found and what was fixed: `eed1f76`, `b70347f`, `0945590`, `855c81e`, `f12fd23` (PR #100); `c0db01a`, `17ad188`, `3062ed6`, `d9db349`, `1f81eb4` (PR #103). What was deferred is in [PRD §8](../PRD.md#8-open-questions).
- The contract verdict is PASS (with deferrals), see the [report](../contracts/api-sync-report.md).

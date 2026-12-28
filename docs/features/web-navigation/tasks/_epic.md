---
skill: ao-break-tasks
slug: "web-navigation"
prd: "PRD.md"
sad: "sad.md"
feature_size: "S"
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90", "PR #98", "PR #102"]
---

# Epic - web-navigation

> Written after the feature shipped, from PR #90, PR #98, PR #102, their code and commits.

> **PRD:** [PRD.md](../PRD.md) · **Design:** [sad.md](../sad.md) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

A signed-in person reaches every page by clicks, on a phone too, signs out, and finds pages, protocols and documents by typing (PRD §2).

## Scope

- **In:** the web app: PR #90 (WN1–WN4), PR #98 (WN5–WN8, with a part of WN8 from #90), PR #102 (WN9).
- **Out:** the API, migrations, a server-side search of protocols (PRD §3).

## Task map

The tasks are the changes really made, grouped from the commits; there was no plan by task at the time.

```mermaid
flowchart LR
    subgraph web
        WN1["WN1 site header"]
        WN2["WN2 phone menu"]
        WN3["WN3 sign-out"]
        WN4["WN4 entry waits"]
        WN5["WN5 settings area"]
        WN6["WN6 daily menu"]
        WN7["WN7 review fixes"]
        WN9["WN9 command search"]
    end
    subgraph e2e
        WN8["WN8 e2e and test plan"]
    end
    WN1 --> WN3
    WN2 --> WN3
    WN1 --> WN4
    WN1 --> WN5
    WN3 --> WN5
    WN2 --> WN6
    WN5 --> WN6
    WN4 --> WN7
    WN5 --> WN7
    WN5 --> WN8
    WN6 --> WN8
    WN7 --> WN8
    WN6 --> WN9
```

## Tasks

| # | Task | Layer | Blocked by | ACs | Est | Commits |
|---|---|---|---|---|---|---|
| [WN1](./WN1-show-a-header-with-links-and-a.md) | Show a header with links and a way back outside an association | web | - | AC-01, AC-02, AC-03 | M | `a0afa9d` |
| [WN2](./WN2-open-the-association-menu-on-a-phone.md) | Open the association menu on a phone and link the brand to the entry page | web | - | AC-04 | M | `a0afa9d`, `a7287c2` |
| [WN3](./WN3-end-the-session-with-and-leave-nothing.md) | End the session with «Вийти» and leave nothing on the screen | web | WN1, WN2 | AC-05, AC-06 | S | `a0afa9d`, `a7287c2` |
| [WN4](./WN4-wait-for-fresh-memberships-before-leaving-the.md) | Wait for fresh memberships before leaving the entry page | web | WN1 | AC-07 | S | `fa84609` |
| [WN5](./WN5-gather-settings-and-the-s-section-in.md) | Gather settings, заявки and the оператор's section in one frame with tabs | web | WN1, WN3 | AC-03, AC-09, AC-10 | L | `9c13c69` |
| [WN6](./WN6-keep-only-daily-work-in-the-association.md) | Keep only daily work in the association menu | web | WN2, WN5 | AC-08 | S | `9c13c69` |
| [WN7](./WN7-close-the-gaps-found-in-the-review.md) | Close the gaps found in the review of the settings area | web | WN4, WN5 | AC-02, AC-07, AC-11 | M | `fc95f39` |
| [WN8](./WN8-lead-the-e2e-suite-and-the-parent.md) | Lead the e2e suite and the parent test plan through the new places of the links | e2e | WN5, WN6, WN7 | AC-08, AC-10 | S | `a0afa9d`, `9c13c69`, `8e9be2e`, `fc95f39`, `bdb98b2` |
| [WN9](./WN9-make-open-pages-protocols-and-documents-and.md) | Make «Пошук і команди» open pages, protocols and documents and start a protocol | web | WN6 | AC-12, AC-13, AC-14, AC-15 | M | `3095687` |

`Est` is not an estimate made at the time and not hours: it is derived from the size of the diff, tests included, generated
code left out. S is up to about 150 changed lines, M up to about 400, L more.

## Parallel branches

WN1 and WN2 start together. The dependencies follow the code; in time the three PRs went one after another.

## Self-check

`check-tasks.mjs`, 2026-12-28:

```text
tasks=9 phases=5 longest_chain=5 parallel_width=2
Stage-1 ACs covered 15/15; error codes used 3/3
phases: 1:[WN1 WN2] 2:[WN4 WN3] 3:[WN5] 4:[WN6 WN7] 5:[WN9 WN8]
OK
```

| AC | Tasks |
|---|---|
| AC-01 | WN1 |
| AC-02 | WN1, WN7 |
| AC-03 | WN1, WN5 |
| AC-04 | WN2 |
| AC-05 | WN3 |
| AC-06 | WN3 |
| AC-07 | WN4, WN7 |
| AC-08 | WN6, WN8 |
| AC-09 | WN5 |
| AC-10 | WN5, WN8 |
| AC-11 | WN7 |
| AC-12 | WN9 |
| AC-13 | WN9 |
| AC-14 | WN9 |
| AC-15 | WN9 |

## Risks / hard rules

- The association stays in the address, never in the session (parent AC-04d).
- Hiding a link protects nothing; the server refuses.
- `apps/web/src/features/identity/reuse.test.tsx` guards the generated hooks and in-app links.

## Notes

- Merge commits: `ca9b4b8` (#90), `8be602d` (#98), `9f5bfc5` (#102).
- No contract, data model or migration: the diffs hold none.
- The test plan is inline in PRD §5 (size S).

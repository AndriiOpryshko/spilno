---
skill: ao-break-tasks
slug: "protocol-sample"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "../board-protocol/adr/"
contract: "contracts/"
feature_size: "L"
updated_at: "2026-12-28"
retrospective: false
state: in progress
snapshot: "4602796 + uncommitted changes, 2026-12-28 18:00"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Epic - protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

> **PRD:** [PRD.md](../PRD.md) · **Design:** [sad.md](../sad.md) · **Data model:** [data-model](../data-model.md) · **Contract:** [openapi.yaml](../contracts/openapi.yaml) ·
> **Context:** [CONTEXT.md](../CONTEXT.md) · **Tests:** [test-plan.md](../test-plan.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

Samples of items and of the layout, made by hand or from an example, and a preview of the whole protocol that is the real PDF.

## Scope

- **In:** US-01–US-05, context `governance` and one access rule in `identity`; backend and web.
- **Out:** PRD §3.

## Task map

```mermaid
flowchart LR
    PS1["PS1 specification"]
    PS2["PS2 preview-server"]
    PS3["PS3 preview-web"]
    PS4["PS4 migrations"]
    PS5["PS5 layouts-server"]
    PS6["PS6 layouts-web"]
    PS7["PS7 tables-server"]
    PS8["PS8 tables-web"]
    PS9["PS9 samples-server"]
    PS10["PS10 samples-web"]
    PS11["PS11 examples-server"]
    PS12["PS12 examples-web"]
    PS13["PS13 e2e"]
    PS2 --> PS3
    PS2 --> PS5
    PS4 --> PS5
    PS3 --> PS6
    PS5 --> PS6
    PS5 --> PS7
    PS7 --> PS8
    PS4 --> PS9
    PS5 --> PS9
    PS6 --> PS10
    PS8 --> PS10
    PS9 --> PS10
    PS9 --> PS11
    PS10 --> PS12
    PS11 --> PS12
    PS12 --> PS13
```

## Tasks

| # | Task | Layer | Context | Est | Blocked by | ACs |
|---|---|---|---|---|---|---|
| [PS1](./PS1-specification.md) | Specify samples, layouts and the preview in the parent documents | docs | governance | L | - | - |
| [PS2](./PS2-preview-server.md) | Show a чернетка as the PDF of the vote with marks | http | governance | L | - | AC-01, AC-02, AC-03, AC-05, AC-14 |
| [PS3](./PS3-preview-web.md) | Put the preview beside the texts | web | governance | M | PS2 | AC-01, AC-02, AC-03 |
| [PS4](./PS4-migrations.md) | Promote the six staged migrations | migration | governance | S | - | AC-09, AC-11, AC-12, AC-13, AC-16 |
| [PS5](./PS5-layouts-server.md) | Read the layout from a text and keep the association's own | http | governance | L | PS2, PS4 | AC-05, AC-09, AC-10, AC-11, AC-12, AC-14, AC-20, AC-21 |
| [PS6](./PS6-layouts-web.md) | Edit layouts and pick one for a чернетка | web | governance | M | PS3, PS5 | AC-05, AC-09, AC-10, AC-11 |
| [PS7](./PS7-tables-server.md) | Print tables typed in a text | http | governance | M | PS5 | AC-17 |
| [PS8](./PS8-tables-web.md) | Show and insert tables in the editor | web | governance | S | PS7 | AC-17 |
| [PS9](./PS9-samples-server.md) | Give samples three texts and propose by them | http | governance | L | PS4, PS5 | AC-04, AC-05, AC-13, AC-14, AC-16, AC-18, AC-19, AC-20, AC-21 |
| [PS10](./PS10-samples-web.md) | Turn «Шаблони рішень» into «Зразки» | web | governance | M | PS6, PS8, PS9 | AC-04, AC-05, AC-16, AC-18, AC-19 |
| [PS11](./PS11-examples-server.md) | Take an example apart and compose samples from it | http | governance | L | PS9 | AC-06, AC-07, AC-08, AC-14, AC-15, AC-16, AC-20 |
| [PS12](./PS12-examples-web.md) | Make samples from an example in one dialog | web | governance | L | PS10, PS11 | AC-06, AC-07, AC-08, AC-15, AC-16 |
| [PS13](./PS13-e2e.md) | Prove the whole path end to end | e2e | governance | M | PS12 | AC-01, AC-03, AC-04, AC-05, AC-06, AC-07, AC-09, AC-11, AC-12 |

## Order

The parent keeps all of this as one task, T51. PS2, PS3 and PS5–PS13 are the pieces 1a–6 of the lead's plan, PS1 is the specification and PS4 the
migrations. The lead runs them one after another in the order 1a, 1b, 2a, 2b, 3a, 3b, 4a, 4b, 5a, 5b, 6, each step a commit in PR #113.

## Notes

- `est` is required by the checker: PS1 and PS2 are sized by their diff, the others are a rough guess from the specification, not a promise of hours.
- `ao_layer: http` on a server piece means that it goes from the domain to the operation; the plan does not split it by layer.
- T51 on the branch still says `todo`; the lead's log says that piece 1a is being written.

## Risks / hard rules

- An old number of an example never stands unmarked; a separate test at every step.
- No text of a sample, example, protocol or answer in logs, errors, traces or metrics.
- Drive and Gemini are never called inside a transaction; the real Gemini is never called by a test.
- The numbers of the live migrations are checked again before the PR is ready.

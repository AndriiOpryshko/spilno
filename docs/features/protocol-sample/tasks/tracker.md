---
updated_at: "2026-12-28"
retrospective: false
state: in progress
snapshot: "e3825cb, 2026-12-28"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Tracker - protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

States: `todo` · `in_progress` · `blocked` · `review` · `done`.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [PS1](./PS1-specification.md) | Specify samples, layouts and the preview in the parent documents | docs | governance | Andrii Opryshko | L | - | - | review |
| [PS2](./PS2-preview-server.md) | Show a чернетка as the PDF of the vote with marks | http | governance | Andrii Opryshko | L | - | AC-01, AC-02, AC-03, AC-05, AC-14 | review |
| [PS3](./PS3-preview-web.md) | Put the preview beside the texts | web | governance | Andrii Opryshko | M | PS2 | AC-01, AC-02, AC-03 | review |
| [PS4](./PS4-migrations.md) | Promote the six staged migrations | migration | governance | Andrii Opryshko | S | - | AC-09, AC-11, AC-12, AC-13, AC-16 | review |
| [PS5](./PS5-layouts-server.md) | Read the layout from a text and keep the association's own | http | governance | Andrii Opryshko | L | PS2, PS4 | AC-05, AC-09, AC-10, AC-11, AC-12, AC-14, AC-20, AC-21 | review |
| [PS6](./PS6-layouts-web.md) | Edit layouts and pick one for a чернетка | web | governance | Andrii Opryshko | M | PS3, PS5 | AC-05, AC-09, AC-10, AC-11 | review |
| [PS7](./PS7-tables-server.md) | Print tables typed in a text | http | governance | Andrii Opryshko | M | PS5 | AC-17 | review |
| [PS8](./PS8-tables-web.md) | Show and insert tables in the editor | web | governance | Andrii Opryshko | S | PS7 | AC-17 | review |
| [PS9](./PS9-samples-server.md) | Give samples three texts and propose by them | http | governance | Andrii Opryshko | L | PS4, PS5 | AC-04, AC-05, AC-13, AC-14, AC-16, AC-18, AC-19, AC-20, AC-21 | review |
| [PS10](./PS10-samples-web.md) | Turn «Шаблони рішень» into «Зразки» | web | governance | Andrii Opryshko | M | PS6, PS8, PS9 | AC-04, AC-05, AC-16, AC-18, AC-19 | review |
| [PS11](./PS11-examples-server.md) | Take an example apart and compose samples from it | http | governance | Andrii Opryshko | L | PS9 | AC-06, AC-07, AC-08, AC-14, AC-15, AC-16, AC-20 | review |
| [PS12](./PS12-examples-web.md) | Make samples from an example in one dialog | web | governance | Andrii Opryshko | L | PS10, PS11 | AC-06, AC-07, AC-08, AC-15, AC-16 | review |
| [PS13](./PS13-e2e.md) | Prove the whole path end to end | e2e | governance | Andrii Opryshko | M | PS12 | AC-01, AC-03, AC-04, AC-05, AC-06, AC-07, AC-09, AC-11, AC-12 | review |

**Total:** 13 tasks: 13 in review (in code, PR #113 is a draft).

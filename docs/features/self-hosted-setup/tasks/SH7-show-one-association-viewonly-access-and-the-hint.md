---
id: SH7
title: "Show one ОСББ, view-only access and the hint"
layer: ui
ao_layer: web
context: identity
deps: [SH6]
acs: [AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-20]
adrs: ["0007"]
errors: [identity.board_only, governance.roster_entry_invalid]
files_hint: [apps/web/src/features/identity/shell/use-rights.ts, apps/web/src/features/identity/shell/admin-board-hint.tsx, apps/web/src/features/identity/shell/entry.ts, apps/web/src/features/governance/roster/roster-form.tsx, apps/web/src/i18n/uk.ts]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #101"]
updated_at: "2026-12-28"
---

# SH7 - Show one ОСББ, view-only access and the hint

> Written after the work, from PR #100, #101. Commits: `bd7129d`, `344343f`, `afbc26f`.

## Why

Without it the first real адміністратор saw every control gone and no reason (PR #101). **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-20 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md)

## What

`rightsOf` decides for all screens; the заявки, the оператор's section and the picker are gone in this mode; the roster form sets the посада; `AdminBoardHint` on «Протоколи» and «Документи».

## Definition of Done

- [x] Rights by role, the hint and the missing parts: `apps/web/src/features/identity/shell/self-hosted.test.tsx`.
- [x] Hints work while the fields are off (344343f): «keeps its hints working for a ревізор while every control is off» there.
- [x] The hint tried by hand at 1280 and 375 px (PR #101, Checks).
- [ ] `/code-review` and `/security-review` of PR #101: not run.

## Notes

PR #101 left e2e to CI, where it passed.

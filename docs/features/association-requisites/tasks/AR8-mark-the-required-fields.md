---
id: AR8
title: "Mark required fields and refuse a partly typed date"
layer: ui
ao_layer: web
context: identity
deps: [AR7]
acs: [AC-16, AC-17, AC-18]
adrs: []
errors: []
files_hint: ["apps/web/src/components/ui/label.tsx", "apps/web/src/features/finance/fund-form.tsx", "apps/web/src/features/identity/applications/filing-form.tsx", "apps/web/src/features/identity/operator/", "apps/web/src/features/governance/roster/roster-form.tsx", "apps/web/src/features/governance/protocols/meeting-dialog.tsx", "apps/web/src/features/governance/protocols/new-protocol-dialog.tsx", "apps/web/src/features/governance/documents/document-upload.tsx", "apps/web/src/test/required-marks.ts"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["4c55e57", "4edabd4", "9adbfb3", "21ecced", "a403740"]
---

# AR8 - Mark required fields and refuse a partly typed date

## Why

The owner asked for an asterisk on required fields; the forms of the settings got it in #106, the others in #107. Satisfies AC-16, AC-17, AC-18 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `Label` with `required` and `RequiredNote`; the control has `aria-required`.
- Marks follow the state: the company name, the date, the fee, the document of a decision.
- A term end typed in part is an error at the field; before, it was saved as «no end».

Commits: `4c55e57`, `4edabd4`, `9adbfb3`, `21ecced`, `a403740`.

## Definition of Done

- [x] The marks of each form: the tests named in [test-plan](../test-plan.md), AC-16 and AC-17.
- [x] Partly typed dates: `filing-form.test.tsx`, `roster-screen.test.tsx`.

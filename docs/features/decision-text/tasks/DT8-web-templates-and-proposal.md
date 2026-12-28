---
id: DT8
title: "Manage templates and show the proposal beside the person's text"
layer: ui
ao_layer: web
context: governance
deps: [DT6, DT7]
acs: [AC-01, AC-02, AC-06, AC-07, AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-16, AC-20, AC-22]
adrs: ["0023"]
errors: [governance.proposal_outdated, governance.template_conflict]
files_hint: [apps/web/src/features/governance/protocols/ask-proposal.tsx, apps/web/src/features/governance/protocols/proposal.tsx, apps/web/src/features/governance/protocols/agenda-item.tsx, apps/web/src/features/governance/settings/decision-templates.tsx, apps/web/src/features/governance/settings/template-form.tsx, apps/web/e2e/us17-propose-texts.spec.ts, docs/privacy.md]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, 3d4df8b, 65f6eaa, 55f27cc]
updated_at: "2026-12-28"
---

# DT8 - Manage templates and show the proposal beside the person's text

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-01, AC-02, AC-06, AC-07, AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-16, AC-20, AC-22 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
The button with its (i), the block with remarks, documents, answers and «Що змінити»; one press for several питання; the templates section; the walk-through in the browser and the privacy page.

Commits: `3d4df8b`, `65f6eaa`, `55f27cc`.

## Definition of Done
- [x] Nothing is sent without a press, nothing is in the form until taken - `proposal.test.tsx` «asking», «the proposal».
- [x] Templates - `decision-templates.test.tsx`.
- [x] Three walk-throughs - `us17-propose-texts.spec.ts`; e2e green in CI on 55f27cc (PR #105).
- [x] The owner tried it with the fake model, no remarks - task-lead log, `decision-text/user-review.md`.
- [ ] Full local hosted e2e run: 54 of 55 in PR #105, a tab crash that `main` had too.

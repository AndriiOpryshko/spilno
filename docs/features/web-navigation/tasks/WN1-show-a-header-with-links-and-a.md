---
id: WN1
title: "Show a header with links and a way back outside an association"
layer: ui
ao_layer: web
context: identity
deps: []
acs: [AC-01, AC-02, AC-03]
adrs: ["association-onboarding/0001"]
errors: [identity.not_operator]
files_hint: ["apps/web/src/features/identity/shell/site-header.tsx", "apps/web/src/features/identity/shell/site-header.test.tsx", "apps/web/src/routes/__root.tsx"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90"]
---

# WN1 - Show a header with links and a way back outside an association

> Written after the feature shipped, from PR #90. Commits: `a0afa9d`.

## Why

Pages outside an association had no menu and no way back. [PRD](../PRD.md) AC-01, AC-02, AC-03; [SAD](../sad.md) §6. [association-onboarding ADR-0001](../../association-onboarding/adr/0001-serve-the-operator-back-office-as-an-operator-only-section-of-the-web-app.md).

## What

`SiteHeader` in the root route: home, «Мої заявки», «Оператор» for the оператор, and «Назад» from a record to its list. WN5 later moved «Назад» into `BackLink` and took the header off the settings area.

## Definition of Done

- [x] Links by role and no header on the sign-in page: `site-header.test.tsx`.
- [x] «Назад» leads to the list, not to the browser history: `settings-shell.test.tsx` «keeps `from` across the tabs, into a record and back».
- [x] PR #90: `eslint` and `tsc` of the web part, 576 unit and 119 story tests passed.

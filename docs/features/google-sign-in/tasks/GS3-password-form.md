---
id: GS3
title: "Add the password form"
layer: ui
ao_layer: web
context: identity
deps: [GS1]
acs: [AC-07, AC-08, AC-08b]
adrs: ["0005"]
errors: []
files_hint: [apps/web/src/features/identity/shell/password-sign-in-page.tsx, apps/web/src/routes/sign-in_.password.tsx, apps/web/src/i18n/uk.ts]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #87"]
updated_at: "2026-12-28"
---

# GS3 - Add the password form

> Written after the feature shipped, from PR #87, its code and the ADR below. Commits: `0f2e549`.

## Why

`startSignIn` leads to a form when the password is the спосіб входу ([sad](../sad.md) §6 Flow 2).
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-07, AC-08, AC-08b.

## What

- Route `/sign-in/password` with the form; the query cache is cleared after a sign-in.
- Texts for a wrong login or password, a password that is off, and any other failure.

## Definition of Done

- [x] `password-sign-in-page.test.tsx`: 204, 401, 501 and 500 (run by `pnpm --filter @spilno/web` tests; PR #87 reports 487 web unit tests)

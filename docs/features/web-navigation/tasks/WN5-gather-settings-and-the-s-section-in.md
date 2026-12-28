---
id: WN5
title: "Gather settings, заявки and the оператор's section in one frame with tabs"
layer: ui
ao_layer: web
context: identity
deps: [WN1, WN3]
acs: [AC-03, AC-09, AC-10]
adrs: ["association-onboarding/0001", "association-onboarding/0002", "association-onboarding/0009"]
errors: [identity.not_operator]
files_hint: ["apps/web/src/features/identity/shell/settings-shell.tsx", "apps/web/src/features/identity/shell/settings-shell.test.tsx", "apps/web/src/features/identity/shell/settings-shell.stories.tsx", "apps/web/src/routes/applications.tsx", "apps/web/src/routes/operator.tsx", "apps/web/src/routes/o.$associationId.tsx"]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #98"]
---

# WN5 - Gather settings, заявки and the оператор's section in one frame with tabs

> Written after the feature shipped, from PR #98. Commits: `9c13c69`.

## Why

Each of these pages had a frame of its own. [PRD](../PRD.md) AC-03, AC-09, AC-10; [SAD](../sad.md) §6. [association-onboarding ADR-0001](../../association-onboarding/adr/0001-serve-the-operator-back-office-as-an-operator-only-section-of-the-web-app.md), [association-onboarding ADR-0002](../../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md), [association-onboarding ADR-0009](../../association-onboarding/adr/0009-treat-the-operator-role-and-a-roster-membership-as-independent-grants-on-one-account.md).

## What

`SettingsShell` with the way back and tabs by role, rendered by three routes; `?from=` keeps the association in the address. Addresses and access checks did not change.

## Definition of Done

- [x] Tabs per person, the active tab, `from`: `settings-shell.test.tsx`.
- [x] Stories `Member`, `Operator`, `WithoutAssociation` in `settings-shell.stories.tsx`.
- [x] PR #98 on `bdb98b2`: `mise run lint` and `mise run test` passed.

## Notes

PR #100 hides the tabs in an installation for one association.

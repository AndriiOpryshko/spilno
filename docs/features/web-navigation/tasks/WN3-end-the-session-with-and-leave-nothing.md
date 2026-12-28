---
id: WN3
title: "End the session with «Вийти» and leave nothing on the screen"
layer: ui
ao_layer: web
context: identity
deps: [WN1, WN2]
acs: [AC-05, AC-06]
adrs: ["board-protocol/0003"]
errors: [identity.session_required]
files_hint: ["apps/web/src/features/identity/shell/sign-out-button.tsx", "apps/web/src/features/identity/shell/site-header.test.tsx", "apps/web/src/routes/o.$associationId.tsx"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90"]
---

# WN3 - End the session with «Вийти» and leave nothing on the screen

> Written after the feature shipped, from PR #90. Commits: `a0afa9d`, `a7287c2`.

## Why

The API had `signOut`, the app had no button for it. [PRD](../PRD.md) AC-05, AC-06; [SAD](../sad.md) §6. [board-protocol ADR-0003](../../board-protocol/adr/0003-sign-in-with-oidc-and-postgres-sessions.md).

## What

One `SignOutButton` for every frame. After a review finding the end of the session became a full load of `/sign-in` from the options of the hook, not of `mutate()`.

## Definition of Done

- [x] 204 and 401 load the sign-in page anew, also when the button is gone: `site-header.test.tsx`.
- [x] A failure keeps the person on the page with an alert: `site-header.test.tsx`, story `Mobile`.
- [x] PR #90: browser back after sign-out showed no association data, a manual check in Chromium.

---
id: SH8
title: "Open and configure the ОСББ in the browser"
layer: ui
ao_layer: web
context: identity
deps: [SH6, SH7]
acs: [AC-01, AC-02, AC-04, AC-06, AC-07, AC-16, AC-17, AC-18, AC-21]
adrs: ["0008"]
errors: [identity.association_already_connected, identity.application_invalid, identity.storage_has_files, identity.storage_account_personal]
files_hint: [apps/web/src/features/identity/shell/not-opened-page.tsx, apps/web/src/features/identity/association/association-form.tsx, apps/web/src/features/identity/association/association-data-form.tsx, apps/web/src/features/identity/storage/storage-line.tsx, apps/web/src/routes/o.$associationId.settings.tsx]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #103"]
updated_at: "2026-12-28"
---

# SH8 - Open and configure the ОСББ in the browser

> Written after the work, from PR #103. Commits: `16b44d0`, `3062ed6`.

## Why

The person who installs spilno sets it up on screen, not on the server. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-01, AC-02, AC-04, AC-06, AC-07, AC-16, AC-17, AC-18, AC-21 · [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

`NotOpenedPage` with three fields; «Дані ОСББ», the protocol settings and «Сховище» in «Налаштування»; the link to reconnect or change the account; the reason when the storage status cannot be read.

## Definition of Done

- [x] The first run and its refusals: «the first run» in `self-hosted.test.tsx`.
- [x] The reconnect link and the unavailable storage: `storage-line.test.tsx`.
- [x] The owner tried an empty and an opened installation (task-lead log, installation-setup/user-review.md).
- [x] `mise run lint` and `mise run test` green (PR #103, Checks).

## Notes

The tabs of «Налаштування» came with PR #106. 3062ed6 is a review fix.

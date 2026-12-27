---
id: T136
title: "Set up the association in the browser"
layer: "wiring"
deps: []
acs: ["AC-31", "AC-31b", "AC-31c", "AC-32", "AC-32b", "AC-32c", "AC-33"]
files_hint:
  - "services/core/"
  - "apps/web/src/features/identity/"
  - "apps/web/e2e/self-hosted.spec.ts"
  - "docs/"
owner: "Andrii Opryshko"
estimate: "L"
status: "in_progress"
---

# T136 — Set up the association in the browser

## Why

[Repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md): the person who installs spilno sets it up on screen, not with commands on the server.

**Satisfies:** [PRD §5](../PRD.md) AC-31, AC-31b, AC-31c, AC-32, AC-32b, AC-32c, AC-33 and [board-protocol AC-83](../../board-protocol/PRD.md) · **Blocked by:** —

## What

- `openAssociation` and `updateAssociation`; `api open-association` on the same locked path.
- The first-run form, «Дані ОСББ» and «Сховище» in «Налаштування»; the account choice until the first file.
- The protocol settings saved by the admin off the board, with no author.

## Definition of Done

- [ ] Acceptance: The admin of an installation without an association opens it in the browser, the board and the admin correct its data, the admin off the board saves the protocol settings, and the storage account changes until the first file exists; `mise run lint`, `mise run test` and `mise run e2e` are green.

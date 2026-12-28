---
id: GS9
title: "Refuse the development sign-in off the same machine"
layer: app
ao_layer: app
context: identity
deps: [GS8]
acs: [AC-10c]
adrs: ["0007"]
errors: []
files_hint: [services/core/internal/identity/adapters/oidc/dev.go, services/core/cmd/api/main.go, services/core/cmd/api/open_association.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100"]
updated_at: "2026-12-28"
---

# GS9 - Refuse the development sign-in off the same machine

> Written after the feature shipped, from PR #100, its code and the ADR below. Commits: `8778e66`, `b70347f`.

## Why

The development sign-in lets anyone in as anyone; nothing stopped it on a server.
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-10c.

## What

- The API and `api check` refuse it unless `SPILNO_WEB_ORIGIN` is set to a local address; a missing one is refused too.

## Definition of Done

- [x] AC-10c: `TestDevSignInIsRefusedOffLocalhost`, `TestDevSignInServesOnlyThisMachine`
- [x] PR #100 reports `mise run lint` and `mise run test` passed

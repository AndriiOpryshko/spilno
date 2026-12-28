---
id: SH4
title: "Admit the roster, check the installation at start, open by the command"
layer: app
ao_layer: app
context: identity
deps: [SH2, SH3]
acs: [AC-05, AC-08, AC-09, AC-14, AC-19, AC-22]
adrs: ["0007"]
errors: [identity.not_current_member]
files_hint: [services/core/cmd/api/main.go, services/core/cmd/api/open_association.go, services/core/internal/identity/app/memberships.go, services/core/internal/identity/app/signin.go, services/core/internal/identity/adapters/oidc/dev.go, scripts/deploy-vps.sh]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100"]
updated_at: "2026-12-28"
---

# SH4 - Admit the roster, check the installation at start, open by the command

> Written after the work, from PR #100. Commits: `5fe061a`, `8778e66`, `b70347f`, `eed1f76`, `855c81e`.

## Why

Whoever is let in, and whether the installation may serve at all, is decided before any page. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-05, AC-08, AC-09, AC-14, AC-19, AC-22 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md)

## What

`AdmitRoster` and the адміністратор in `Memberships`; the API and `api check` refuse several associations and the development sign-in off localhost; `api open-association` works without a голова; failures are logged by SQLSTATE.

## Definition of Done

- [x] Who signs in, and that nothing is stored for the rest: `TestInstallationSignInAdmitsTheAdminAndTheRoster`, `TestGoogleSignInAdmitsTheRoster`.
- [x] Several associations are refused: `TestRunRefusesSeveralAssociations`, `TestCheck`.
- [x] The development sign-in is refused off localhost: `TestDevSignInIsRefusedOffLocalhost`.
- [x] The deploy keeps the old version on a refusal: tried by hand (PR #100, Checks).
- [x] `mise run lint` and `mise run test` green (PR #100, Checks).

## Notes

The development sign-in check came from the owner's remark on the stand (8778e66); the unset address and the driver's text in the log from the reviews. The deploy script's own line is in 3dc906b.

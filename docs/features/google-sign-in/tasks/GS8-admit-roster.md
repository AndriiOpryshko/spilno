---
id: GS8
title: "Admit the адміністратор and the roster, show «Немає доступу» to others"
layer: app
ao_layer: app
context: identity
deps: [GS5]
acs: [AC-03, AC-03b, AC-04, AC-04b]
adrs: ["0007"]
errors: [identity.not_current_member]
files_hint: [services/core/internal/identity/signin.go, services/core/internal/identity/app/signin.go, services/core/internal/identity/adapters/oidc/google.go, services/core/internal/identity/adapters/http/handler.go, services/core/cmd/api/main.go, apps/web/src/features/identity/shell/no-access-page.tsx]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100"]
updated_at: "2026-12-28"
---

# GS8 - Admit the адміністратор and the roster, show «Немає доступу» to others

> Written after the feature shipped, from PR #100, its code and the ADR below. Commits: `5fe061a`, `855c81e`, `bd7129d`.

## Why

[ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md): the board and the ревізор enter too. Only the sign-in part of these commits belongs here; the rest is in [self-hosted-setup](../../self-hosted-setup/PRD.md).
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-03, AC-03b, AC-04, AC-04b.

## What

- The gate `SignInConfig.Admit`: `AdmitRoster`, or `AdmitOperator` when hosted; asked before an account is stored.
- A person not admitted is redirected to `/no-access`, which offers another account.

## Definition of Done

- [x] AC-03: `TestGoogleSignInAdmitsTheRoster`, `TestInstallationSignInAdmitsTheAdminAndTheRoster`
- [x] AC-03b: the latter and `TestGuardRefusesEveryoneOffTheRoster`
- [x] AC-04: `TestGoogleSignInSendsAPersonNotAdmittedToNoAccess`, `apps/web/e2e/self-hosted.spec.ts`
- [x] AC-04b: `TestAdmission`
- [x] PR #100 reports `mise run lint` and `mise run test` passed
- [ ] Real Google in this mode: PR #100 lists it as not tried

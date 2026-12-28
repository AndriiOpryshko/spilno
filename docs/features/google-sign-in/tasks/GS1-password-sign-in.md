---
id: GS1
title: "Sign the оператор in with a configured password"
layer: app
ao_layer: app
context: identity
deps: []
acs: [AC-07, AC-08, AC-08b]
adrs: ["0005"]
errors: [identity.session_required]
files_hint: [services/core/internal/identity/adapters/oidc/password.go, services/core/internal/identity/app/signin.go, services/core/internal/identity/adapters/http/handler.go, services/core/api/openapi.yaml, services/core/cmd/api/main.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #87"]
updated_at: "2026-12-28"
---

# GS1 - Sign the оператор in with a configured password

> Written after the feature shipped, from PR #87, its code and the ADR below. Commits: `8538cb1`.

## Why

The server had no usable sign-in ([ADR 0005](../../../adr/0005-temporary-operator-password-sign-in.md)).
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-07, AC-08, AC-08b.

## What

- `oidc.Password`, a provider that verifies one login and one password.
- Operation `signInWithPassword`; a wrong login and a wrong password answer the same.
- `main.go` turns it on with `SPILNO_OPERATOR_PASSWORD` and refuses it together with the development sign-in (no test, PRD §8).

## Definition of Done

- [x] AC-07: `TestPasswordSignInOpensAnOperatorSession`
- [x] AC-08: `TestPasswordSignInRefusesTheSameWay`
- [x] AC-08b: `TestPasswordSignInIsOffByDefault`
- [x] PR #87 reports `mise run lint` and `go test ./...` passed

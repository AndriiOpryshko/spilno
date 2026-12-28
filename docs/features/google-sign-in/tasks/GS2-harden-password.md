---
id: GS2
title: "Harden the password sign-in"
layer: app
ao_layer: app
context: identity
deps: [GS1]
acs: [AC-09, AC-10b, AC-13, AC-13b]
adrs: ["0005"]
errors: [identity.session_required]
files_hint: [services/core/internal/identity/adapters/oidc/password.go, services/core/internal/identity/app/signin.go, services/core/internal/identity/password_signin_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #87"]
updated_at: "2026-12-28"
---

# GS2 - Harden the password sign-in

> Written after the feature shipped, from PR #87, its code and the ADR below. Commits: `ea62a25`, `8f8dfe8`.

## Why

The review of PR #87 found sessions outliving a password change and unsafe settings accepted.
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-09, AC-10b, AC-13, AC-13b.

## What

- Session tokens are hashed with a key derived from the password; reading a session and signing out, which existed before, use the same hash.
- Start refuses a login that is not an email, a password outside 20-200 characters, and a site that is neither https nor local.

## Definition of Done

- [x] AC-09: `TestChangingThePasswordEndsItsSessions`
- [x] AC-10b: `TestPasswordSignInProviderRefusesWeakSettings`, `TestPasswordSignInProviderAcceptsSafeOrigins`
- [x] AC-13, AC-13b: `TestSignInGivesAVerifiedPersonAnAccountAndSession`, `TestNoSessionIsRefused` (older than this task)
- [x] PR #87 reports `mise run lint` and `go test ./...` passed

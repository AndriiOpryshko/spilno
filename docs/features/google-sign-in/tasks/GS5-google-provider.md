---
id: GS5
title: "Sign in with one allowed Google account"
layer: app
ao_layer: app
context: identity
deps: [GS1, GS2]
acs: [AC-01, AC-02, AC-05, AC-06, AC-09b, AC-10, AC-10b]
adrs: ["0006"]
errors: [identity.session_required]
files_hint: [services/core/internal/identity/adapters/oidc/google.go, services/core/internal/identity/adapters/postgres/queries/identity.sql, services/core/internal/identity/app/signin.go, services/core/internal/identity/signin.go, services/core/cmd/api/main.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #92"]
updated_at: "2026-12-28"
---

# GS5 - Sign in with one allowed Google account

> Written after the feature shipped, from PR #92, its code and the ADR below. Commits: `c863f5a`, `53e08cb`.

## Why

[ADR 0006](../../../adr/0006-one-google-account-signs-in-and-holds-the-files.md): one Google account signs in.
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-01, AC-02, AC-05, AC-06, AC-09b, AC-10, AC-10b.

## What

- `oidc.Google`: code with PKCE; signature, issuer, audience, expiry, nonce and the verified address are checked.
- `MoveAccount` keeps the account opened with the password.
- `main.go` refuses to start with a second спосіб входу or without `GOOGLE_*`.
- A refusal leaves its reason in the server log (`53e08cb`, the part in `app/signin.go`). GS8 changed later who is let in.

## Definition of Done

- [x] AC-01, AC-02: `TestGoogleSignInOpensASessionForTheAllowedAccount`, `TestGoogleSignInKeepsThePasswordAccount`
- [x] AC-05, AC-06: `TestGoogleSignInRefusesEveryoneElse`, `TestSignInCallbackNeedsTheCookieOfItsState` (older than this task)
- [x] AC-09b, AC-10b: `TestAllowingAnotherAccountEndsGoogleSessions`, `TestGoogleSignInRefusesUnsafeSettings`
- [x] PR #92 reports `mise run lint` and the Go part of `mise run test` passed
- [ ] AC-10: no test of the refusal in `main.go`

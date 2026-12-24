---
status: accepted
date: 2026-12-24
---

# 0005 Temporary password sign-in for the оператор

## Context and problem statement

Board-protocol ADR-0003 chose OIDC, but its adapter is not built. The deployed server had no way to sign in, and
the development shim signs anyone in as the оператор, so it must never run there.

## Decision outcome

One login (`SPILNO_OPERATOR_EMAIL`) and one password (`SPILNO_OPERATOR_PASSWORD`) come from the server's env file.
`GET /identity/sign-in` redirects to a form; `POST /identity/sign-in/password` opens an ordinary session. It is a
`SignInProvider` like the others, so removing it later touches neither sessions nor access rules. The API refuses
to start with a password under 20 characters or together with the development shim.

### Consequences

- Good: the server is usable now, and the password never enters git, an image or GitHub.
- Changing the password, or moving to another provider, ends every session opened with the old one: session
  tokens are hashed with a key derived from the password.
- Bad: only the оператор can sign in; members of an association still need OIDC.
- Bad: failed attempts are not limited. The length requirement makes guessing impractical; add a limit before
  opening the site if a person chooses the password.
- The password is safe in transit only over HTTPS or an SSH tunnel.
- Remove this when the OIDC adapter exists.

---
status: superseded by 0006 where Google sign-in is configured
date: 2026-12-24
---

# 0005 Temporary password sign-in for the оператор

## Context and problem statement

Board-protocol ADR-0003 chose OIDC, but its adapter is not built. The deployed server had no way to sign in, and
the development shim signs anyone in as the оператор, so it must never run there.

## Decision outcome

One login (`SPILNO_OPERATOR_EMAIL`) and one password (`SPILNO_OPERATOR_PASSWORD`) come from the server's env file.
`GET /identity/sign-in` redirects to a form; `POST /identity/sign-in/password` opens an ordinary session. It is a
`SignInProvider` like the others, so removing it later does not change the access rules. The API refuses to start
with a password outside 20-200 characters, together with the development shim, or when `SPILNO_WEB_ORIGIN` is
neither https nor localhost.

### Consequences

- Good: the server is usable now, and the password never enters git, an image or GitHub.
- Changing the password, or moving to another provider, ends every session opened with the old one: session
  tokens are hashed with a key derived from the password.
- Bad: only the оператор can sign in; members of an association still need OIDC.
- Bad: failed attempts are not limited. The length requirement makes guessing impractical; add a limit before
  opening the site if a person chooses the password.
- The password is safe in transit only over HTTPS or an SSH tunnel, hence the check of the origin.
- The login is not a secret: the web bundle shows the same address to applicants.
- Remove this when the OIDC adapter exists. The оператор then gets a new account, and the refusal to decide one's
  own application compares accounts (association-onboarding ADR-0009): move the old account to the new issuer, or
  the оператор could approve an application filed under the password.

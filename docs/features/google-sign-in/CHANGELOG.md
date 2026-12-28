# Changelog — google-sign-in

> Written after the feature shipped, from PR #87, #92; members since #100 and the documents of this folder.

## google-sign-in — people enter with their Google account

**PRs:** #87, #92; members since #100. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** a server with spilno has a real sign-in. The адміністратор and everyone on the current roster enter with Google; anyone else sees «Немає доступу» and nothing about them is stored. The адміністратор's own account may also hold the association's files; spilno asks Google Drive only for files it created itself.

**Why:** the provider chosen in the design was not built, and the development sign-in lets anyone in as anyone. Decisions: [repo ADR 0005](../../adr/0005-temporary-operator-password-sign-in.md) (a temporary password for one person), [repo ADR 0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /identity/sign-in` (`startSignIn`)
- `GET /identity/sign-in/callback` (`completeSignIn`)
- `POST /identity/sign-in/password` (`signInWithPassword`)
- `GET /identity/session` (`getSession`)

**Operational notes:**

- Migrations: none.
- Config: the three ways to sign in exclude each other: `SPILNO_GOOGLE_SIGN_IN`, `SPILNO_OPERATOR_PASSWORD` (the address in `SPILNO_OPERATOR_EMAIL` only) or, on localhost only, `SPILNO_DEV_SIGN_IN`. Two at once stop the API at start.
- A change of the password ends the sessions opened with it.

**Acceptance criteria:** 21, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

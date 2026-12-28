---
status: superseded in part by 0007
date: 2026-12-27
---

# 0006 One Google account signs in and holds the files

## Context and problem statement

Board-protocol ADR-0003 chose OIDC with Google. For the first release the product owner wants one person in: their own
Gmail account signs in, keeps the files, and spilno touches a single Drive folder. Three earlier rules stand in the way
of one person doing everything: any verified address may sign in (association-onboarding ADR-0004), a member's own
address may not hold the storage (ADR-0008, AC-28b), and nobody approves their own заявка (ADR-0009).

## Decision outcome

`SPILNO_GOOGLE_SIGN_IN=true` turns the Google provider on. It lets in exactly the account `SPILNO_OPERATOR_EMAIL` and
refuses every other before an account or a session is stored. While it is on:

- that one address, and no other member's, may connect its own Drive as the association's storage;
- the оператор opens their association on the server with `api open-association`, as «підключено вручну, без витягу»
  (AC-29). The refusal to decide one's own заявка is not changed. A later запит на передачу ends their term, as
  after a confirmed голова (AC-19).

The storage consent asks for `drive.file` only. It reaches the files spilno created, for Drive and Docs alike. The
`documents` scope, which opens every document of the account, is dropped.

### Consequences

- Good: a stranger with a Google account gets nothing, and a leaked refresh token opens only spilno's own files.
- The account opened with the password (ADR 0005) moves to Google at the first sign-in, so its заявки stay its own.
- Changing `SPILNO_OPERATOR_EMAIL` ends every session. Only one way to sign in may be on; the API refuses to start otherwise.
- Bad: other members of the board cannot sign in. Letting them in means replacing the single address by the roster
  (ADR-0004) and moving the files to an account of the association, which `identity.storage_has_files` refuses today.

  > **Amended 2026-12-28** by [ADR 0011](0011-move-the-files-through-spilno-when-the-drive-account-changes.md): the
  > account may be changed with files, spilno moves them; `identity.storage_has_files` is gone.

- Bad: a print template must be created by spilno itself; with `drive.file` it cannot read one a person made.

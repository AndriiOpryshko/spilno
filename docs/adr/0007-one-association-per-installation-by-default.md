---
status: accepted
date: 2026-12-27
---

# 0007 One installation serves one association by default

## Context and problem statement

Not every association will trust a third-party system to read its documents and check something in them. The product
owner wants an association to be able to run spilno itself, with a Google account named at installation as its admin,
who can add others: the board, the ревізор, perhaps co-owners as viewers. Until now one server served many
associations through applications an оператор reviewed (association-onboarding), and ADR 0006 let one Google account
in.

## Decision outcome

One installation is one association. This is the default and the variant that is tested. The variant with many
associations stays in the code behind `SPILNO_HOSTED=true`: nothing was deleted, it is not developed further, and its
future is decided later.

- The admin is the Google account in `SPILNO_OPERATOR_EMAIL` (`OPERATOR_EMAIL` in the server env file). There is no
  admin panel. The admin always has access, whatever the roster says.
- The admin and the current members of the board add people, set their positions and connect the Google Drive.
- A new position, ревізор, reads everything the board reads and changes nothing. The API enforces it
  (`403 identity.board_only`).
- An admin who is not on the board reads, manages people and connects the storage, but writes no protocols, documents
  or settings: those records name a roster entry as their author.

  > **Amended 2026-12-27** by [ADR 0008](0008-the-admin-configures-the-installation-in-the-browser.md): the admin off the board saves the protocol settings, with no
  > author, and corrects the association's name, code and address.

- A verified Google account signs in if it is the admin or is on the current roster. Everyone else is refused before an
  account or a session is stored and lands on `/no-access`. Access ends with the term. `SPILNO_GOOGLE_SIGN_IN` still
  turns Google on.
- Files stay on the association's Google Drive, preferably an account of the association rather than a personal Gmail:
  after the first file another account cannot be connected (`identity.storage_has_files`).

  > **Amended 2026-12-28** by [ADR 0011](0011-move-the-files-through-spilno-when-the-drive-account-changes.md): another
  > account may be connected at any time; the files are moved to it.

- Applications, the оператор's section and the association picker are off in the API and the web app
  (`404 identity.hosted_only`).
- With more than one association in the database the API refuses to start and names `SPILNO_HOSTED=true`. A direct
  start applies pending schema migrations first; association data is untouched. `api check`, which the deploy script
  runs before it, does the same check and changes nothing. `api open-association` refuses a second association.

  > **Amended 2026-12-27** by [ADR 0008](0008-the-admin-configures-the-installation-in-the-browser.md): the command is no longer the only way to open the
  > association, the admin also does it in the browser.

- A roster entry never changes between the board and the ревізор (`422 governance.roster_entry_invalid` on
  `/position`): its latest position applies to the whole term. End it and add a new one.
- Also changed with `SPILNO_HOSTED=true`: a Google account that is not let in now lands on `/no-access`, with a link
  to sign in with another account, instead of a `401`.
- Co-owners as viewers are not in the first version.

The storage and `drive.file` decisions of ADR 0006 stay.

### Consequences

- Good: an association can keep its database on its own machine, under its own Google OAuth client, with no one else
  operating the system.
- Good: the board and the ревізор sign in, not one account only.
- Bad: documents do not stay on that machine. They are on Google Drive and sign-in goes through Google.
- Bad: every installation creates its own OAuth client, updates itself and makes its own database copies; automatic
  backups do not exist.
- Bad: whoever controls the machine and its env file controls the admin address and the database.
- Bad: two variants share the code, and the hosted one is kept working but not developed.

## Considered alternatives

- Only the admin manages people: rejected, the owner chose that the board manages them too.
- Several admins set on screen: rejected, one address set at installation needs no panel and no rights of its own.
- Files on the local disk: postponed, a possible later task.
- A separate code base for the self-hosted variant: rejected, two copies would drift.
- A read-only role limited to signed protocols: rejected, the ревізор checks the board's work and reads what the board
  reads.

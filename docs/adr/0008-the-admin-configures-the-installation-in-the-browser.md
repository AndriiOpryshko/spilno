---
status: accepted
date: 2026-12-27
---

# 0008 The admin configures the installation in the browser

## Context and problem statement

[ADR 0007](0007-one-association-per-installation-by-default.md) made one installation serve one association. It could
be opened only by a command on the server, its name, code and address could not be corrected, and an admin who is not
on the board could not save the protocol settings. The person who installs spilno needs the server for what belongs on
a screen.

## Decision outcome

This amends ADR 0007 and applies only without `SPILNO_HOSTED=true`. With it everything stays as before, and the two new
operations answer `404 identity.self_hosted_only`.

- **First run.** On an installation without an association the admin opens it in the browser with its name, ЄДРПОУ and
  address: the admin only (`403 identity.not_operator`), once (`409 identity.association_already_connected`). Nobody is
  seated as голова. The admin then lands in «Налаштування». `api open-association` stays and takes the same path: an
  advisory lock and a re-check in the opening transaction, so simultaneous openings make one association.
- **Association data.** The board and the admin change the name, code and address in «Налаштування» → «ОСББ» (a tab) →
  «Дані ОСББ». The ревізор only sees them; a вимкнене ОСББ refuses. No history is kept, the last save wins. The contacts, the bank
  account, the fund and the managing company are edited there too, under the same rules
  ([ADR 0009](0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)).
- **Protocol settings.** The admin off the board saves them; such a revision has no author (NULL). Protocols and
  documents stay with the board.
- **Storage.** «Сховище», in the settings and on the card: the same Google account reconnects at any time, another one
  only until the first file exists (`has_files` in the storage status). The Google consent offers the account choice.

  > **Amended 2026-12-28** by [ADR 0011](0011-move-the-files-through-spilno-when-the-drive-account-changes.md): with
  > files, another account starts a move of every file instead of a refusal.

### Consequences

- Good: after the deploy the installation is set up without the server's command line.
- Good: an admin who does not sit on the board can finish the setup alone.
- Bad: nothing records who changed the association's name, code or address, or what they were before. A signed
  protocol's snapshot does not hold these values.

  > **Amended 2026-12-28** by [ADR 0010](0010-keep-the-history-of-changes-in-governance.md): the history of changes
  > now keeps both, and «No history is kept» above no longer holds; the last save still wins.

- Bad: of two people editing at once, the later save silently wins.
- Bad: a settings revision by the admin does not say who saved it.
- Bad: another account connected while the very first file is uploading is accepted, because the file is not recorded
  yet; its row then points to the old account's Drive. Deleting that document and uploading it again repairs it.

  > **Amended 2026-12-28** by [ADR 0011](0011-move-the-files-through-spilno-when-the-drive-account-changes.md): closed,
  > an upload checks the account again, under a lock, when it records the file.

## Considered alternatives

- Only the server command: rejected, it needs the server again for every fresh installation and cannot correct a typo.
- The admin joins the board first: rejected, whoever installs spilno need not be a board member, and a roster entry
  would claim an office they do not hold.
- An account as the author of settings: rejected, an author is a roster entry everywhere, and a null one already means
  «the admin» in `board_member_revisions`.
- A unique constraint instead of an advisory lock: rejected, the seeded row and the hosted mode need many rows.

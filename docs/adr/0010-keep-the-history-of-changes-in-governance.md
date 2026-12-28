---
status: accepted
date: 2026-12-28
---

# 0010 Keep the history of changes in governance

## Context and problem statement

The association's data, requisites, fund and storage connection are overwritten in place, decision templates are
updated or deleted, and a deleted document takes its cards with it. Nothing said who changed an account number or what
it was before ([ADR 0008](0008-the-admin-configures-the-installation-in-the-browser.md),
[ADR 0009](0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)). The product owner now wants a
history: who, when, which field, the old and the new value, readable by the board, the ревізор and the admin for 3 years
([association-onboarding PRD](../features/association-onboarding/PRD.md) US-12). The board roster, the protocol
settings, the document cards and the uploads already are append-only rows with an author.

## Decision drivers

- One fact is stored once.
- A change and its record commit together.
- One association never sees another's data (RLS).
- A context imports another only through its `module.go`.
- The values hold personal data: none may reach a log or an error.

## Decision outcome

- **One table, `change_records`, owned by governance**, for what leaves no trace: association data, requisites, fund,
  storage account, decision templates and deleted documents. governance already owns five of the eight sources, so the
  list is one query of one context: `UNION ALL` of the table with the existing revisions and uploads. A revision is not
  recorded a second time.
- **identity and finance write through a function port** wired in `cmd/api`, on the transaction of the save. Keys are
  the contract's `ChangeHistoryField`; equal values are dropped, and a save that changes nothing writes nothing. The
  saved row is locked before the old values are read; a template is guarded by its revision instead.
- **The values are JSONB**, the changed fields only, never queried by content. No foreign key points at anything that
  may be deleted.
- **The author is text**: the name on the roster that day and the sign-in address, so they stay after the person leaves.
- **A deletion of documents** (a document, a справа, a split) first copies what the history reads from their rows into
  the table, with the original times and authors, then adds a `deleted` record.
- **Append-only**: RLS with `FORCE`, `UPDATE` revoked from `spilno_app`, a restrictive policy that lets it delete only
  records older than 3 years, no trigger.
- **3 years**: the list leaves out anything older. Older records of the table are deleted when the next record is
  written and when the API starts, per association. Revisions and uploads are the program's own data and stay.

The list exists only without `SPILNO_HOSTED=true` (the hosted settings page has no tabs, requisites or fund); records
are written in both modes, except for an association that approving a заявка creates.

### Consequences

- Good: no new context; one query pages the whole history.
- Bad: personal data is kept a second time, the old values too: names, addresses, phone, IBAN, ЄДРПОУ, card texts,
  also of deleted documents ([privacy](../privacy.md)). Correcting a value does not erase the old one.
- Bad: with no change and no restart an expired record stays in the database, never in the list. A job replaces the
  start-up purge when a worker exists (board-protocol T14).
- Bad: the list leaves out a key it does not know, so a renamed field must keep its old key, or old records lose it.
- Bad: a new write path that does not call the port is silently missing from the history.
- Bad: versions of the roster and protocol settings saved by the admin off the board have no author.
- Neutral: the history of the overwritten data starts at the update; no past author is invented.
- Neutral: the migration is `00073` and `00072` stays unused. goose refuses a lower number that appears after a higher
  one was applied, so the next migration (PR #109) takes a later number.

> **Amended 2026-12-28** by [ADR 0011](0011-move-the-files-through-spilno-when-the-drive-account-changes.md): a move of
> the storage writes into the section `storage` with two new keys, `storage_move_to` (a move started or cancelled) and
> `files_left_behind` (finished without some files). The author of the switch is whoever started the move, or whoever finished it
> without the unreadable files; a check again does not change it.

## Considered alternatives

- A separate `history` context: rejected, the whole context wiring, and it would read governance's revisions through a
  facade to page them together with its own table.
- A table per context, merged in the browser: rejected, three lists cannot be paged as one.
- A platform package that writes: rejected, the table would belong to no context, and naming the actor and the
  documents needs governance.
- An SQL view over the sources: rejected, the query also takes the documents being deleted and filters each branch by
  association.
- Triggers: rejected, the migration rules forbid them, and a trigger knows neither the author's name nor which save is
  one change.
- A row per field instead of JSONB: rejected, eight forms of different types, only ever shown, never queried.

---
status: Living
retrospective: true
sources: ["PR #112", "docs/adr/0010", "docs/features/association-onboarding"]
updated_at: "2026-12-28"
---

# Domain Context — change-history

> Written after the feature shipped, from PR #112, its code and [association-onboarding CONTEXT](../association-onboarding/CONTEXT.md).

історія змін, реквізити ОСББ and фонд are defined in [association-onboarding](../association-onboarding/CONTEXT.md); shared terms such as член правління, ревізор, адміністратор and справа in [board-protocol](../board-protocol/CONTEXT.md). This file adds only what the history itself needs.

## Glossary

- запис історії — one save, upload, connection or deletion as the history shows it: who, when, what it is about and the changed fields. NOT a version (the full stored state of a roster entry, of the protocol settings or of a card).
- автор зміни — the signed-in person who made the change, with the name on the roster and the mail as of that moment. NOT the person or document the entry is about.
- строк історії — the 3 years an entry is shown. NOT how long the program keeps the versions of the roster, settings and cards: those stay.

## Invariants

- A change and its entry are saved together or not at all.
- A save that changes nothing, or is refused, leaves no entry; a change leaves exactly one.
- An entry can never be edited, and never deleted before it is 3 years old.
- An entry older than 3 years is never shown.
- A deletion of a document always keeps its name, last card values and earlier card changes until each is 3 years old.
- No token, key or folder of the storage can be in an entry, only the account's address.
- A value of an entry never appears in a log or an error.

## Sentinel errors

The feature adds no code. The list answers with these existing ones:

- `identity.session_required`
- `identity.not_current_member`
- `identity.association_disabled`
- `identity.self_hosted_only`

## Org-filter invariant

- Column `association_id`; every read and write runs in `db.InAssociation`, and `change_records` has a forced row-level policy (association-onboarding [ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)).
- Every branch of the list query also filters `association_id` itself, because the policy of `board_member_revisions` shows people their own rows of other associations.
- Miss: a person off the roster gets `identity.not_current_member`; there is no lookup by entry id, so no `*_not_found`.

## Out of scope

- An audit log of reads and sign-ins; the оператор's events on an association's card (`AssociationEvent`).

---
status: Living
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71", "issue #70"]
---

# Domain Context — contracts-missing-uah

> Written after the feature shipped, from PR #71, its code and [contract-uah-equivalent](../contract-uah-equivalent/CONTEXT.md).

Shared terms are defined elsewhere: гривневий еквівалент and офіційний курс in
[contract-uah-equivalent](../contract-uah-equivalent/CONTEXT.md); головуючий, член правління and ревізійна комісія in
[board-protocol](../board-protocol/CONTEXT.md); вимкнене ОСББ in [association-onboarding](../association-onboarding/CONTEXT.md).

## Glossary

- договір без еквівалента — a contract in EUR or USD whose [гривневий еквівалент](../contract-uah-equivalent/CONTEXT.md) is not stored yet. NOT a contract in UAH, which never has an equivalent.

## Invariants

- A contract in UAH never counts as a договір без еквівалента.
- The filter only narrows the list: it never adds a contract, changes the order or changes a contract.
- An unknown filter value is refused; it never falls back to the full list.

## Sentinel errors

The feature adds no code. It relies on two that exist:

- `identity.not_current_member` — the person is not on the association's roster today
- `identity.association_disabled` — the association is a вимкнене ОСББ

## Org-filter invariant

Every read filters by `association_id` and runs inside `db.InAssociation`, where the row-level security policy of
`contracts` hides other associations' rows on its own
([association-onboarding ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)).
A person off the roster gets `identity.not_current_member` before anything is read; a list has no `*_not_found` answer.

## Out of scope

Storing or recomputing an equivalent: the parent feature owns it.

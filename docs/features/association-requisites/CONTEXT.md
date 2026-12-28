---
retrospective: true
sources: ["PR #106", "PR #107", "docs/adr/0009", "task-lead logs association-requisites, required-marks"]
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
---

# Context — association-requisites

> Written after the feature shipped, from PR #106 and #107, their code and [association-onboarding CONTEXT](../association-onboarding/CONTEXT.md).

## Glossary

Defined by the parents and used here unchanged:

- фонд: [association-onboarding CONTEXT](../association-onboarding/CONTEXT.md).
- управляюча компанія, член правління, адміністратор, ревізійна комісія: [board-protocol CONTEXT](../board-protocol/CONTEXT.md).

Added here:

- реквізити ОСББ — the association's own phone, mail, IBAN and bank. NOT its name, ЄДРПОУ and address («Дані ОСББ», [self-hosted-setup](../self-hosted-setup/PRD.md)); NOT the fund's account.
- договір — the library document with the main contract between the ОСББ and the управляюча компанія. NOT the contract record of finance.
- додаткова угода — the library document by which the company manages the fund; its date and the винагорода belong to it.
- внесок — the contribution to the fund, in kopiyky per m² a month.
- винагорода — the company's service fee, in kopiyky a month. Stored only as the amount of one contract of finance.
- період суми — whether a contract's amount is its whole value (`one_off`) or what is paid every month (`month`).

## Invariants

- An association always has at most one fund and at most one record of the винагорода.
- The винагорода and the date of the додаткова угода are always given together or both empty.
- «Фондом керує управляюча компанія» can never be on without «ОСББ працює з управляючою компанією».
- A value that a flag rules out can never be stored.
- With a company its name is always given.
- Money is always a whole number of kopiyky, above zero and at most 99 999 999 999 999 for the внесок and the винагорода.
- A document the fund links can never be deleted or split.
- A contract without a stored period always reads as one-off.
- A refusal never repeats the typed value.

## Sentinel errors

- `identity.session_required` (existing)
- `identity.not_current_member` (existing)
- `identity.board_only` (existing)
- `identity.association_disabled` (existing)
- `identity.self_hosted_only` (existing)
- `identity.application_invalid` (existing; broken requisites)
- `governance.document_in_use` (existing; now also for a document the fund links)
- `governance.case_in_use` (existing; now also for a справа with such a document)

A broken fund is refused with the list of fields and no code (PRD §8).

## Org-filter invariant

Every query of `association_requisites`, `association_funds` and the fund's contract filters by `association_id` and runs inside `db.InAssociation`; both tables have the RLS policy `association_isolation` with `FORCE`. A person off the roster gets `identity.not_current_member` before anything is read, whether or not the association exists. A document id of another association is «not in the library». Decision: [ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md).

## Out of scope

Printing, the history of changes and the first run: see [PRD §3](./PRD.md#3-non-goals).

---
status: Living
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110", "docs/features/board-protocol/CONTEXT.md"]
---

# Domain Context — protocols-page

> Written after the feature shipped, from PR #110, its code and [board-protocol CONTEXT](../board-protocol/CONTEXT.md).

протокол правління, реєстр протоколів, пункт протоколу, знятий з розгляду, член правління and ревізійна комісія (ревізор) are defined in [board-protocol](../board-protocol/CONTEXT.md); вимкнене ОСББ in [association-onboarding](../association-onboarding/CONTEXT.md). Only the terms of this page are here.

## Glossary

- «Протоколи» — the one page that lists the association's protocols; it has two tabs and one search. NOT the page of one protocol.
- «Усі» — the first tab: every protocol in any state, newest created first. NOT the реєстр протоколів.
- «Підписані рішення» — the second tab, which is the реєстр протоколів in the app: one row per decision of a signed protocol, newest meeting first. NOT a list of protocols: a protocol with two decisions has two rows.
- пошук протоколів — the form shared by both tabs: контрагент, предмет, сума (from–to), дата засідання (from–to); «Статус» is on «Усі» only. NOT «Пошук і команди» (⌘K), which looks for pages, protocols and documents by name.
- підписані значення — the name, counterparty, sum and date kept with a decision when its protocol was signed; a later change of a card does not touch them. NOT the current card of the document.

## Invariants

- A signed protocol is always found by its підписані значення; any other protocol, a withdrawn one included, by its current wording and cards.
- All conditions of a search always meet on one decision or one item; counterparty and sum on one document of that item.
- A знятий з розгляду protocol is never shown with a number and never has a row in «Підписані рішення».
- The search text never enters the page address, a log, a span or a metric.
- The check of the date in «Новий протокол» never refuses a protocol and never depends on the filters of the page.

## Sentinel errors

- `governance.search_invalid` — a reversed range or period, or text with a NUL character or invalid UTF-8; every broken filter is named.
- `identity.session_required` — no session.
- `identity.not_current_member` — the person may not read this association.
- `identity.association_disabled` — «Усі» of a вимкнене ОСББ; «Підписані рішення» stays readable.

## Org-filter invariant

Every query filters by `association_id`, the joined tables of the list search included, inside `db.InAssociation`, with row-level security behind it ([ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md), [association-onboarding ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)). A person outside the association gets `identity.not_current_member`; a link to a document of another association matches nothing.

## Out of scope

The page of one protocol ([protocol-page](../protocol-page/PRD.md)); the PDF, the vote and numbering ([protocol-pdf](../protocol-pdf/PRD.md)).

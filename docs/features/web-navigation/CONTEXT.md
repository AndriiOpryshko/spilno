---
status: Living
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90", "PR #98", "PR #102"]
---

# Domain Context — web-navigation

> Written after the feature shipped, from PR #90, #98, #102, their code and [association-onboarding](../association-onboarding/CONTEXT.md).

Shared terms are defined elsewhere: оператор, заявка на підключення, запит на передачу and вимкнене ОСББ in
[association-onboarding](../association-onboarding/CONTEXT.md); член правління, ревізійна комісія and адміністратор in
[board-protocol](../board-protocol/CONTEXT.md).

## Glossary

- меню ОСББ — the links of daily work inside one association: «Протоколи», «Документи», «ОСББ», «Правління», and «Налаштування» apart from them. NOT the шапка сайту, which is shown outside an association.
- шапка сайту — the line on top of pages that have no other frame (the entry page, «Немає доступу», an unknown address), with the links home and the sign-out. NOT the frame of the розділ налаштувань.
- розділ налаштувань — one frame with tabs around the settings of an association, the person's заявки, the form of a заявка and the оператор's section. NOT the protocol settings alone, which are one tab of it.
- «Пошук і команди» — the window that opens pages, finds protocols and documents and starts a new protocol. NOT the search of the реєстр протоколів, which is on its own page.

## Invariants

- The association a person came from is in the address of the page, never in the session.
- An association is named and linked only to a person on its roster.
- A failed sign-out never looks like a finished one.
- A failed search never says that nothing was found.
- A link hidden from a person protects nothing: the server refuses on its own.

## Sentinel errors

The feature adds no code. The screens act on these existing ones:

- `identity.session_required` — the session has ended: sign-in page, and a sign-out that got it counts as done
- `identity.not_current_member` — «Немає доступу»
- `identity.not_operator` — «Немає доступу»

## Org-filter invariant

No query was added. The window «Пошук і команди» reads protocols and documents of the association in the address through
existing operations, which filter by `association_id`
([association-onboarding ADR-0002](../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md),
[ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)). A person off the roster
gets `identity.not_current_member`.

## Out of scope

What stands on the pages themselves: their own features own it.

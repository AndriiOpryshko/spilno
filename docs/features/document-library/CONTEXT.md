---
status: Living
retrospective: true
sources: ["PR #95", "PR #97", "board-protocol CONTEXT.md"]
updated_at: "2026-12-28"
---

# Domain Context — document-library

> Written after the feature shipped, from PR #95, its code and [board-protocol CONTEXT](../board-protocol/CONTEXT.md).

Defined in [board-protocol CONTEXT](../board-protocol/CONTEXT.md) and used here unchanged: **документ ОСББ**, **картка
документа**, **справа**, **кошторис робіт**, **член правління**, **ревізійна комісія** (ревізор), **адміністратор**,
**чернетка**, **знятий з розгляду**. **Вимкнене ОСББ** and **історія змін** are in
[association-onboarding CONTEXT](../association-onboarding/CONTEXT.md).

## Glossary

- версія документа — one uploaded file of a документ ОСББ with its own картка; a newer one replaces it and it stays readable. NOT a revision of the картка (the file is the same).
- замінена версія — a версія that a newer one replaced: its картка is read-only and it takes no further version. NOT a deleted document.
- підтверджена сума — a sum of the картка that a named person confirmed at a recorded time; it stays confirmed while the sum is unchanged. NOT a saved sum (saving confirms nothing).
- стан сум — how far the sums of a картка can be trusted: «Заповніть картку», «Без сум», «Перевірте суми», «Підтверджено». NOT the state of a protocol.

## Invariants

- A document always belongs to exactly one association; it may belong to no справа.
- A replaced version can never be changed or replaced again.
- A saved revision of a картка is never edited; every save and every confirmation adds a new one.
- Changing a sum always drops the confirmation of that sum and of no other.
- A document is never «Підтверджено» while a present sum is unconfirmed or, with all three present, «Без ПДВ» + «ПДВ» differs from «Сума до сплати».
- A new version never starts with sums or confirmations of the earlier one.
- A document something rests on can never be deleted.

## Sentinel errors

- `governance.file_invalid`
- `governance.document_superseded`
- `governance.document_card_conflict`
- `governance.document_in_use`
- `governance.storage_unavailable`
- `governance.drive_not_connected`
- `identity.session_required`
- `identity.not_current_member`
- `identity.board_only`
- `identity.association_disabled`

## Org-filter invariant

Every query over documents, card revisions and files filters by `association_id` and runs inside `db.InAssociation`,
under row-level security ([ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md)).
A document of another association is answered exactly as a missing one: not found, or for a new version «is not a
document of this association».

## Out of scope

- Reading and splitting by a model: [document-reading](../document-reading/PRD.md).
- Documents on agenda items: [protocol-page](../protocol-page/PRD.md).

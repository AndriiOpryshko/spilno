---
status: Living
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# Domain Context — protocol-page

> Written after the feature shipped, from PR #97, its code and [board-protocol CONTEXT](../board-protocol/CONTEXT.md).

Defined there and used here unchanged: пункт протоколу, перед PDF, чернетка, документ ОСББ, картка документа, слот
рішення, головуючий, член правління, справа, реєстр протоколів.

## Glossary

- сторінка протоколу — the one place where a чернетка is made: its date, пункти with their documents and texts, and «Перед PDF» beside them. NOT the list «Протоколи» (which leads to it); NOT the PDF.
- документ пункту — the link between a пункт протоколу and a документ ОСББ, always shown in the newest version. NOT the document itself (removing the link leaves it in «Документи»).
- вставлене значення — a sum, number, date or counterparty in a text that is read from the картка документа each time it is shown, or the date or головуючий read from the meeting. NOT a copy; NOT typed text.
- вписана сума — a sum in гривні typed by hand in a text; it is highlighted and advised against, and never blocks. NOT a вставлене значення.
- не підтверджено — the mark on a вставлене значення whose card is «Перевірте суми». NOT a missing value (the card has none).
- було / стало — the line that names a sum the author saw when the wording was saved and the sum the card has now. NOT a history of changes.

## Invariants

- A sum in a text always equals the current card of the newest version of its document, or is shown as missing.
- An unconfirmed or missing value can never pass «Перед PDF».
- A document whose value stands in a text of an item can never be removed from that item.
- An item never holds two versions of one document.
- Only a чернетка changes; every change names the revision the person saw, and of two changes made from one revision only one is kept.
- A change of a card never changes the revision of a protocol.
- Deleting an item never deletes a document, and an item somebody voted on is never deleted.

## Sentinel errors

- `governance.settings_missing` — the settings of the protocol are not filled.
- `governance.draft_revision_conflict` — the protocol changed since the person saw it.
- `governance.protocol_locked` — the protocol is signed.
- `governance.transition_not_allowed` — the protocol is not a чернетка, or the item was voted on.
- `governance.document_in_text` — a value of the document stands in the text.
- `governance.document_in_use` — something rests on the document that is being deleted.
- `governance.document_superseded` — the version was already replaced.
- `identity.session_required` — nobody is signed in.
- `identity.not_current_member` — the person is not on the current roster.
- `identity.board_only` — the person may read but not change (since #100).
- `identity.association_disabled` — the ОСББ is вимкнене.

## Org-filter invariant

Every row of the feature carries `association_id`; every query filters by it and runs under the row-level policy
`association_isolation`. A protocol, item or link of another association answers like a missing id (no code), a document of
another association is refused like a missing one at its field. Decision:
[board-protocol ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) and
[association-onboarding ADRs](../association-onboarding/adr/).

## Out of scope

- The card and versions of a document, the texts a model proposes, the number, the PDF, the vote, the list with its search:
  see [PRD §3](./PRD.md#3-non-goals).

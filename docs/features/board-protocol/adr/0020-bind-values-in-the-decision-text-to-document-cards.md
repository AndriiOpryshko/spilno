---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-27"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0020 — Bind values in the decision text to document cards

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0011](./0011-store-decision-text-as-fragments-with-slot-placeholders.md) (one more fragment kind), [ADR-0009](./0009-track-draft-lifecycle-with-states-and-revision-numbers.md) (a card change does not raise the protocol's revision)

> **Amended 2026-12-27 (product owner, after trying the page):** the text shows the current card of the newest version,
> confirmed or not; until then it showed the last confirmed card with «сума могла змінитися». The owner did not find
> that rule understandable: the page showed the document's sum in one place and refused it in another. An unconfirmed
> sum is marked «не підтверджено» and stopped by «Перед PDF».

> **Amended 2026-12-27** by [ADR-0023](./0023-propose-the-item-texts-from-documents-comment-and-template.md): a text may also hold a sum computed from cards; an item has three texts.

> **Amended 2026-12-27** by [ADR-0024](./0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md): the PDF freezes the shown values, computed sums and card revisions in `poll_rounds.frozen`; a sum may carry `in_words`.

## Context

After [ADR-0019](./0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md) the confirmed sum lives
on the card of a document. An agenda item rests on several documents, and its text must show their sums, stay honest
when a document changes, and follow a newly confirmed sum. ADR-0011 holds values in слоти рішення: copies with their own
confirmation. With cards that would mean confirming the same sum twice and an event that keeps the copies in step.

## Decision drivers

- A sum is confirmed once, on the card (US-14).
- A changed document is visible in every draft that rests on it, with no step that can be missed.
- Product owner, 2026-12-27: a sum may also be corrected from the protocol, and then the document changes too.
- Existing drafts, their справи and their слоти рішення are kept.

## Considered options

1. **Reference the card.** The text holds `{document, field}`; the value is read from the card each time.
2. **Copy into a слот рішення** and refresh the copies by an event when a card or a version changes (T21, T23).
3. **Copy, and let a person press «Оновити»** in every protocol.

## Decision outcome

**Chosen:** Option 1. There is no copy to go stale and no event to lose. Option 2 needs a second confirmation state and
writes into every draft on each card change; option 3 adds a step before each PDF.

Shape:

- **Link.** `agenda_item_documents` joins an agenda item to a document. The row names the version that was picked; reads
  follow `previous_version_id` to the newest version, so a new version needs no write here. An upload
  through a справа may no longer replace a replaced version; of older branches the end uploaded last is the newest.
- **Fragment.** `{document: <link id>, field: net | vat | total | number | date | counterparty}` beside the kinds of ADR-0011.
- **Which value the text shows.** The current card of the newest version, confirmed or not; a value is offered for
  insertion as soon as the card holds it. While the card is «Перевірте суми», its sums in the text carry
  «не підтверджено» and «Перед PDF» blocks with a link to the card, so an unconfirmed sum never reaches a PDF. A value
  the card does not hold, for example a sum of a new version, is shown as missing and «Перед PDF» names it; the old sum
  is not carried over.
- **What changed.** Card revisions are append-only, so the sum the author saw is the value on the card at the time the
  wording was saved. The difference is computed on read and shown as «було X, стало Y» until the wording is saved again.
- **Correcting from the protocol** writes the card through the operations of T45. The protocol stores no sum of its own.
- **«Перед PDF»** is computed on read in `domain` and returned with the protocol. Task E uses the same list as its gate.
- **Drafts only.** The live value is right while the protocol is a чернетка. Task E copies the shown values when it
  freezes the text for print, reading the cards under a lock, so a later card change cannot alter a printed protocol.
  It prints only when «Перед PDF» has no blocking line, so an unconfirmed sum is never frozen.
- **Слоти рішення** entered before stay in the database and are shown read-only. No new ones are added from the page.

## Consequences

**Positive**
- One confirmation per sum, and every draft agrees with the card at once, confirmed or not.
- The needs-review event of T21 and its subscriber in T23 are not built.

**Negative**
- Changing a card changes the text of every draft that uses the document, before anyone confirms it. The window that
  corrects a sum names them.
- A new version has no sums yet, so a draft shows the value as missing until the new card holds it.
- `protocols.revision` no longer covers the sums in the text; task E has to pin card revisions as well.
- Opening a protocol reads the version chain and cards of each linked document (a handful per protocol).
- Two card or wording writes in the same instant, or a wording saved from a page opened before a card change, hide one
  «було / стало» line. The sum shown is still right.

**Neutral**
- The помічник протоколу (task D) proposes the same fragments, so its sums come from confirmed cards by construction.

## Links

- PRD: [PRD.md](../PRD.md) US-15, AC-55–AC-67
- Data model: [data-model.md](../data-model.md) `agenda_item_documents`, `agenda_item_versions`
- Task: [T46](../tasks/T46-protocol-page.md)

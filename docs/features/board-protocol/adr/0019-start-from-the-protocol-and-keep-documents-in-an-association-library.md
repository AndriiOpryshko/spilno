---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-27"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0019 — Start from the protocol and keep documents in an association library

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0005](./0005-store-files-in-association-owned-google-drive-folder.md) (folder layout, preview)

> **Amended 2026-12-27 (product owner):** the card screen asks for one sum «Сума до сплати» with a checkbox «У сумі є
> ПДВ 20%» and one «Підтвердити» (AC-49); storage and per-amount confirmation below are unchanged. A library document
> can also be deleted (AC-68).

> **Amended 2026-12-28** ([repo ADR 0010](../../../adr/0010-keep-the-history-of-changes-in-governance.md)): a deletion still removes the versions and card
> revisions; what the history of changes shows of them is first copied into it and kept 3 years.

## Context

Today a person creates a справа, uploads files into it and only then starts a protocol. The product owner tried it on
2026-12-27 and found the order inconvenient: the protocol is what they came to make. One estimate is also used by
several protocols (approve it, then pay the invoice, then accept the act), and a справа ties it to one bundle. Live
data already holds справи with documents, and slot values cite `case_documents` rows.

## Decision drivers

- One place to work: the protocol page, with its documents beside the text.
- A document is reused across protocols, and one agenda item may rest on several documents.
- Sums reach the decision text only from values a person confirmed (AC-21).
- Existing справи, their documents and files are kept, and nothing that cites them breaks.

## Considered options

1. **Documents belong to the association; `case_documents` stays the version table with an optional `case_id`.**
2. **New `documents` and `document_versions` tables**, copy the rows of `case_documents`, repoint its foreign keys.
3. **Keep справи and hide them**: create one silently behind each protocol.

## Decision outcome

**Chosen:** Option 1. Option 2 gives cleaner names for a multi-step migration of referenced rows and buys no behaviour.
Option 3 keeps a document inside one bundle, which is the thing being removed.

Shape:

- **Document.** One row of `case_documents` is one version; versions are linked by `previous_version_id`. A document has
  no id of its own: the library lists the versions nothing replaced. `case_id` is NULL for a document uploaded to the
  library. A new version keeps the `case_id` of the version it replaces.
- **Only the latest version changes.** The library refuses a new version of a replaced one, and a card change on it
  (`governance.document_superseded`). The check is repeated under a row lock when the new version is recorded.
  Branches that a справа upload made earlier stay: each end of a branch is listed as its own document.
- **Card.** `document_card_revisions` is append-only: every save and every confirmation is a new row with all fields.
  «Без ПДВ», «ПДВ» and «Сума до сплати» each carry who confirmed them and when; changing an amount drops its confirmation.
  `UNIQUE (document_id, revision)` is the concurrency guard (`governance.document_card_conflict`).
- **Arithmetic.** With all three amounts present, `net + vat = total` must hold to the kopiyka, otherwise the document
  is not confirmed. With one of them missing nothing is compared.
- **New version.** Its card starts with the type, number, counterparty, subject, term and description of the previous
  one. Amounts and the date start empty: they are what a new version changes.
- **Files.** Library uploads go to `spilno/Документи/`; a new version of a справа document stays in the folder of its справа.
- **Preview.** The API still serves files only as attachments. The card page fetches the bytes and shows them from a
  `blob:` URL typed by the media type the server sniffed (PDF, JPEG or PNG), so an upload never runs as a page of spilno.
- **«Справа» leaves the interface** with the protocol page (task B). Its tables, rows and Drive folders stay.

## Consequences

**Positive**
- Documents of existing справи appear in the library with no data copied, and every existing foreign key stays valid.
- Who confirmed which amount, and when, is kept for every change.

**Negative**
- The table name `case_documents` no longer says what it holds. Renaming takes the three-step migration; not worth it now.
- Until task B a справа can still be deleted with its documents, and they disappear from the library too (AC-43).
- A document whose own arithmetic is wrong cannot become confirmed as printed.
- Mobile browsers may not show a PDF inside a page; the download link stays beside the preview.

**Neutral**
- Order of work: A documents and cards by hand, B protocol page, C Gemini reads a document, D Gemini proposes the
  decision text, E number and PDF. One pull request each ([_epic.md](../tasks/_epic.md)).

## Links

- PRD: [PRD.md](../PRD.md) US-14, AC-45–AC-54, AC-09, AC-43
- Data model: [data-model.md](../data-model.md) `case_documents`, `document_card_revisions`
- Related ADR: [ADR-0011](./0011-store-decision-text-as-fragments-with-slot-placeholders.md), [ADR-0015](./0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md)

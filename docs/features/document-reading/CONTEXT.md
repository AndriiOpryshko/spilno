---
status: Living
retrospective: true
sources: ["PR #99", "PR #105", "PR #111"]
updated_at: "2026-12-28"
---

# Domain Context — document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

Shared terms (документ ОСББ, картка документа, член правління, чернетка, пункт протоколу, справа…) are defined in
[board-protocol CONTEXT](../board-protocol/CONTEXT.md); this file adds only the terms of reading and splitting.

## Glossary

- прочитання — one attempt of the model to say what one version of a документ ОСББ holds, kept as a proposal beside the картка документа. NOT the card (a person saves that); NOT a confirmation of a sum.
- незбережене прочитання — a successful прочитання after which nobody has changed the card; the form offers it without asking the model again. NOT a draft of the card (nothing typed is kept).
- «Заповнила модель» — the mark of a field that still holds the value a прочитання gave it. NOT «Підтверджено» (a person's act on a sum).
- частина файлу — one of two or more documents the model found in one file, with its pages. NOT a документ ОСББ until the file is split.
- поділ — cutting a PDF by pages into separate документи ОСББ, after which the original is gone. NOT a new version of the document.

## Invariants

- A прочитання can never change a картка документа, a чернетка or a confirmation; only a person's save does.
- A file never goes to the model without a person's press.
- The three sums are always taken together from one source, as printed, or not at all; then the reason is kept.
- One version can never have two running прочитання.
- A поділ always is complete or did not happen: the original is whole, or every частина файлу is a документ ОСББ.
- Every page of a split file always belongs to at least one new document.
- The text of a document is data: it can never give orders to spilno.

## Sentinel errors

New with this feature:

- `governance.reading_in_progress`
- `governance.reading_limit_reached`
- `governance.reading_unavailable`
- `governance.reading_timeout` (PR #111)
- `governance.reading_refused`
- `governance.document_unreadable`
- `governance.document_not_splittable`

Reused, defined by other features:

- `governance.document_superseded`
- `governance.document_card_conflict`
- `governance.document_in_use`
- `governance.document_in_text`
- `governance.drive_not_connected`
- `governance.storage_unavailable`
- `identity.not_current_member`
- `identity.board_only`
- `identity.association_disabled`

## Org-filter invariant

`document_readings` and `document_reading_parts` carry `association_id`; every query filters by it, and the forced RLS policy
`association_isolation` repeats the rule ([ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md)).
A document of another association answers exactly like a missing id: a 404 without a `code`.

## Out of scope

The library and the card: [document-library](../document-library/PRD.md). Texts of an item: [decision-text](../decision-text/PRD.md).

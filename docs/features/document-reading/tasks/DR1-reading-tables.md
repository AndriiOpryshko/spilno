---
id: DR1
title: "Store readings, their parts and the link from a card"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-04, AC-07, AC-11]
adrs: ["0021", "0022"]
errors: []
files_hint: [services/core/migrations/00059_create_document_readings.sql, services/core/migrations/00060_add_document_card_revisions_reading_id.sql, services/core/migrations/00061_index_document_card_revisions_reading.sql, services/core/migrations/00062_create_document_reading_parts.sql, services/core/internal/governance/adapters/postgres/queries/documents.sql, services/core/internal/governance/adapters/postgres/documents.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR1 - Store readings, their parts and the link from a card

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

A model's answer is a record of its own, so nobody has to ask which values of a card are unchecked. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0022](../../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md).

## What

Two tables with forced RLS, `document_card_revisions.reading_id` with an index built concurrently, and the queries: start, finish, count, copy, delete with the document or справа.

**Commits:** cb34b27 (00059–00061), 4e9de0a (00062), 509d685 (queries of the split)

## Definition of Done

- [x] Cards from before the migration are unchanged: `TestReadingMigrationsKeepCards`
- [x] Every query filters by `association_id`; association B reads no part: `TestReadingSeveralDocuments`
- [x] Deleting a document or a справа deletes its readings and parts: `TestDocumentChangedWhileRead`, `TestReadingSeveralDocuments`

## Verification

`(cd services/core && go test ./internal/governance -run TestReadingMigrationsKeepCards)` (not run while this file was written)

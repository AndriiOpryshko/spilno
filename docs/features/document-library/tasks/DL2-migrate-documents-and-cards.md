---
id: DL2
title: "Make the справа of a document optional and add card revisions"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-01, AC-04, AC-07]
adrs: ["0019", "0015"]
errors: []
files_hint: [services/core/migrations/00053_make_case_documents_case_optional.sql, services/core/migrations/00054_create_document_card_revisions.sql, services/core/migrations/00055_index_case_documents_association_created.sql, services/core/internal/platform/postgres/library_migration_test.go, services/core/internal/governance/library_migration_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL2 - Make the справа of a document optional and add card revisions

> Written after the feature shipped, from PR #95 and its commits: `89ec46f`, `4a7e028`.

## Why

Serves AC-01, AC-04, AC-07 of the [PRD](../PRD.md); [data model](../data-model.md); [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md), [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md).

## What

Migrations 00053-00055: `case_id` nullable, append-only `document_card_revisions` under row-level security, the listing index built concurrently.

## Definition of Done

- [x] Existing rows are unchanged, and the way back is refused while a library document exists: `TestLibraryMigrationKeepsCaseDocuments`
- [x] Documents from before the library are listed: `TestLibraryShowsDocumentsFromBeforeIt` (`4a7e028`)

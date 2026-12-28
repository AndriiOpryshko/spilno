---
id: DL5
title: "Store versions and cards, list and search the library"
layer: infra
ao_layer: sqlc
context: governance
deps: [DL2, DL4]
acs: [AC-04, AC-13, AC-15]
adrs: ["0015", "0019"]
errors: [governance.document_card_conflict]
files_hint: [services/core/internal/governance/adapters/postgres/queries/documents.sql, services/core/internal/governance/adapters/postgres/queries/cases.sql, services/core/internal/governance/adapters/postgres/documents.go, services/core/internal/governance/adapters/postgres/cases.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL5 - Store versions and cards, list and search the library

> Written after the feature shipped, from PR #95 and its commits: `e96b632`, `dbfe7cc`.

## Why

Serves AC-04, AC-13, AC-15 of the [PRD](../PRD.md); [data model](../data-model.md); [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md), [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md).

## What

Listing of the latest versions by a keyset, search by «contains», the chain of versions, the row lock, the append of a card revision. `dbfe7cc` compares names as NFC, because a Mac may hand them out decomposed.

## Definition of Done

- [x] Every query filters by `association_id`: `TestLibraryIsIsolatedBetweenAssociations`
- [x] Search, filters and pages, decomposed names included: `TestListDocumentsSearchAndPages`

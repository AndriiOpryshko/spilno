---
id: PP2
title: "Add the contract and the tables of the page"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-07, AC-16]
adrs: ["0020", "0015"]
errors: []
files_hint: [services/core/migrations/00056_create_agenda_item_documents.sql, services/core/migrations/00057_backfill_agenda_item_documents.sql, services/core/migrations/00058_add_agenda_item_versions_description.sql, services/core/api/openapi.yaml, services/core/internal/governance/agenda_documents_migration_test.go]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP2 - Add the contract and the tables of the page

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `5fc4538` (+483 -31 by hand, the rest generated lines)

## Why

Items need links to library documents, and drafts started from a справа must keep theirs. [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) · [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md)

## What

Migrations 00056-00058 ([data model](../data-model.md)) and six operations that answered 501 until PP3.

## Definition of Done

- [x] `TestOpenProtocolsKeepTheirDocuments`: a draft gets the newest versions and keeps its earlier value, a signed protocol gets no rows.
- [x] 00056 has `association_id NOT NULL`, the policy `association_isolation` forced, UPDATE revoked.

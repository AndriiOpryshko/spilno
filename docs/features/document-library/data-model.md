---
status: Draft
skill: ao-data-model
retrospective: true
sources: ["PR #95", "PR #97", "migrations 00053-00055", "board-protocol data-model.md"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: ""
contexts: [governance]
---

# Data model - document-library

> Written after the feature shipped, from PR #95, its migrations and [board-protocol data model](../board-protocol/data-model.md).

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)

The parent data model holds the full running record of these tables. The SQL is in the live goose files linked below;
this folder has no `migrations/`.

## ER diagram

```mermaid
erDiagram
    files ||--o| case_documents : "stores"
    cases |o--o{ case_documents : "holds, optional"
    case_documents |o--o{ case_documents : "replaced by"
    case_documents ||--o{ document_card_revisions : "described by"
    board_members ||--o{ document_card_revisions : "saved or confirmed by"
    case_documents {
        uuid id PK
        uuid association_id
        uuid case_id FK "NULL for a library document"
        uuid file_id FK, UK
        uuid previous_version_id FK
        date document_date
        uuid created_by_member_id FK
        timestamptz created_at
    }
    document_card_revisions {
        uuid id PK
        uuid association_id
        uuid document_id FK "UNIQUE with revision"
        int revision
        varchar kind
        bigint net_kopiyky
        bigint vat_kopiyky
        bigint total_kopiyky
        varchar amounts_state
        timestamptz created_at
    }
```

## Context ownership

| Table | Owning context | Aggregate root | New / existing | Referenced by (id only) |
|---|---|---|---|---|
| `case_documents` | `governance` | the document: a chain by `previous_version_id` | existing, `case_id` relaxed | `finance`: the фонд (PR #106) |
| `document_card_revisions` | `governance` | the document | new | — |

## Entities

### `case_documents` (`governance`) — one version of a document
Created by [00016](../../../services/core/migrations/00016_create_cases.sql). This feature changes one column: `case_id`
is NULL for a document uploaded to the library; a new version keeps the `case_id` of the version it replaces (AC-01, AC-05).

### `document_card_revisions` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | UUID | PK | - | v7, set by the app |
| `association_id` | UUID | NOT NULL | ADR-0015 | row-level security, forced |
| `document_id` | UUID | NOT NULL, FK → `case_documents(id)` | AC-07 | the version |
| `revision` | INTEGER | NOT NULL, unique with `document_id` | AC-12 | from 1; no row means an empty картка |
| `kind` | VARCHAR(16) | NULL | AC-07 | `estimate`, `invoice`, `contract`, `act`, `other` |
| `number`, `counterparty`, `subject`, `due_text`, `description` | VARCHAR(100, 200, 500, 200, 2000) | NULL | AC-07, AC-08 | the limits are repeated in `domain` |
| `document_date` | DATE | NULL | AC-07 | a calendar date |
| `net_kopiyky`, `vat_kopiyky`, `total_kopiyky` | BIGINT | NULL | AC-09 | integer kopiyky |
| `currency` | VARCHAR(3) | NOT NULL | - | always `UAH`, written by the query |
| `net_`, `vat_`, `total_confirmed_by_member_id` | UUID | NULL, FK → `board_members(id)` | AC-10 | set with the time below |
| `net_`, `vat_`, `total_confirmed_at` | TIMESTAMPTZ | NULL | AC-10 | |
| `amounts_state` | VARCHAR(16) | NOT NULL | AC-11 | `no_card`, `no_amounts`, `needs_review`, `confirmed` |
| `created_by_member_id` | UUID | NOT NULL, FK → `board_members(id)` | AC-07 | |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT now() | AC-07 | |

Added later by other features: `reading_id` ([00060](../../../services/core/migrations/00060_add_document_card_revisions_reading_id.sql), [document-reading](../document-reading/PRD.md))
and `counterparty_code` ([00071](../../../services/core/migrations/00071_add_counterparty_code.sql), PR #105).

**Mutability:** append-only; `UPDATE` is revoked from `spilno_app`. Rows go only with their whole document or справа.
**State column:** `amounts_state`, computed in Go and stored so that the list can filter by it.

## Indexes

| Index | Table | Columns | Kind | Query it serves |
|---|---|---|---|---|
| `idx_case_documents_association_created` | `case_documents` | `(association_id, created_at DESC, id DESC)` | btree, built concurrently | `ListLibraryDocuments` |
| `uq_document_card_revisions_document_revision` | `document_card_revisions` | `(document_id, revision)` | unique | latest card; refuses a second writer |
| `idx_document_card_revisions_created_by`, `_net_confirmed_by`, `_vat_confirmed_by`, `_total_confirmed_by` | `document_card_revisions` | the FK column | btree | foreign keys only |

## Query -> index map

| Query (sqlc name) | Flow / AC | WHERE / ORDER BY | Served by |
|---|---|---|---|
| `ListLibraryDocuments` | AC-04, AC-15 | association, not replaced, filters; `created_at DESC, id DESC` | `idx_case_documents_association_created`; text search has no index |
| `GetLibraryDocument`, `LockDocument` | Flow 1, 2 | `association_id`, `id` | PK |
| `DocumentSuperseded`, `ListDocumentVersions`, `ListDocumentTree` | Flow 1, 3 | `previous_version_id` | `idx_case_documents_previous_version` (00016) |
| `InsertDocumentCard` | Flow 2 | - | unique key guards it |
| `DeleteCardsOfDocuments`, `DeleteDocumentVersions` | Flow 3 | `document_id`, `id` | unique key, PK |

The indexes are what the schema offers; no `EXPLAIN` was recorded.

## Error catalogue -> constraints

| Code | Kind | Backed by | Notes |
|---|---|---|---|
| `governance.document_card_conflict` | conflict | `uq_document_card_revisions_document_revision` | also checked under the row lock |
| `governance.document_superseded` | conflict | app only | check repeated under the lock of the replaced version |
| `governance.document_in_use` | conflict | foreign keys and an app check | the фонд has no foreign key, `finance` is asked |

## Migration plan / expand-contract map

| Order | Live file | Change | Phase | Ships in | Down | Backfill note |
|---|---|---|---|---|---|---|
| 1 | [00053](../../../services/core/migrations/00053_make_case_documents_case_optional.sql) | `case_id` DROP NOT NULL | expand | PR #95 | SET NOT NULL, fails while a library document exists | none |
| 2 | [00054](../../../services/core/migrations/00054_create_document_card_revisions.sql) | new table, policy, revoke | - | PR #95 | drop table | none |
| 3 | [00055](../../../services/core/migrations/00055_index_case_documents_association_created.sql) | listing index, own file without a transaction | - | PR #95 | drop index concurrently | none |

**Reversibility:** no existing row changes (`TestLibraryMigrationKeepsCaseDocuments`). Dropping 00054 loses every card.

## Deviations from the rules

None.

## Seeds

None.

## Test fixtures

Helpers in `services/core/internal/governance/documents_endpoints_test.go`: `newLibEnv`, `libAdd`, `libSave`, `libConfirm`.

## Drift

- Schema vs source: none found by reading; limits, states and the maximum sum agree between 00054, `domain/document_card.go` and the contract.
- Model vs spec: the contract's `Currency` also lists `EUR` and `USD`, while a card is always `UAH`.

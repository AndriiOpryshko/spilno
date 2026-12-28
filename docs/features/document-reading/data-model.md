---
status: Draft
skill: ao-data-model
retrospective: true
sources: ["PR #99", "PR #105"]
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

# Data model - document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md).
> The running record of the whole schema is the parent [data-model](../board-protocol/data-model.md); the live files are in `services/core/migrations/`.

## ER diagram

```mermaid
erDiagram
    case_documents ||--o{ document_readings : "read by a model"
    document_readings ||--o{ document_reading_parts : "found in one file"
    case_documents ||--o{ document_card_revisions : "described by"
    document_readings |o--o{ document_card_revisions : "started from"
    board_members ||--o{ document_readings : "asked for"
    document_readings {
        uuid id PK
        uuid association_id
        uuid document_id FK
        varchar state
        varchar model
        bigint total_kopiyky
        varchar amounts_issue
        varchar error_class
        integer page_count
        uuid created_by_member_id FK
    }
    document_reading_parts {
        uuid id PK
        uuid association_id
        uuid reading_id FK
        integer position
        integer first_page
        integer last_page
        bigint total_kopiyky
    }
    document_card_revisions {
        uuid id PK
        uuid document_id FK
        uuid reading_id FK
    }
```

## Context ownership

| Table | Owning context | Aggregate root | New / existing | Referenced by (id only) |
|---|---|---|---|---|
| `document_readings` | governance | документ ОСББ | new | - |
| `document_reading_parts` | governance | документ ОСББ | new | - |
| `document_card_revisions` | governance | документ ОСББ | existing, one column added | - |

## Entities

### `document_readings` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | UUID | PK | - | made by the app |
| `association_id` | UUID | NOT NULL | AC-09 | forced RLS `association_isolation` |
| `document_id` | UUID | NOT NULL, FK -> `case_documents(id)` | AC-01 | the version that was read |
| `state` | VARCHAR(16) | NOT NULL | PRD §10 | `started`, `succeeded`, `failed` |
| `model` | VARCHAR(100) | NOT NULL | AC-04 | the name asked for |
| `kind`, `number`, `document_date`, `counterparty`, `subject`, `due_text` | VARCHAR(16), (100), DATE, (200), (500), (200) | NULL | AC-01 | the widths of the card; NULL: not in the document |
| `counterparty_code` | VARCHAR(8) | NULL | parent AC-96 | added by PR #105, `00071` |
| `net_kopiyky`, `vat_kopiyky`, `total_kopiyky` | BIGINT | NULL | AC-05 | as printed, UAH only |
| `amounts_issue` | VARCHAR(32) | NULL | AC-05 | `several_totals`, `other_currency`, `unreadable` |
| `error_class` | VARCHAR(32) | NULL | AC-06 | a fixed word |
| `input_tokens`, `output_tokens`, `duration_ms` | INTEGER | NULL | AC-19 | cost and time |
| `page_count` | INTEGER | NULL | AC-12 | only for several documents in a PDF that can be counted (`00062`) |
| `finished_at` | TIMESTAMPTZ | NULL | AC-08 | decides whether the reading is still offered |
| `created_by_member_id` | UUID | NOT NULL, FK -> `board_members(id)` | AC-01 | who sent the file |
| `created_at` | TIMESTAMPTZ | NOT NULL `DEFAULT now()` | AC-07 | the 24-hour count |

**Mutability:** inserted as `started`, updated once with the outcome; deleted only with its document or справа.
**State column:** no CHECK, the states live in Go (rules file).

### `document_reading_parts` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | UUID | PK | - | |
| `association_id` | UUID | NOT NULL | AC-16 | forced RLS `association_isolation` |
| `reading_id` | UUID | NOT NULL, FK -> `document_readings(id)` | AC-11 | |
| `position` | INTEGER | NOT NULL | AC-11 | page order |
| `first_page`, `last_page` | INTEGER | NOT NULL | AC-12 | from 1, both included |
| `kind` … `amounts_issue`, `counterparty_code` | as in `document_readings` | NULL | AC-11 | all NULL: found but not read |
| `created_at` | TIMESTAMPTZ | NOT NULL `DEFAULT now()` | - | |

**Mutability:** never updated: `UPDATE` is revoked from `spilno_app`.
**Unique keys:** `uq_document_reading_parts_reading_position` on `(reading_id, position)`.

### `document_card_revisions` (`governance`), changed

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `reading_id` | UUID | NULL, FK -> `document_readings(id)` | AC-04 | NULL: typed by hand, or the copy for a new version |

## Indexes

| Index | Table | Columns | Kind | Query it serves |
|---|---|---|---|---|
| `idx_document_readings_document_created` | `document_readings` | `(document_id, created_at DESC, id DESC)` | btree | `GetSucceededReading`, `ReadingRunning` |
| `idx_document_readings_association_created` | `document_readings` | `(association_id, created_at)` | btree | `CountReadingsOfTheDay` |
| `idx_document_readings_created_by` | `document_readings` | `(created_by_member_id)` | btree | FK index (rules file) |
| `uq_document_reading_parts_reading_position` | `document_reading_parts` | `(reading_id, position)` | unique | `ListReadingParts` |
| `idx_document_card_revisions_reading` | `document_card_revisions` | `(reading_id)` | btree, built CONCURRENTLY | FK index (rules file) |

## Query -> index map

All in `adapters/postgres/queries/documents.sql`, each filtered by `association_id` except the lock. The index is the one that fits the WHERE; no EXPLAIN was
recorded.

| Query (sqlc name) | Context | Flow / AC | WHERE / ORDER BY | Served by |
|---|---|---|---|---|
| `ReadingRunning` | governance | flow 1 / AC-07 | document, `started`, last 2 minutes | `idx_document_readings_document_created` |
| `LockReadingCount` | governance | flow 1 / AC-07 | advisory lock per association | - |
| `CountReadingsOfTheDay` | governance | flow 1 / AC-07 | association, last 24 hours; also `decision_proposals` | `idx_document_readings_association_created` |
| `InsertReading` | governance | flow 1 / AC-01 | - | - |
| `FinishReading` | governance | flows 1, 2 | id, `started` | PK |
| `GetSucceededReading` | governance | flow 1 / AC-04, AC-08 | document, `succeeded`, newest first | `idx_document_readings_document_created` |
| `InsertReadingPart`, `ListReadingParts` | governance | flow 1 / AC-11 | reading, by position | `uq_document_reading_parts_reading_position` |
| `CopyReading` | governance | flow 3 / AC-12 | id of the source reading | PK |
| `LockProtocolsLinkingDocument` | governance | flow 3 / AC-14 | protocols with a link to the document, by id | indexes of the parent model |
| `DeleteReadingPartsOfDocuments`, `DeleteReadingsOfDocuments` | governance | flow 3 / AC-08 | documents by id | `idx_document_readings_document_created` |

## Error catalogue -> constraints

| Code | Kind | Backed by | Notes |
|---|---|---|---|
| `governance.reading_in_progress` | conflict | app only | the locked document and `ReadingRunning` |
| `governance.reading_limit_reached` | invariant | app only | the advisory lock and `CountReadingsOfTheDay` |
| `governance.document_not_splittable` | invariant | app only | media type, versions, `page_count` |

The other codes of PRD §5.1 come from the provider, the storage or existing rules, not from this schema.

## Migration plan / expand-contract map

Live goose files, all from PR #99 except the last.

| Order | File | Change | Phase | Ships in | Down | Backfill note |
|---|---|---|---|---|---|---|
| 1 | `00059_create_document_readings.sql` | new table, RLS | - | PR #99 | drop table | - |
| 2 | `00060_add_document_card_revisions_reading_id.sql` | nullable column | expand | PR #99 | drop column | none needed |
| 3 | `00061_index_document_card_revisions_reading.sql` | FK index, NO TRANSACTION | - | PR #99 | drop index | - |
| 4 | `00062_create_document_reading_parts.sql` | `page_count`, new table, RLS | expand | PR #99 | drop table and column | none needed |
| 5 | `00071_add_counterparty_code.sql` | `counterparty_code` | expand | PR #105 | drop column | owned by [decision-text](../decision-text/PRD.md) |

**Reversibility:** a rollback deletes the readings and the link; cards stay as saved (`TestReadingMigrationsKeepCards`).

## Deviations from the rules

None.

## Seeds

None.

## Test fixtures

- `seedReadings(t, association, member, document, state, age, n)` - readings of a given state and age (`document_readings_test.go`).
- `splittable(t, name, data)`, `twoPages(t)` - a document read as several (`document_split_test.go`).
- `adapters/readerfake` - the reader of all tests, invented values only.

## Drift

- Schema vs source: not run as a tool; the columns above were read from the migration files and `documents.sql`.
- Model vs spec: none found.

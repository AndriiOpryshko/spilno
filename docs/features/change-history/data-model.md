---
status: Draft
skill: ao-data-model
retrospective: true
sources: ["PR #112", "services/core/migrations/00073_create_change_records.sql", "docs/adr/0010"]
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

# Data model - change-history

> Written after the feature shipped, from PR #112, its code and [association-onboarding data model](../association-onboarding/data-model.md), which holds the running record of `change_records`.

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · live migration [`00073`](../../../services/core/migrations/00073_create_change_records.sql)

## ER diagram

No foreign key: an entry must outlive what it is about.

```mermaid
erDiagram
    CHANGE_RECORDS {
        uuid id PK
        uuid association_id
        varchar section
        varchar action
        varchar subject
        jsonb before
        jsonb after
        varchar changed_by_name
        varchar changed_by_email
        timestamptz created_at
    }
```

## Context ownership

| Table | Owning context | Aggregate root | New / existing | Referenced by (id only) |
|---|---|---|---|---|
| `change_records` | governance | association | new | - |
| `board_member_revisions`, `association_settings`, `case_documents`, `files`, `document_card_revisions` | governance | - | existing, only read | - |

## Entities

### `change_records` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | `UUID` | PK | - | UUID v7 from Go; a copied row keeps its own id |
| `association_id` | `UUID` | NOT NULL | AC-09 | the RLS column |
| `section` | `VARCHAR(16)` | NOT NULL | AC-01 | the contract's enum |
| `action` | `VARCHAR(16)` | NOT NULL | AC-01 | `created`, `changed`, `deleted` |
| `subject` | `VARCHAR(255)` | NULL | AC-02, AC-06 | file or template name |
| `before`, `after` | `JSONB` | NULL | AC-01 | changed fields only, all values strings; a deletion holds the last values |
| `changed_by_name` | `VARCHAR(200)` | NULL | AC-04 | the roster name that day; NULL for the admin off the board |
| `changed_by_email` | `VARCHAR(320)` | NULL | AC-04 | the sign-in address |
| `created_at` | `TIMESTAMPTZ` | NOT NULL `DEFAULT now()` | AC-07 | the insert passes `clock_timestamp()`, or the original time of a copied row |

**Mutability:** append-only. `UPDATE` is revoked from `spilno_app`; the restrictive policy `only_expired_deleted` lets a `DELETE` reach only rows older than 3 years. RLS is forced, with the policy `association_isolation`.
**Unique keys:** none beyond the primary key.

## Indexes

| Index | Table | Columns | Kind | Query it serves |
|---|---|---|---|---|
| `idx_change_records_association_created` | `change_records` | `(association_id, created_at DESC, id DESC)` | btree | `ListChanges`, `PurgeChangeRecords` |

## Query -> index map

By intent; no `EXPLAIN` was recorded.

| Query (sqlc name) | Flow / AC | WHERE / ORDER BY | Served by |
|---|---|---|---|
| `ListChanges`, own table | SAD §6 Flow 3 | association, last 3 years, keyset `(created_at, id)` descending | `idx_change_records_association_created` |
| `ListChanges`, versions | SAD §6 Flows 2, 3 | association, the previous version of each row | existing indexes of those tables |
| `InsertChangeRecord` | Flows 1, 2 | - | PK |
| `PurgeChangeRecords` | AC-07 | association, older than 3 years | `idx_change_records_association_created` |
| `ListDeletedDocumentLines`, `ChangeActorName`, `ChangeDocumentName` | Flows 1, 2 | existing tables | existing indexes |
| `LockAssociation`, `ListAssociationIDs` (identity) | Flow 1, start-up purge | `associations` | PK |

## Error catalogue -> constraints

No code of PRD §5.1 rests on a constraint of this table: all four are decided by the identity guard.

## Migration plan / expand-contract map

| Order | Live file | Change | Phase | Down | Backfill note |
|---|---|---|---|---|---|
| 1 | [`00073_create_change_records.sql`](../../../services/core/migrations/00073_create_change_records.sql) | new table, index, two policies, revoke | expand | drop table | none, the history starts empty |

`00072` stays unused; PR #109, merged later, took `00074` (repo ADR 0010).

**Reversibility:** the down step loses the recorded changes; versions stay in their own tables.

## Deviations from the rules

| Rule | Deviation | Where | ADR |
|---|---|---|---|
| JSONB only for opaque payload | `before` and `after` hold the fields of eight forms, only ever shown | `change_records` | [repo 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) |

The 3 years are also in a policy: access control behind the same rule in the query, not a `CHECK` or a trigger.

## Seeds

None.

## Test fixtures

- `insertAt(t, at)` in `services/core/internal/governance/history_test.go` - one row of every source, dated `at`.

## Drift

- Schema vs source: none; `TestHistoryFieldsAreTheContracts` holds the stored keys to the contract's enum, `TestMigrationsRoundtrip` the privileges.
- Model vs spec: none found.

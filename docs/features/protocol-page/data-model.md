---
status: Draft
skill: ao-data-model
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: ""
contexts: [governance]
retrospective: true
sources: ["PR #97"]
---

# Data model - protocol-page

> Written after the feature shipped, from PR #97, its migrations and
> [board-protocol data-model](../board-protocol/data-model.md), which holds the full model.
>
> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules
> [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md) · repo ADRs [`docs/adr/`](../../adr/)

The live files are in `services/core/migrations/`; nothing is staged here. Migration 00052 (deleting a чернетка) is not of
this feature: it came with #92.

## ER diagram

```mermaid
erDiagram
    %% governance
    protocols ||--o{ agenda_items : has
    agenda_items ||--o{ agenda_item_versions : "worded as"
    agenda_items ||--o{ agenda_item_documents : "rests on"
    case_documents ||--o{ agenda_item_documents : "used by"
    case_documents ||--o{ document_card_revisions : "described by"
    board_members ||--o{ agenda_item_documents : "linked by"
    agenda_item_documents {
        uuid id PK
        uuid association_id
        uuid agenda_item_id FK
        uuid document_id FK
        uuid created_by_member_id FK
        timestamptz created_at
    }
    agenda_item_versions {
        uuid id PK
        uuid agenda_item_id FK
        varchar description
        jsonb fragments
        timestamptz created_at
    }
```

## Context ownership

| Table | Owning context | Aggregate root | New / existing | Referenced by (id only) |
|---|---|---|---|---|
| `agenda_item_documents` | `governance` | protocol | new | - (fragments of `agenda_item_versions` name its `id`) |
| `agenda_item_versions` | `governance` | protocol | existing, one column added | - |

## Entities

### `agenda_item_documents` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | `uuid` | PK, set by the app (v7) | AC-08 | the id a `{document, field}` fragment names |
| `association_id` | `uuid` | NOT NULL | AC-17 | row-level policy `association_isolation`, forced |
| `agenda_item_id` | `uuid` | NOT NULL, FK -> `agenda_items(id)` | AC-07 | |
| `document_id` | `uuid` | NOT NULL, FK -> `case_documents(id)` | AC-07 | the version that was picked; reads follow the chain to the newest |
| `created_by_member_id` | `uuid` | NOT NULL, FK -> `board_members(id)` | AC-07 | |
| `created_at` | `timestamptz` | NOT NULL `DEFAULT now()` | - | |

**Mutability:** rows are added and removed; UPDATE is revoked from `spilno_app`.
**Unique keys:** `uq_agenda_item_documents_item_document` on `(agenda_item_id, document_id)`.

### `agenda_item_versions` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `description` | `varchar(2000)` | NULL | AC-08 | «Ваш опис», never printed; earlier rows have none |

`fragments` (existing `jsonb`) takes one more kind, `{document, field}`. #105 added `report_fragments`, `motion_fragments` and
`proposal_id`.

What a text shows is not stored: it is read from `document_card_revisions`, whose rows are only added.

## Indexes

| Index | Table | Columns | Kind | Query it serves |
|---|---|---|---|---|
| `uq_agenda_item_documents_item_document` | `agenda_item_documents` | `(agenda_item_id, document_id)` | unique | `ListAgendaItemDocuments`, `InsertAgendaItemDocument` |
| `idx_agenda_item_documents_document_id` | `agenda_item_documents` | `(document_id)` | btree | `ListDocumentUses`, `DocumentsReferenced` |
| `idx_agenda_item_documents_created_by` | `agenda_item_documents` | `(created_by_member_id)` | btree | foreign key only |

## Query -> index map

Read from the SQL; no query plan was recorded for this document.

| Query (sqlc name) | Context | Flow / AC | WHERE / ORDER BY | Served by |
|---|---|---|---|---|
| `InsertAgendaItemDocument` | `governance` | Flow 1 / AC-07 | `ON CONFLICT DO NOTHING` | unique key |
| `ListAgendaItemDocuments` | `governance` | Flow 1 | items of one protocol, `created_at, id` | unique key |
| `DeleteAgendaItemDocument` | `governance` | Flow 2 / AC-13 | `id`, `agenda_item_id`, `association_id` | PK |
| `DeleteAgendaItem` | `governance` | Flow 2 / AC-05, AC-06 | one statement over the item and its rows | PK and foreign-key indexes |
| `UpdateMeeting` | `governance` | Flow 2 / AC-04 | `id`, `association_id` | PK |
| `ListDocumentVersions` | `governance` | Flow 1 / AC-10 | the chain of one version, recursive | PK, index on `previous_version_id` |
| `ListCardRevisions` | `governance` | Flow 3 / AC-11 | `document_id = ANY`, `created_at, id` | index of `document_card_revisions` by document |
| `ListDocumentUses` | `governance` | AC-07, AC-12 | the chain, then links | `idx_agenda_item_documents_document_id` |

## Error catalogue -> constraints

| Code | Kind | Backed by | Notes |
|---|---|---|---|
| `governance.transition_not_allowed` | invariant | FK of `poll_votes` to `agenda_items` for a voted item; app for the state | `ErrAgendaItemVoted` |
| `governance.document_in_use` | invariant | app under row locks; FK of `agenda_item_documents` as the backstop | AC-19 |
| `governance.draft_revision_conflict` | conflict | the expected revision in the write of the protocol | AC-09 |
| `governance.document_in_text`, `governance.document_superseded`, `governance.protocol_locked`, `governance.settings_missing` | invariant | app only | |

## Migration plan / expand-contract map

| Order | Live file | Change | Phase | Ships in | Down | Backfill note |
|---|---|---|---|---|---|---|
| 1 | [`00056_create_agenda_item_documents.sql`](../../../services/core/migrations/00056_create_agenda_item_documents.sql) | new table, policy, indexes | - | #97 | drop table | - |
| 2 | [`00057_backfill_agenda_item_documents.sql`](../../../services/core/migrations/00057_backfill_agenda_item_documents.sql) | links of open protocols from a справа | backfill | #97 | no-op, 00056 drops the rows | newest versions only; ids from `uuidv7()`; safe to run again |
| 3 | [`00058_add_agenda_item_versions_description.sql`](../../../services/core/migrations/00058_add_agenda_item_versions_description.sql) | nullable column | expand | #97 | drop column | none |

**Reversibility:** a rollback loses the links and the descriptions made since; protocols, справи and documents stay.

## Deviations from the rules

| Rule | Deviation | Where | ADR |
|---|---|---|---|
| ids are made by the app | `uuidv7()` in the backfill, because no app code runs in a migration | 00057 | none; the reason is in the file |

## Seeds

None.

## Test fixtures

- `newPageEnv(t)` in `protocol_page_test.go` - an association with settings, a голова and a storage fake.

## Drift

- Schema vs source: none found by reading 00056-00058 against the queries.
- Model vs spec: the parent data model says that another version of a linked document is refused as a duplicate; the code skips it (PRD §8).

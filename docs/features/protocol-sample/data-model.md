---
status: Draft
skill: ao-data-model
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: ""
contexts: [governance]
retrospective: false
state: in progress
snapshot: "e3825cb, 2026-12-28"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Data model - protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)

The full column list is in the parent `data-model.md` on the branch. The migrations are `00077` to `00082` in `services/core/migrations/`, promoted from the six pairs staged under
`docs/features/board-protocol/migrations/`; check the numbers again before the PR is ready.

## ER diagram

```mermaid
erDiagram
    protocol_layouts |o--o{ protocols : "shapes"
    files |o--o{ protocol_layouts : "original of"
    files |o--o{ decision_templates : "original of"
    decision_templates |o--o{ agenda_items : "picked for"
    board_members ||--o{ protocol_layouts : "changed by"
    board_members ||--o{ sample_compositions : "asked by"
    protocol_layouts {
        uuid id PK
        uuid association_id
        int revision
        varchar name
        varchar body
        boolean is_default
        uuid example_file_id FK
        uuid changed_by_member_id FK
        timestamptz created_at
    }
    sample_compositions {
        uuid id PK
        uuid association_id
        varchar state
        varchar model
        varchar error_class
        uuid created_by_member_id FK
        timestamptz created_at
    }
    decision_templates {
        uuid id PK
        varchar report
        varchar motion
        varchar decision
        uuid example_file_id FK
    }
    agenda_items {
        uuid id PK
        uuid template_id FK
    }
    protocols {
        uuid id PK
        uuid layout_id FK
    }
```

## Context ownership

| Table | Owning context | New / existing | Change |
|---|---|---|---|
| `protocol_layouts` | `governance` | new | — |
| `sample_compositions` | `governance` | new | — |
| `decision_templates` | `governance` | existing | `report`, `motion`, `decision`, `example_file_id` |
| `agenda_items` | `governance` | existing | `template_id` |
| `protocols` | `governance` | existing | `layout_id` |
| `poll_rounds` | `governance` | existing | key `layout` inside `frozen`, no DDL |

## Entities

### `protocol_layouts`

`name` VARCHAR(100), `body` VARCHAR(10000), `is_default` BOOLEAN, `revision` INTEGER, all NOT NULL; `example_file_id` may be NULL. Edited in place under
`revision`, hard-deleted, at most 10 per association counted in the app. The standard layout has no row; no default row means the standard one (AC-09).

### `sample_compositions`

One request to the model: state, model, fixed error word, tokens, duration, who and when. No text. Counts towards the shared limit (AC-07, AC-15).

### Changed tables

- `decision_templates`: three texts, VARCHAR(5000), NULL for rows older than ADR-0025 (AC-04, AC-13); several samples and a layout may name one original (AC-16).
- `agenda_items.template_id`, `protocols.layout_id`: NULL, `ON DELETE SET NULL` (AC-16, AC-11).
- `poll_rounds.frozen.layout`: the text the vote started with; absent in older rounds (AC-12).

## Indexes

| Index | Table | Columns | Query it serves |
|---|---|---|---|
| `idx_protocol_layouts_association` | `protocol_layouts` | `(association_id, created_at, id)` | layouts of an association |
| `uq_protocol_layouts_default` | `protocol_layouts` | `(association_id) WHERE is_default`, unique | the default; two at once |
| `idx_sample_compositions_association_created` | `sample_compositions` | `(association_id, created_at)` | requests of the last 24 hours |

Plain FK indexes: `idx_protocol_layouts_changed_by`, `idx_protocol_layouts_example_file`, `idx_protocols_layout`, `idx_sample_compositions_created_by`,
`idx_decision_templates_example_file`, `idx_agenda_items_template`.

## Query -> index map

The queries are in `adapters/postgres/queries/` (`protocol_layouts.sql`, `example_files.sql`, `documents.sql`, `decision_templates.sql`). For the preview, on existing tables:

| Query | AC | WHERE | Served by |
|---|---|---|---|
| `ListProposalQuestions` | AC-05 | `association_id`, `id = ANY(...)` | PK |
| `KeepSharedProposals` | AC-05 | `association_id`, `agenda_item_id`; looks wordings up by `proposal_id` | `idx_agenda_item_versions_proposal` for the lookup |

## Error catalogue -> constraints

| Code | Backed by |
|---|---|
| `governance.layout_limit_reached` | app only, a rule that can change |
| `governance.layout_conflict` | `revision` in the app |
| `governance.layout_invalid`, `governance.sample_facts_unconfirmed`, `governance.example_invalid` | app and domain only |

## Migration plan / expand-contract map

| Order | Live file | Change |
|---|---|---|
| 1 | `00077_create_protocol_layouts` | table, row-level policy, nullable `protocols.layout_id` |
| 2 | `00078_index_protocols_layout` | concurrent index, own file |
| 3 | `00079_create_sample_compositions` | table, row-level policy |
| 4 | `00080_add_decision_template_texts` | nullable columns on `decision_templates` and `agenda_items` |
| 5 | `00081_index_decision_templates_example_file` | concurrent index, own file |
| 6 | `00082_index_agenda_items_template` | concurrent index, own file |

All ship in PR #113, only additions, no backfill. PR #113 says the staged files were run up and down over the live schema (00001–00074, empty tables);
`TestSampleMigrationKeepsTemplates` runs `00077`–`00082` over templates and a чернетка; `TestLayoutMigrationsKeepTheVoteAndTheSample` goes down to `00076` and up over a template, a чернетка and a frozen round.

**Reversibility:** see [PRD §9](./PRD.md).

## Deviations from the rules

None found: no `CHECK`, no trigger, every reference has an index.

## Seeds

None. The standard layout is part of the program.

## Test fixtures

N/A - the tests seed through the API and `testdb`.

## Drift

None known. The parent data model describes that `KeepSharedProposals` moves a proposal when its item is deleted.

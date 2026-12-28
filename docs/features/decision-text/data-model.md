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
retrospective: true
sources: [PR #105, "services/core/migrations 00067-00071"]
---

# Data model - decision-text

> Written after the feature shipped, from the live migrations 00067–00071 (PR #105) and [board-protocol data-model](../board-protocol/data-model.md), which keeps the whole model of the context. PR #108 and #111 changed no schema.
> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)

## ER diagram

```mermaid
erDiagram
    CASE_DOCUMENTS |o--o{ DECISION_TEMPLATES : "basis of"
    BOARD_MEMBERS ||--o{ DECISION_TEMPLATES : "changed by"
    AGENDA_ITEMS ||--o{ DECISION_PROPOSALS : "asked for"
    DECISION_TEMPLATES |o--o{ DECISION_PROPOSALS : "used by"
    BOARD_MEMBERS ||--o{ DECISION_PROPOSALS : "asked by"
    AGENDA_ITEMS ||--o{ AGENDA_ITEM_VERSIONS : has
    DECISION_PROPOSALS |o--o{ AGENDA_ITEM_VERSIONS : "started from"
    DECISION_TEMPLATES {
        uuid id PK
        uuid association_id
        int revision
        varchar name
        varchar context
        bigint share_part
        bigint share_whole
        uuid basis_document_id FK
    }
    DECISION_PROPOSALS {
        uuid id PK
        uuid association_id
        uuid agenda_item_id FK
        uuid template_id FK
        varchar state
        jsonb questions
        jsonb clarifications
        jsonb person_input
    }
    AGENDA_ITEM_VERSIONS {
        uuid id PK
        jsonb report_fragments
        jsonb motion_fragments
        uuid proposal_id FK
    }
```

## Context ownership

| Table | Owning context | Aggregate root | New / existing | Referenced by (id only) |
|---|---|---|---|---|
| `decision_templates` | `governance` | шаблон рішення | new | - |
| `decision_proposals` | `governance` | протокол (its item) | new | - |
| `agenda_item_versions` | `governance` | протокол | existing, 3 columns added | - |
| `document_card_revisions`, `document_readings`, `document_reading_parts` | `governance` | документ | existing, 1 column added | - |

## Entities

### `decision_templates` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | `uuid` | PK | - | v7, from the app |
| `association_id` | `uuid` | NOT NULL, RLS | AC-16 | |
| `revision` | `integer` | NOT NULL | AC-10 | guards a concurrent change |
| `name` | `varchar(100)` | NOT NULL | AC-09 | |
| `context` | `varchar(2000)` | NOT NULL | AC-09 | goes to the model |
| `share_part`, `share_whole` | `bigint` | NULL | AC-05 | hundredths of m², both or none, checked in app |
| `basis_document_id` | `uuid` | NULL, FK → `case_documents(id)` | AC-09, AC-10 | the документ-підстава |
| `changed_by_member_id` | `uuid` | NOT NULL, FK → `board_members(id)` | - | |
| `created_at` | `timestamptz` | NOT NULL `DEFAULT now()` | - | |

**Mutability:** mutable under `revision`, hard-deleted. The limit of 20 is counted in the app under an advisory lock.

### `decision_proposals` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `id` | `uuid` | PK | - | |
| `association_id` | `uuid` | NOT NULL, RLS | AC-16 | |
| `agenda_item_id` | `uuid` | NOT NULL, FK → `agenda_items(id)` | AC-01 | deleted with the item |
| `template_id` | `uuid` | NULL, FK → `decision_templates(id)` ON DELETE SET NULL | AC-11, AC-21 | picked while `started`, used when `succeeded` |
| `state` | `varchar(16)` | NOT NULL | PRD §10 | `started`, `succeeded`, `failed` |
| `model` | `varchar(100)` | NOT NULL | - | |
| `questions` | `jsonb` | NULL | AC-01, AC-06 | the checked answer: link ids, name, three texts, remarks |
| `clarifications` | `jsonb` | NULL | AC-20 | up to three questions |
| `person_input` | `jsonb` | NULL | AC-20 | the rounds of the person, ≤ 8 000 characters |
| `error_class` | `varchar(32)` | NULL | AC-13 | a fixed word, never the provider's text |
| `input_tokens`, `output_tokens`, `duration_ms` | `integer` | NULL | AC-23 | |
| `finished_at`, `rejected_at` | `timestamptz` | NULL | AC-14, AC-22 | |
| `created_by_member_id` | `uuid` | NOT NULL, FK → `board_members(id)` | - | |
| `created_at` | `timestamptz` | NOT NULL `DEFAULT now()` | AC-12 | counts towards 24 hours |

**Mutability:** updated with the outcome and once more when rejected. **State column:** transitions in Go; `started` for over two minutes counts as failed.

### Added columns

| Table | Column | Type | Origin | Notes |
|---|---|---|---|---|
| `agenda_item_versions` | `report_fragments`, `motion_fragments` | `jsonb` NULL | AC-18 | NULL reads as empty |
| `agenda_item_versions` | `proposal_id` | `uuid` NULL, FK → `decision_proposals(id)` ON DELETE SET NULL | AC-02, AC-07 | an item made by applying points at another item's proposal |
| `document_card_revisions`, `document_readings`, `document_reading_parts` | `counterparty_code` | `varchar(8)` NULL | AC-19 | eight digits, checked in app |

## Indexes

| Index | Table | Columns | Kind | Query it serves |
|---|---|---|---|---|
| `idx_decision_templates_association` | `decision_templates` | `(association_id, created_at, id)` | btree | `ListDecisionTemplates`, `CountDecisionTemplates` |
| `idx_decision_templates_basis_document` | `decision_templates` | `(basis_document_id)` | btree | FK; is a document held by a template |
| `idx_decision_templates_changed_by` | `decision_templates` | `(changed_by_member_id)` | btree | FK |
| `idx_decision_proposals_item_created` | `decision_proposals` | `(agenda_item_id, created_at DESC, id DESC)` | btree | `ListOfferedProposals`, `ProposalRunning` |
| `idx_decision_proposals_association_created` | `decision_proposals` | `(association_id, created_at)` | btree | `CountReadingsOfTheDay` |
| `idx_decision_proposals_template` | `decision_proposals` | `(template_id)` | btree | FK, set to null on delete |
| `idx_decision_proposals_created_by` | `decision_proposals` | `(created_by_member_id)` | btree | FK |
| `idx_agenda_item_versions_proposal` | `agenda_item_versions` | `(proposal_id)` | btree, CONCURRENTLY | FK, set to null on delete |

## Query -> index map

Read from the SQL files; no query plan was measured for this document.

| Query (sqlc name) | Context | Flow / AC | WHERE / ORDER BY | Served by |
|---|---|---|---|---|
| `ListDecisionTemplates` | `governance` | AC-09, AC-11 | association, `created_at, id` | `idx_decision_templates_association` |
| `GetDecisionTemplate`, `UpdateDecisionTemplate`, `DeleteDecisionTemplate` | `governance` | AC-09, AC-10 | id and association (and revision) | PK |
| `ProposalRunning` | `governance` | Flow 1 / AC-14 | item, `started`, last 2 minutes | `idx_decision_proposals_item_created` |
| `CountReadingsOfTheDay` | `governance` | Flow 1 / AC-12 | association, last 24 hours | `idx_decision_proposals_association_created` |
| `ListOfferedProposals` | `governance` | AC-14, AC-15 | latest succeeded per item of a protocol | `idx_decision_proposals_item_created` |
| `ProposalOfItem`, `FinishProposal`, `RejectProposal` | `governance` | Flows 1, 3 | id | PK |

## Error catalogue -> constraints

| Code | Kind | Backed by | Notes |
|---|---|---|---|
| `governance.template_conflict` | conflict | `revision` in the WHERE | no row changed |
| `governance.template_limit_reached` | invariant | app only | counted under an advisory lock |
| `governance.proposal_in_progress` | conflict | app only | checked under the lock of the readings limit |
| `governance.proposal_outdated` | conflict | app only | latest, not rejected, no later wording, documents on the item |
| `governance.proposal_input_invalid` | validation | app only | |

## Migration plan / expand-contract map

Live files; the staged pairs are in the parent folder, `docs/features/board-protocol/migrations/20261228100000`–`20261228100004`.

| Order | Live file | Change | Phase | Shipped in | Down | Backfill note |
|---|---|---|---|---|---|---|
| 1 | [`00067_create_decision_templates.sql`](../../../services/core/migrations/00067_create_decision_templates.sql) | new table, RLS | - | PR #105 | drop table | - |
| 2 | [`00068_create_decision_proposals.sql`](../../../services/core/migrations/00068_create_decision_proposals.sql) | new table, RLS | - | PR #105 | drop table | - |
| 3 | [`00069_add_agenda_item_versions_report_motion.sql`](../../../services/core/migrations/00069_add_agenda_item_versions_report_motion.sql) | nullable columns | expand | PR #105 | drop columns | none, NULL reads as empty |
| 4 | [`00070_index_agenda_item_versions_proposal.sql`](../../../services/core/migrations/00070_index_agenda_item_versions_proposal.sql) | FK index, CONCURRENTLY | - | PR #105 | drop index | a failed build leaves an invalid index: Down, then Up |
| 5 | [`00071_add_counterparty_code.sql`](../../../services/core/migrations/00071_add_counterparty_code.sql) | nullable columns | expand | PR #105 | drop columns | none |

**Reversibility:** a rollback drops the templates, the proposals, «Розгляд», «Запропонував» and the ЄДРПОУ. PR #105 records a run down to 63 and up again on a filled throwaway database with the old columns unchanged.

## Deviations from the rules

None found: no CHECK, trigger or business default in the five files. `questions`, `clarifications` and `person_input` are JSONB read whole, never queried by field.

## Seeds

None. The three beginnings of a template are copy of the web form.

## Test fixtures

- `testdb.NewTwoAssociationsWithOwner(t)` with rows seeded at version 63 - `proposal_migration_test.go`.

## Drift

- Schema vs source: none found by reading the migrations against the queries; no tool was run.
- Model vs spec: none.

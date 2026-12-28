---
status: Draft
skill: ao-data-model
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #100", "PR #103"]
feature_size: "M"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: ""
contexts: [identity, governance]
---

# Data model - self-hosted-setup

> Written after the feature shipped, from PR #100 and #103, the live migrations and the data models of association-onboarding and board-protocol.

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)

No new table. One column becomes optional. Full tables: [association-onboarding](../association-onboarding/data-model.md), [board-protocol](../board-protocol/data-model.md).

## ER diagram

Only the columns this feature reads or writes in a new way.

```mermaid
erDiagram
    %% identity
    associations {
        uuid id PK
        text name
        varchar edrpou UK
        varchar address
        varchar state
    }
    %% governance
    board_members {
        uuid id PK
        uuid association_id
    }
    association_settings {
        uuid id PK
        uuid association_id
        uuid created_by_member_id FK "NULL: the admin off the board"
    }
    board_members |o--o{ association_settings : authors
    associations ||..o{ board_members : "id only"
```

## Context ownership

| Table | Owning context | New / existing | Change |
|---|---|---|---|
| `associations` | identity | existing | no schema change; the three values are inserted by the opening and updated in place |
| `association_settings` | governance | existing | `created_by_member_id` nullable |
| `board_member_revisions` | governance | existing | no schema change; `position` also holds `auditor`, checked in Go |

## Entities

### `association_settings` (`governance`)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `created_by_member_id` | `uuid` | NULL (was NOT NULL), FK → `board_members(id)` | AC-16 | NULL: saved by the адміністратор off the board |

**Mutability:** append-only revisions, unchanged.

## Indexes

None added.

## Query -> index map

| Query (sqlc name) | Context | Flow / AC | Served by |
|---|---|---|---|
| `SoleAssociationCandidates` | identity | Flow 3, 5 / AC-19 | reads until 2 rows; an installation holds one or two |
| `LockOpening` | identity | Flow 1, 2 / AC-02 | advisory lock, no table |
| `AssociationExists` | identity | Flow 1, 2 / AC-02 | the same few rows |
| `UpdateAssociation` | identity | AC-06 | PK |

## Error catalogue -> constraints

| Code | Kind | Backed by | Notes |
|---|---|---|---|
| `identity.association_already_connected` | conflict | the unique code of `associations`; the opening lock with its re-check | a unique constraint alone was rejected (repo ADR 0008): the seeded row and the other mode need many rows |
| `governance.roster_entry_invalid` | validation | app only | `RosterService.validate` |

## Migration plan / expand-contract map

| Order | Live file | Change | Down |
|---|---|---|---|
| 1 | [`00063_make_association_settings_author_optional.sql`](../../../services/core/migrations/00063_make_association_settings_author_optional.sql) | DROP NOT NULL, no row changes | SET NOT NULL; fails while a revision without an author exists |

PR #100 has no migration. `TestSettingsAuthorMigrationKeepsRevisions` covers 00063 both ways.

**Reversibility:** refused on purpose while the адміністратор's revisions exist, so settings are not lost silently.

## Deviations from the rules

None in this feature.

## Seeds

None added. The row of [`00004`](../../../services/core/migrations/00004_create_associations.sql) is treated as «no association» until it has a code or board members.

## Test fixtures

`newInstallation` and `emptyInstallation` in `services/core/cmd/api/installation_test.go`.

## Drift

- Model vs spec: none found.
- Later on main: PR #112 keeps the replaced values in the history of changes.

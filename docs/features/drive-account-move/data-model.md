---
status: Draft
skill: ao-data-model
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: ""
contexts: [identity, governance]
---

# Data model - drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · the parent [data model](../association-onboarding/data-model.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)

Described from the branch files `services/core/migrations/00075_create_storage_moves.sql` and `00076_create_file_moves.sql`. They are not
on main and the numbers are not final: whoever merges second renumbers. The staged copies are in `association-onboarding/migrations/` on the branch.

## ER diagram

```mermaid
erDiagram
    ASSOCIATIONS ||--o| GOOGLE_CONNECTIONS : "works with"
    ASSOCIATIONS ||--o| STORAGE_MOVES : "moves to"
    ACCOUNTS ||--o{ STORAGE_MOVES : "authorized or started"
    ASSOCIATIONS ||--o{ FILES : owns
    FILES ||--o| FILE_MOVES : "copy of"
    STORAGE_MOVES {
        uuid id PK
        uuid association_id UK
        varchar google_account_email
        bytea refresh_token_ciphertext
        varchar state
        varchar problem
        uuid started_by_account_id FK
    }
    FILE_MOVES {
        uuid file_id PK
        uuid association_id
        varchar drive_file_id
        varchar drive_revision_id
        varchar problem
        varchar left_in_account_email
    }
    GOOGLE_CONNECTIONS {
        uuid association_id UK
        varchar moved_from_account_email
    }
```

## Context ownership

| Table | Owning context | New / existing |
|---|---|---|
| `storage_moves` | `identity` | new |
| `google_connections` | `identity` | existing, one nullable column |
| `file_moves` | `governance` | new |
| `files` | `governance` | existing; the switch replaces `drive_file_id` and `drive_revision_id` |

## Entities

### `storage_moves` (identity)

| Column | Type | Constraints | Origin |
|---|---|---|---|
| `id` | UUID | PK | AC-07: the runner acts only on this very move |
| `association_id` | UUID | NOT NULL, FK, UNIQUE | one move per association |
| `google_account_email` | VARCHAR(320) | NOT NULL | AC-01 |
| `refresh_token_ciphertext`, `refresh_token_nonce` | BYTEA | NOT NULL | the new account's key, encrypted |
| `encryption_key_id` | VARCHAR(64) | NOT NULL | as in `google_connections` |
| `scopes` | VARCHAR(500) | NOT NULL | as above |
| `drive_root_folder_id` | VARCHAR(128) | NULL | as above |
| `authorized_by_account_id` | UUID | NOT NULL, FK, indexed | who consented |
| `state` | VARCHAR(16) | NOT NULL | `proposed`, `running`, `attention`; transitions in Go |
| `problem` | VARCHAR(32) | NULL | AC-06, AC-11 |
| `started_by_account_id` | UUID | NULL, FK, indexed | AC-13 |
| `created_at` | TIMESTAMPTZ | NOT NULL `DEFAULT now()` | rules |

Deleted by the switch and by a cancel.

### `google_connections.moved_from_account_email` VARCHAR(320) NULL

The account the last move left (AC-07); kept by a reconnect of the same account.

### `file_moves` (governance)

| Column | Type | Constraints | Origin |
|---|---|---|---|
| `file_id` | UUID | PK, FK → `files` `ON DELETE CASCADE` | AC-03 |
| `association_id` | UUID | NOT NULL, indexed | AC-16 |
| `drive_file_id` | VARCHAR(128) | NULL | the id reserved in the new account (AC-06) |
| `drive_revision_id` | VARCHAR(128) | NULL | set = copied and checked (AC-07) |
| `problem` | VARCHAR(16) | NULL | `missing` or `changed` (AC-08) |
| `left_in_account_email` | VARCHAR(320) | NULL | set at the switch for a file left behind (AC-09); such a row outlives later moves |
| `created_at` | TIMESTAMPTZ | NOT NULL `DEFAULT now()` | rules |

Both tables have forced row-level security with the policy `association_isolation`.

## Indexes

| Index | Columns | Serves |
|---|---|---|
| `uq_storage_moves_association_id` | `(association_id)` | `GetStorageMove`, one move per association |
| `idx_storage_moves_authorized_by`, `idx_storage_moves_started_by` | the account columns | FK |
| `idx_file_moves_association_id` | `(association_id)` | copies, problems and left files of one association |

## Query -> index map

| Query (sqlc) | Context | AC | Served by |
|---|---|---|---|
| `InsertStorageMove`, `GetStorageMove`, `SetStorageMoveState`, `DeleteStorageMove` | identity | AC-01, AC-03, AC-10 | `uq_storage_moves_association_id` |
| `ListFilesToMove`, `StoredFilesSummary`, `CountFilesNotMoved` | governance | AC-05, AC-07 | `idx_files_association_id`, PK of `file_moves` |
| `CopiedFilesSummary`, `ListMovedCopies`, `ListFileMoveProblems`, `ListLeftFiles` | governance | AC-05, AC-08, AC-09 | `idx_file_moves_association_id` |
| `SaveFileMove`, `DeleteFileMove` | governance | AC-06 | PK |
| `DeleteFileMoves`, `DeleteFileMoveProblems` | governance | AC-03, AC-08, AC-10 | `idx_file_moves_association_id` |
| `SwitchFilesToCopies`, `DeleteCopiedFileMoves`, `LeaveFiles`, `DeleteFilesLeftIn` | governance | AC-07, AC-09 | `idx_file_moves_association_id` |

## Error catalogue -> constraints

All four new codes are app only, under the lock of the `associations` row; no constraint raises them.

## Migration plan / expand-contract map

| Order | File on the branch | Change | Phase | Down |
|---|---|---|---|---|
| 1 | `00075_create_storage_moves.sql` | new table; nullable column in `google_connections` | expand | drop column, drop table |
| 2 | `00076_create_file_moves.sql` | new table | expand | drop table |

## Deviations from the rules

None.

## Seeds

None.

## Test fixtures

`newMoveEnv` in `governance/file_moves_test.go`: an association with an «old» and a «new» fake storage.

## Drift

- The parent data model on the branch has no `left_in_account_email` and says that the next move clears the files left behind; the staged `NNNNN_create_file_moves.sql` has no such column either. The live file and the queries have it (PRD §8).
- `cases.drive_folder_id` and `protocols.drive_folder_id` are written by no code and are not touched by a move (ADR 0011).

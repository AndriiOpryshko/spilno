---
status: Draft
skill: ao-data-model
retrospective: true
sources: ["PR #109", "board-protocol data-model", "migration 00074"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: "https://github.com/AndriiOpryshko/spilno/pull/109"
contexts: [governance]
---

# Data model - protocol-pdf

> Written after the feature shipped, from PR #109, its code and the parent [data-model](../board-protocol/data-model.md), which holds the full tables.

> **Inputs:** [PRD](./PRD.md) · [SAD](./sad.md) · [CONTEXT](./CONTEXT.md) · rules [`.claude/rules/migrations.md`](../../../.claude/rules/migrations.md)

The tables existed already. The feature is the first to write rounds, votes and copies, and it changes one constraint.

## ER diagram

```mermaid
erDiagram
    PROTOCOLS ||--o{ POLL_ROUNDS : "voted in"
    PROTOCOLS ||--o{ PRINT_COPIES : "printed as"
    POLL_ROUNDS ||--o{ POLL_VOTES : has
    FILES ||--o| PRINT_COPIES : "bytes of"
    PROTOCOLS {
        uuid id PK
        uuid association_id
        varchar state
        integer revision
        integer number "NULL until the vote is finished"
    }
    POLL_ROUNDS {
        uuid id PK
        uuid protocol_id FK
        integer round_number
        integer protocol_revision
        jsonb frozen
        timestamptz closed_at
        uuid closed_by_member_id FK
    }
    POLL_VOTES {
        uuid id PK
        uuid poll_round_id FK
        uuid agenda_item_id FK
        uuid board_member_id FK
        varchar choice
    }
    PRINT_COPIES {
        uuid id PK
        uuid protocol_id FK
        integer protocol_revision
        integer number "NULL for the preview"
        uuid file_id FK
        timestamptz voided_at
    }
    PROTOCOL_REGISTERS {
        uuid association_id UK
        integer next_number
    }
```

## Context ownership

All in `governance`, all existing.

| Table | What the feature does |
|---|---|
| `protocols` | sets and clears `number`, moves `state`, raises `revision` |
| `protocol_registers` | row lock of numbering; `next_number` kept equal to the rule of AC-10 |
| `poll_rounds`, `poll_votes` (`00021`) | first writer |
| `print_copies` (`00023`, changed by `00074`) | first writer |
| `files`, `meetings`, `protocol_transitions` | one row per PDF; `held_at` on a new date; one row per change of state |

## Entities

Only the columns this feature gives a meaning to; types and the rest are in the parent.

| Column | Constraint | Origin | Notes |
|---|---|---|---|
| `protocols.number` | NULL, UNIQUE `(association_id, number)` | AC-10, AC-13 | the only holder of a number; released by a return |
| `print_copies.number` | NULL since `00074` | AC-01 | NULL is what a preview is; holds nothing for the register |
| `print_copies.protocol_revision` | UNIQUE `(protocol_id, protocol_revision)` | AC-21 | a second press makes no second copy |
| `print_copies.voided_at` | NULL | AC-12, AC-18 | set once; the row and the file stay |
| `poll_rounds.frozen` | JSONB NOT NULL | AC-03, AC-25 | `domain.Printed`: requisites, date, form, board, chair, texts with values and card revisions; never rewritten |
| `poll_votes.choice` | NOT NULL | AC-05 | votes are append-only; the latest of a member on an item counts |

Opening the vote leaves `protocols.revision`; finishing, a number, a date, renumbering and a return raise it. So the guarded
update asks for the expected state too.

## Indexes

None added.

## Query -> index map

| Query (sqlc name) | AC | Served by |
|---|---|---|
| `LockProtocolAtRevision`, `HoldProtocol`, `UpdateProtocolAtRevision` | AC-08, AC-21 | PK |
| `ListPollRounds`, `GetLastPollRoundFrozen` | AC-05, AC-09 | `uq_poll_rounds_protocol_round` |
| `ListPollVotes` | AC-05 | `idx_poll_votes_round_item_member_created` |
| `ListPrintCopies` | AC-25 | `uq_print_copies_protocol_revision` |
| `ListNumberedProtocols`, `LargestProtocolNumber`, `ProtocolNumberTaken` | AC-10, AC-13, AC-16 | `uq_protocols_association_number` |
| `ClearProtocolNumbers` | AC-16 | PK |

Read from the definitions; no query plan was recorded. Every query filters by `association_id`.

## Error catalogue -> constraints

| Code | Backed by | Notes |
|---|---|---|
| `governance.protocol_number_taken` | app check under the register's lock | `uq_protocols_association_number` is the last guard |
| `governance.draft_revision_conflict` | guarded update, `uq_print_copies_protocol_revision`, `uq_poll_rounds_protocol_round` | mapped by `secondRound` in `adapters/postgres/polls.go` |
| `governance.renumbering_changed` | app only | the list is computed again under the locks |
| the others of PRD §5.1 | app only | rules of the state |

## Migration plan / expand-contract map

| Order | Live file | Change | Phase | Down |
|---|---|---|---|---|
| 1 | [`00074_make_print_copy_number_optional.sql`](../../../services/core/migrations/00074_make_print_copy_number_optional.sql) | `print_copies.number` drops NOT NULL | expand | a preview becomes a void copy with number 0, then NOT NULL again |

It was `00072` in the branch until `017ce49`. The first build had `00072_allow_deleting_numbered_drafts.sql`, removed in
`e0992a6`; it never reached `main`. The staged copy is in the parent's `migrations/` (`20261229100000`).
`TestPrintCopyNumberMigrationKeepsPreviews` runs Down and Up with a preview in the table.

**Reversibility:** the Down keeps every row and file; a preview loses only the difference between "no number" and 0.

## Deviations from the rules

None.

## Seeds

None.

## Test fixtures

- `newPollEnv`, `readyToVote`, `inVote`, `finished` in the `governance` integration tests: a чернетка ready for the PDF, a protocol in voting, a finished one.

## Drift

- Schema vs source: the comments of `00017` («never cleared») and `00023` (a rendering job) describe the rules before ADR-0024. Merged migrations are not edited.
- Model vs spec: none.

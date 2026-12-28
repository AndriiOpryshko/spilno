---
status: Living
skill: ao-discovery
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
---

# Domain Context — drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

Shared terms are defined in the [association-onboarding CONTEXT](../association-onboarding/CONTEXT.md) and the
[board-protocol CONTEXT](../board-protocol/CONTEXT.md). The terms below are added to the first one on the branch.

## Glossary

- перенесення сховища — the change of the storage account together with every file: copy, check, then switch. It is *proposed* after the consent with another account, *runs* once a person confirms it, and *waits for a decision* when some files cannot be read. NOT a reconnect of the same account.
- новий акаунт / старий акаунт — during a move, the account the files go to and the connected one they are read from. The old account stays the storage until the switch.
- залишений файл — a file a move was finished without, because the old account no longer had it or its bytes differ from the record. NOT deleted: it stays in the old account, if it is there at all.

## Invariants

- The old account always stays the storage until every file is copied and checked, or a person accepts exactly the listed files.
- A file record can never point to an account other than the one that holds the file, except a залишений файл, which is always listed.
- A signed protocol's snapshot and fingerprint can never change because of a move.
- spilno can never delete a file in the old account because of a move.
- While a move runs or waits, nobody can add, split or delete a stored file or make a protocol PDF.
- An association always has at most one move.
- A залишений файл always stays listed until the files move back to its account.

## Sentinel errors

- `identity.storage_move_running` — a third account during a move.
- `identity.storage_move_changed` — the account, the state or the list is not what the person saw.
- `identity.storage_move_not_found` — there is no move.
- `governance.storage_moving` — files are view-only.
- `identity.storage_account_personal`, `identity.board_only`, `identity.association_disabled`, `governance.storage_unavailable` — existing codes the move also answers.

Removed by this feature: `identity.storage_has_files` (still on main).

## Org-filter invariant

`storage_moves` and `file_moves` carry `association_id` with forced row-level security
([ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)); every query also
filters on `association_id`. A caller off the roster gets `identity.not_current_member` before any row is read; an association
without a move answers `identity.storage_move_not_found`.

## Out of scope

A worker process, deletion on any Drive in the old account, revoking the old consent at Google.

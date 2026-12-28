---
status: Draft
skill: ao-discovery
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "01"
ticket: ""
value_score:
  rice: N/A
  state: proposed
feasibility_state: proposed
---

# Idea Brief — drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

## 1. Raw idea

The owner's decision, from the prompt of 2026-12-27 (Ukrainian, verbatim): «акаунт Google Drive **можна змінити й тоді, коли в ньому вже є файли, з перенесенням усіх файлів** у новий акаунт».

## 2. Problem

The storage account could be changed only before the first file. An association that started on a personal account could never
leave it without leaving every document behind.

## 3. Users

- A член правління or the адміністратор changes the account.
- The ревізор sees how the move goes and changes nothing.
- Everybody in the association reads the files meanwhile. Frequency: N/A - not recorded at the time.

## 4. Why now

One association with data already runs on the owner's server, and the refusal was a known limit of the settings delivered in
PR #103. The same work closes a known race: a change of account during the very first upload.

## 5. Out of scope

- Deleting anything in the old account.
- A background worker (board-protocol T14).
- Changing a signed protocol or its fingerprint.

## 6. Status quo and alternatives

### Status quo

Another account is refused while a file exists. The same account can be reconnected at any time.

### Alternatives

N/A - no market research was recorded. Google's own copy and ownership transfer were studied and rejected (§14).

## 7. Strategic approaches

Three approaches were not worked out at the time. The one taken: **copy every file through spilno, check it, then switch once**.

- **Key trade-off**: every byte passes through the server, and files are view-only meanwhile.
- **AI boundary**: no AI takes part.
- **Effort signal**: L (parent task T138).

## 8. Multi-perspective feedback

N/A - not recorded at the time; the independent review has not run yet.

## 9. Trade-offs and edge cases

- A file is gone from the old account, or its bytes differ from the record.
- Access to either account is lost, or the new one is full.
- The server restarts in the middle.
- Somebody uploads while the move starts.
- A person changes their mind: cancel, or a third account.

## 10. Risks

- A record that points to a file of another account; the signal is a document that no longer opens.
- A person deletes the old folder while a file still lives only there; the screen names such files.

## 11. RICE — Claude proposed

N/A - not recorded at the time. **State**: proposed.

## 12. Feasibility — Claude proposed

Google's documentation was read on 2026-12-28 (ADR 0011). That two accounts work side by side is a reading of it, not yet
proven on real accounts. **State**: proposed.

## 13. Recommendation

Copy through spilno; the old account stays the storage until every copy is checked (§7, §9).

## 14. Parked & rejected approaches

| Approach | Status | Reason (ADR 0011) |
|---|---|---|
| Google's copy or ownership transfer | rejected | consent or sharing for each file |
| Switch file by file | rejected | every read must know the account; a cancel splits the library |
| Block nothing during the move | rejected | a file added or deleted meanwhile would be lost or come back |
| Delete the old files | rejected by the owner | the old account is the way back |
| A worker job now | parked | no worker process yet; revisit with board-protocol T14 |

## 15. Open questions

See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth

| Value | Source | Written by | Who may change it |
|---|---|---|---|
| sha256 and size of a file | the record made at upload | data | nobody |
| file name and folders | the old Drive at the time of the copy | data | a person, on Drive |
| the accounts' addresses | the Google consent | data | a new consent |
| files left behind | the move | data | a move back to that account |

## 17. Repo reference

- **Bounded context**: `identity` (connection, move), `governance` (files).
- **Adjacent modules**: `governance/adapters/gdrive`, `identity/app/storage.go`, [change-history](../change-history/PRD.md).
- **Sentinel error seeds**: `governance.storage_moving`, `identity.storage_move_changed`.

## 18. Legal and competence check

- **Who decides**: N/A - no rule of the charter was named. The rights are those of connecting the storage.
- **What happens if this is wrong**: a signed protocol's file could not be opened; its text and fingerprint stay in the database.

## Related

[PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [self-hosted-setup](../self-hosted-setup/PRD.md) · [google-sign-in](../google-sign-in/PRD.md) · [change-history](../change-history/PRD.md)

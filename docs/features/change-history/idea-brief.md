---
status: Draft
skill: ao-discovery
retrospective: true
sources: ["PR #112", "docs/adr/0010", "docs/features/association-onboarding", "owner's prompts of 2026-12-27 and 2026-12-28", "task-lead log, answers.md, plan.md, review.md, user-review.md"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "01"
depth: easy
ticket: ""
value_score:
  rice: null
  state: proposed
feasibility_state: proposed
---

# Idea Brief — change-history

> Written after the feature shipped, from PR #112, its code and [association-onboarding](../association-onboarding/PRD.md) (US-12). No discovery interview was held; the prompts and the task-lead log are not in the repo.

## 1. Raw idea

> давай продовжимо з 3 пр і додамо істоірю змін (аудит). зірочки давай теж додамо

The product owner, 2026-12-27. «Зірочки» are the marks of required fields; the last of them went into the same PR.

## 2. Problem

The association's data, requisites and fund were overwritten in place: the last save won, and nobody could see who changed an IBAN or what it was before. The storage connection and decision templates left no trace either, and deleting a document removed every change of its card. No count of real incidents was recorded.

## 3. Users

- член правління and адміністратор: make the changes and read who changed what.
- ревізор: reads, changes nothing.

How often they read it: N/A - not recorded at the time.

## 4. Why now

The bank account, the fund and the managing company had just become editable in the browser (PR #106), with «no history, the last save wins» written down as a decision. The owner reversed that decision the same day.

## 5. Out of scope

- Moving the files to another Drive account: the next PR of the same prompt ([T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md)), not done here.
- The history on an installation that serves many associations.
- Undoing a change from the history.

## 6. Status quo and alternatives

### Status quo

The roster, the protocol settings and the document cards were already kept as versions with an author, but no screen showed them together. Everything else kept only its last value.

### Alternatives

N/A - no market research was recorded at the time.

## 7. Strategic approaches

Three strategic approaches were not compared. The owner chose from options the assistant offered (task-lead log, answers.md):

| Question | Chosen | Price |
|---|---|---|
| What is covered | «Налаштування і документи», in one PR; decision templates added on 2026-12-28 | a large PR |
| Which values | «Старе й нове повністю», the IBAN too | personal data is kept a second time |
| Who reads, where | the board, the адміністратор and the ревізор, in one tab «Історія», newest first | - |
| How long | «3 роки» | expired records must go without a background job |
| Versions older than 3 years | «Ховати з вкладки» | they stay in the database, and the [privacy guide](../../privacy.md) says so |
| A deleted document | «Уся історія картки» | a deletion does not erase the values for 3 years |

## 8. Multi-perspective feedback

N/A - not recorded at the idea stage. What the reviewers of the code found is in [CH4](./tasks/CH4-record-list-and-forget.md) and [CH7](./tasks/CH7-history-tab.md).

## 9. Trade-offs and edge cases

Trade-offs: the last column of §7. Edge cases handled: a save that changes nothing; a refused save; two saves at once; an author who left or was renamed; a split file; a new version under the same file name; a template whose basis document got a newer version.

## 10. Risks

- Correcting a value does not erase the old one from the history.
- A new place that saves settings and does not write to the history is missing from it, with no signal.

## 11. RICE — Claude proposed

N/A - not estimated at the time.

## 12. Feasibility — Claude proposed

N/A - not assessed separately; the feature is merged.

## 13. Recommendation

What the plan proposed and the code does: one list for all changes. What already had versions is shown from them, and only what left no trace is recorded anew ([ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)). The owner tried it on a stand on 2026-12-28 and had no remarks (task-lead log, user-review.md).

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | A separate context, a table per context, a platform package, a view, triggers, a row per field | rejected | [ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md), «Considered alternatives» | - |
| 2 | A background job that deletes expired records | parked | there is no worker yet | [board-protocol T14](../board-protocol/tasks/T14-river-worker-jobs.md) |

## 15. Open questions

See [PRD §8](./PRD.md).

## 16. Source of truth

| Value in the history | Source | Written by | Who may change it |
|---|---|---|---|
| Old and new values of data, requisites, fund, storage, templates | the save itself | data | nobody |
| Roster, protocol settings, cards, uploads | their stored versions | data | nobody |
| Author and time | the signed-in person and the moment of the save | data | nobody |

No AI writes anything here.

## 17. Repo reference

- **Bounded context**: `governance` owns the history; `identity` and `finance` write to it.
- **Adjacent modules**: `services/core/internal/governance/app/history.go`, `services/core/internal/identity/history.go`, `services/core/internal/finance/app/funds.go`, `apps/web/src/features/governance/history/`.
- **Sentinel error seeds**: none new.

## 18. Legal and competence check

- **Who decides**: N/A - the history records changes, it takes no decision.
- **Personal data**: names, emails, address, phone, IBAN and ЄДРПОУ for 3 years ([privacy](../../privacy.md)). The legal ground for 3 years: N/A - not recorded at the time; it is the owner's choice.

## Related

- [CONTEXT](./CONTEXT.md) · [PRD](./PRD.md) · [SAD](./sad.md) · [T140](../association-onboarding/tasks/T140-history-of-changes.md)

---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: S
stage: "01"
depth: easy
retrospective: true
sources: ["PR #110", "task-lead log protocols-page", "docs/features/board-protocol/tasks/T50-one-protocols-page.md"]
value_score:
  state: proposed
feasibility_state: proposed
---

# Idea Brief — protocols-page

> Written after the feature shipped, from PR #110, its code, the task-lead log and [board-protocol](../board-protocol/PRD.md) (US-19, [T50](../board-protocol/tasks/T50-one-protocols-page.md)).

## 1. Raw idea

The first request was not recorded verbatim. T50 retells it: «The product owner asked for one page, with the search of the реєстр on the list of all protocols.»

After trying the page on 2026-12-28 the owner added (task-lead log, user-review.md):

> якщо знятий з розгляду - він не резервує номер. номер резервує тільки той протокол, який ми проголосували - там інша сессія цим займається. […] також має бути фільтр за статусом

## 2. Problem

The menu had two lists of protocols, «Протоколи» and «Реєстр протоколів», and only the second had a search. Looking for a protocol, a person had to know which entry held it.

## 3. Users

Член правління (works on and looks for protocols), ревізор and the installation's admin (read). How often: not recorded.

## 4. Why now

The owner's request (T50, PR #110). No other trigger is recorded.

## 5. Out of scope

- The page of one protocol: [protocol-page](../protocol-page/PRD.md).
- The PDF, the vote, how numbers are given, «Перенумерувати за датами»: [protocol-pdf](../protocol-pdf/PRD.md).
- Signing, which writes the entries of the реєстр ([T29](../board-protocol/tasks/T29-lock-with-signed-copy.md)), and withdrawal ([T30](../board-protocol/tasks/T30-withdraw-and-copy.md)).
- Searching computed sums and shares themselves (T50).

## 6. Status quo and alternatives

Status quo: two menu entries; «Протоколи» without a search. Alternatives: N/A - no research was recorded.

## 7. Strategic approaches

N/A - the plan in the task-lead log holds one approach: one page, two tabs, one search. No others were compared.

## 8. Multi-perspective feedback

N/A - not recorded before the work. What the reviews of the finished change found is in the [tasks](./tasks/_epic.md).

## 9. Trade-offs and edge cases

- A card changes after signing: a signed protocol is still found by what was signed.
- A draft has no items yet: only the meeting date finds it.
- The counterparty is on one item and the name on another, or the sum on another document: not a match.
- A card with only the sum without ПДВ meets no sum bound: «Сума до сплати» is searched (plan.md).
- The same letters stored in two Unicode forms: both are found.
- An old address of the реєстр still opens.

## 10. Risks

- The search takes up to 450 ms on 3000 protocols, measured in PR #110; the parent expects 15-20 protocols a year.
- Search text could reach logs: cut in the proxy, checked in the program's log and spans by tests.

## 11. RICE — Claude proposed

N/A - no inputs were recorded, none are invented. **State**: proposed

## 12. Feasibility — Claude proposed

Shipped; not assessed beforehand. **State**: proposed

## 13. Recommendation

One page «Протоколи» with the tabs «Усі» and «Підписані рішення» and one search for both. After the first trial the owner asked for the status filter and for no number on a withdrawn protocol; after the second he had no comments («ну наче гуд», user-review.md). §6, §8 and §11 hold no evidence to cite.

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | Match the cards inside the list query | rejected | it made the whole list slow, 500–700 ms ([board-protocol data-model](../board-protocol/data-model.md)) | none |
| 2 | Show withdrawn numbers as gaps in the реєстр | removed | the owner's comment in §1 ([ADR-0017](../board-protocol/adr/0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md)) | none |
| 3 | Drop the exact sum from the contract of the registry search | parked | a contract change of its own (review.md) | not recorded |

## 15. Open questions

See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth

| Value on the page | Source | Written by | Who may change it |
|---|---|---|---|
| Name, counterparty, sum of a signed decision | the signed entry of the реєстр | data | nobody |
| Name of an item of any other protocol | its latest wording | board | член правління |
| Counterparty and sum of any other protocol | the latest card of the newest version of a linked document | board | член правління |
| Meeting date | the meeting; for a signed protocol, the signed entry | board | член правління, before signing |

## 17. Repo reference

- **Bounded context**: `governance`
- **Adjacent modules**: `services/core/internal/governance`, `apps/web/src/features/governance/protocols`, `apps/web/src/features/governance/registry`
- **Sentinel error seeds**: `governance.search_invalid` (existed before)

## 18. Legal and competence check

N/A - the page takes no decision and changes no record. The legal checks of a protocol are in the [board-protocol brief](../board-protocol/idea-brief.md).

## Related

[CONTEXT](./CONTEXT.md) · [PRD](./PRD.md) · [board-protocol](../board-protocol/PRD.md)

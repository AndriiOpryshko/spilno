---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
stage: "01"
depth: easy
ticket: ""
retrospective: true
sources: ["PR #97"]
value_score:
  rice: "N/A"
  state: proposed
feasibility_state: proposed
---

# Idea Brief — Протокол на одній сторінці

> Written after the feature shipped, from PR #97, its code, the owner's prompts of 2026-12-27 and
> [board-protocol](../board-protocol/PRD.md) (US-15, ADR-0019, ADR-0020, T46). No discovery interview was held; a
> section without evidence says so.

## 1. Raw idea

From the owner's prompt for the first release (in Ukrainian, shortened):

> «Зараз треба створити справу, завантажити в неї файли й лише тоді почати протокол. Це незручно. Має бути так:
> „Новий протокол“: дата засідання, головуючий, і одразу відкривається робоча сторінка протоколу. Усе видно в одному
> місці.»

## 2. Problem

To write a protocol a person first had to make a справа, upload files into it, and only then start the draft. The same
document could not serve two protocols, and nothing told the author that a document had changed under a written sum.
Time per protocol and the number of mistakes were not measured.

## 3. Users

Члени правління, who write the protocol; the головуючий, who signs it later. Frequency: not recorded.

## 4. Why now

The first release needs a protocol that one person can make from start to end; the library of documents (#95) had just
made documents independent of a справа.

## 5. Out of scope

- Reading a document by a model, proposing the text, the number and the PDF: each was planned as its own PR.
- Votes, withdrawal and backups were postponed by the same prompt.
- Deleting existing справи: «Наявні дані не видаляємо».

## 6. Status quo and alternatives

**Status quo:** the справа flow of [board-protocol](../board-protocol/PRD.md) (AC-03, AC-03c), see §2.
**Alternatives:** N/A - no competitor research was recorded at the time.

## 7. Strategic approaches

Three product approaches were not compared. What was compared is how a text gets its sums
([ADR-0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md)):

1. **Read the card** each time the text is shown. Chosen ●
2. **Copy the sum** into the decision and refresh the copies when a card changes.
3. **Copy, and let a person press «Оновити»** in every protocol.

**AI boundary:** no model takes part in this feature.

## 8. Multi-perspective feedback

N/A - not recorded at the time. The one recorded reaction is the owner's after trying the page: a text that kept the last
confirmed sum was not understandable, so the text now shows the current card (ADR-0020, amended 2026-12-27).

## 9. Trade-offs and edge cases

| Approach (§7) | Pros | Cons |
|---|---|---|
| 1 | one confirmation per sum, no copy to go stale | changing a card changes every draft before anyone confirms it |
| 2 | the text is stable by itself | a second confirmation and an event that can be missed |
| 3 | simple | one more step before every PDF |

Edge cases handled: a new version without sums; a document whose value stands in the text; two people editing one draft;
drafts started from a справа; a головуючий who is not on the board on the new date.

## 10. Risks

- An unconfirmed sum reaches a signed paper → «Перед PDF» blocks while a sum is unconfirmed.
- Typed text is lost when somebody else saves first → the refused text stays on the screen.
- Old drafts lose their documents → a migration links them; nothing is deleted.

## 11. RICE — Claude proposed

N/A - not recorded at the time. **State**: proposed

## 12. Feasibility — Claude proposed

N/A - not recorded at the time; the feature is built. **State**: proposed

## 13. Recommendation

Approach 1 of §7, accepted by the owner on 2026-12-27 (commit `fd8e24b`).

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 2 | copy with an event | rejected | second confirmation; a write into every draft on each card change | - |
| 3 | copy with «Оновити» | rejected | one more step before each PDF | - |

## 15. Open questions

See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth

| Value in the protocol | Source | Written by | Who may change it |
|---|---|---|---|
| meeting date, головуючий | the meeting | член правління | член правління, while the protocol is a чернетка |
| sum, number, date, counterparty | the card of the newest version of a document | a person, on the card | член правління, on the card or from the text |
| wording, name of the item, «Ваш опис» | the item | член правління | член правління |
| board on the date | the roster | the board | the board, in its roster |

## 17. Repo reference

- **Bounded context**: `governance` (existing)
- **Adjacent modules**: `services/core/internal/governance`, `apps/web/src/features/governance/protocols`
- **Sentinel error seeds**: `governance.document_in_text`, `governance.document_in_use`

## 18. Legal and competence check

N/A - not recorded at the time for this feature; the rules of the charter stay in
[board-protocol](../board-protocol/PRD.md) (Stage 2).

## Related

- [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [T46](../board-protocol/tasks/T46-protocol-page.md)

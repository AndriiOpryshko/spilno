---
status: Draft
skill: ao-discovery
retrospective: true
sources: ["PR #95", "PR #97", "board-protocol ADR-0019", "board-protocol PRD US-14", "owner's prompts of 2026-12-27 (not in the repo)"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
stage: "01"
depth: easy
ticket: ""
value_score:
  rice: "N/A"
  state: proposed
feasibility_state: proposed
---

# Idea Brief — Бібліотека документів ОСББ

> Written after the feature shipped, from PR #95, its code, [ADR-0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md)
> and [board-protocol PRD](../board-protocol/PRD.md) US-14. No discovery interview was held for it as a separate feature.

## 1. Raw idea
From the product owner's prompt of 2026-12-27:
«Зараз треба створити справу, завантажити в неї файли й лише тоді почати протокол. Це незручно.»
«Документ належить бібліотеці ОСББ, а не одному протоколу: його можна використати знову. Є розділ «Документи».»

## 2. Problem
A person comes to make a protocol, but first had to open a справа and fill it with files. One кошторис also serves
several protocols (approve it, pay the invoice, accept the act), and a справа tied it to one bundle. Time lost was not
measured.

## 3. Users
- **Член правління** uploads documents, fills in their cards and confirms the sums.
- **Ревізор** and the **адміністратор** off the board read the library and change nothing (since PR #100).
- How often: board-protocol assumes 15-20 protocols a year (ADR-0005); the number of documents was not recorded.

## 4. Why now
The owner tried the справа-first order on 2026-12-27, found it inconvenient, and wanted it changed before the first release.

## 5. Out of scope
- Reading a document by a model and splitting a file: [document-reading](../document-reading/PRD.md).
- Linking a document to an agenda item, «У протоколах»: [protocol-page](../protocol-page/PRD.md).
- Several files in one upload; currencies other than the гривня (T45 «Not here»).

## 6. Status quo and alternatives

### Status quo
Files lived in a справа; the document screen of [T36](../board-protocol/tasks/T36-ui-cases-documents.md) had no card.

### Alternatives
N/A - no market research was recorded at the time.

## 7. Strategic approaches
The three options are those of ADR-0019; the brief's approach template was not filled in then.

### Approach A — Documents belong to the association
- **Thesis**: the existing version records stay, their справа becomes optional.
- **Key trade-off**: the stored name still says «справа».
- **AI boundary**: no AI in this feature; a person types and confirms every value.
- **Recommended?** ●

### Approach B — New document records, old ones copied
- **Thesis**: cleaner names. **Key trade-off**: a multi-step move of referenced records that buys no behaviour. ◯

### Approach C — Keep справи and hide them
- **Thesis**: one is created silently behind each protocol. **Key trade-off**: a document stays inside one bundle, the thing being removed. ◯

## 8. Multi-perspective feedback
N/A - not recorded at the time.

## 9. Trade-offs and edge cases
- Trade-offs per approach: §7 and ADR-0019.
- Edge cases handled: two sums that do not add up; an amount missing in the document; two people with one card; two new
  versions at once; branches of versions made before the library; a file whose record may or may not have been written.

## 10. Risks
- A person trusts a sum nobody checked. Signal: documents at «Перевірте суми» or «Заповніть картку» behind a protocol.
- A formal devil's-advocate pass: N/A - not recorded at the time.

## 11. RICE — Claude proposed
N/A - not recorded at the time; no inputs exist to compute it. **State**: proposed.

## 12. Feasibility — Claude proposed
Shown by delivery: the feature shipped on 2026-12-27. An estimate made beforehand: N/A - not recorded. **State**: proposed.

## 13. Recommendation
**Selected: Approach A** (ADR-0019): no data is copied and every existing reference stays valid.
**Locked-in pointer**: a sum reaches a decision only from a card a person confirmed.

## 14. Parked & rejected approaches
| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | B, new records | rejected | migration without new behaviour | not recorded |
| 2 | C, hidden справи | rejected | document tied to one bundle | not recorded |

## 15. Open questions
- [ ] See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth
| Value in the document | Source | Written by | Who may change it |
|---|---|---|---|
| type, number, date, counterparty, subject, term | the uploaded file | a person | a член правління, latest version only |
| the three sums | the uploaded file | a person | a член правління; a change drops that sum's confirmation |
| «Ваш опис» | the person | a person | a член правління |
| who confirmed a sum and when | the press of «Підтвердити» | data | nobody |

## 17. Repo reference
- **Bounded context**: `governance` (existing)
- **Adjacent modules**: `internal/governance/app/cases.go`, `apps/web/src/features/governance/`
- **Sentinel error seeds**: `governance.document_superseded`, `governance.document_card_conflict`, `governance.document_in_use`

## 18. Legal and competence check
- **Who decides**: nobody here; the library takes no decision. The protocol that cites a document does.
- **Charter limits**: N/A - none apply to keeping a document.
- **What happens if this is wrong**: a wrong sum could reach a signed protocol, hence the confirmation by a person.

## Related
- [CONTEXT.md](./CONTEXT.md) · [PRD.md](./PRD.md) · [board-protocol](../board-protocol/PRD.md)

---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: L
stage: "01"
depth: easy
ticket: ""
value_score:
  rice: null
  state: proposed
feasibility_state: proposed
retrospective: false
state: in progress
snapshot: "4602796 + uncommitted changes, 2026-12-28 18:00"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Idea Brief — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

No discovery interview or RICE was run. This brief is put together from the owner's prompt and answers of 2026-12-28.

## 1. Raw idea

> короч я придумав як працювати з темплейтами. те що зараз не дуже подобається. було б чудово мати або текст приближний по структурі для протоколу, або мати можливість його отримати з прикладу протоколу. той темплейт що зараз може і не допомогти, а тут буде видно і таблиці і все підряд. доречі коли ми текст генеримо я ще хочу бачити таблицю ну і взагалі повнісю як генерується наш протокол.

## 2. Problem

A шаблон рішення is a name and a hint. It does not show what the protocol will look like and may not help the model. Gemini
proposes only three texts of an item, and the whole protocol is seen first in its PDF. No time or error figures were recorded.

## 3. Users

- Член правління: writes samples, prepares the protocol, looks at it before the vote.
- Ревізор: looks only.
- Later readers of the signed protocol are those of [board-protocol](../board-protocol/PRD.md).

## 4. Why now

The one layout of the whole protocol came with [protocol-pdf](../protocol-pdf/PRD.md) (PR #109); a preview could not be built before it
without a second copy of its rules.

## 5. Out of scope

- Fonts, margins, columns of the vote table, widths of a table's columns, merged cells.
- Examples from an old `.doc`.
- Text that appears word by word; unsaved typing in the preview.
- Filling a sample from a card without the model.

## 6. Status quo and alternatives

### Status quo

Up to 20 шаблони рішення per association: a name, a hint, two areas for the частка будинку and their document
([decision-text](../decision-text/PRD.md)). A proposal stands beside the person's text; the page of the protocol is not shown.
The owner's research of 33 paper protocols: one layout for all of the board's own; a table inside an item in one of them; some hold
several questions of different structure.

### Alternatives

N/A - no competitor research was recorded.

## 7. Strategic approaches

From ADR-0025, which compared parts of the solution and not whole approaches:

| Part | Chosen | Not chosen, why |
|---|---|---|
| Layout | text with named variables | the uploaded file as the layout: needs a converter and lets a file bring its own content; a visual editor of blocks: far more to build for the same result |
| Preview | the real PDF with coloured marks | the same protocol again as a web page: a second copy of the rules that drifts |
| Example | spilno replaces the facts, a person looks, the model gets the rest | the whole text to the model: sends names and old sums; no model: the subject and the reason stay to be marked by hand (still possible) |

**AI boundary:** the model writes wording. Sums, dates, numbers and the share are put in by spilno from cards.

## 8. Multi-perspective feedback

N/A - not recorded at the time.

## 9. Trade-offs and edge cases

- An unusual name has no form to search by and stays in the text that goes to Google, so a person has to read it first.
- A scan cannot be cleaned before it is read: it goes whole, after its own warning.
- An example with several questions, alike or different; an example whose parts are not recognised.
- A layout changed or deleted while the board votes.
- An old sum that a model puts back into a proposal.

## 10. Risks

- **An old number of an example gets into a new protocol unnoticed.** The owner calls it the largest risk of the task and asks for a test of its own.
- Personal data of old protocols goes to Google: by an overlooked name, or with a scan.
- A layout can be made ugly or legally thin; spilno only checks that the parts are there.

## 11. RICE — Claude proposed

N/A - not recorded at the time. **State**: proposed.

## 12. Feasibility — Claude proposed

N/A - no assessment was recorded. Adjacent code is named in §17. **State**: proposed.

## 13. Recommendation

The owner's answers of 2026-12-28: both the items and the layout are samples; several layouts with one default; an example becomes a sample at
the press of a button and lands in a field the owner edits; its facts go to Google as clearly named variables, not blanks; the old templates become samples; the
preview stands beside the text and is a tab on a phone, refreshed after a ready answer; tables inside a text; scans too, with the original kept beside.
The owner answered «ок» to the parent documents, together with the rule for scans. That approval does not cover this folder.

## 14. Parked & rejected approaches

See §7. The first prompt recommended samples of items only and not keeping the file; the owner chose the layout as well and keeping the original.

## 15. Open questions

- See [PRD §8](./PRD.md).

## 16. Source of truth

| Value in the document | Source | Written by | Who may change it |
|---|---|---|---|
| Sum, number, date, counterparty | document card | data | член правління, in the card |
| Частка будинку | areas of the sample and a card's sum, computed by spilno | data | член правління, in the sample |
| Wording of an item | the sample, the documents, «Ваш опис» | AI, then a person | член правління |
| Headings, order of parts, signatures | вигляд протоколу | a person or the standard one | член правління |
| Requisites, attendance, number of the protocol | settings, the current roster, the numbering | data | as in [protocol-pdf](../protocol-pdf/PRD.md) |

## 17. Repo reference

- **Bounded context**: `governance`; access rules in `identity`.
- **Adjacent modules**: `governance/app/templates.go`, `app/proposals.go`, `app/poll.go`, `adapters/pdf`, `adapters/gemini`; web `features/governance/settings` and `protocols`.
- **Sentinel error seeds**: see [PRD §5.1](./PRD.md).

## 18. Legal and competence check

- **Who decides**: the board, as before; the feature changes no competence.
- **What happens if this is wrong**: a wrong sum in a signed protocol, or a leak of co-owners' personal data.
- Required parts of a layout keep the vote table, the decision and the signatures in every protocol. A legal review: N/A - not recorded at the time.

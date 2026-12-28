---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: L
stage: "01"
retrospective: true
sources: [PR #105, PR #108, PR #111, task-lead log]
value_score:
  rice: N/A
  state: proposed
feasibility_state: proposed
---

# Idea Brief — decision-text

> Written after the feature shipped, from PR #105, #108 and #111, their code, the task-lead log and [board-protocol](../board-protocol/PRD.md) (US-17, [T48](../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md), [ADR-0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md)). No discovery interview was held for this feature; what is not recorded is marked N/A.

## 1. Raw idea
From the owner's task prompt («задача D») of 2026-12-27:

> На пункті протоколу модель пропонує текст рішення з документів цього пункту й «Вашого опису». Модель не пише сум. […] Це лише пропозиція: у протокол вона потрапляє після дії людини.
## 2. Problem
A член правління writes every agenda item by hand from an estimate, an invoice, a contract or an act. ADR-0023 records what the owner's 33 earlier protocols show: each item has three texts; a sum is often on no document (a balance, a sum of documents, the building's share); who pays, from which money and why is in no document. Time per item and error frequency: N/A - not recorded at the time.
## 3. Users
- член правління, often the головуючий: prepares the item, takes or rejects the proposal.
- ревізор: reads the texts and templates, asks for nothing.
## 4. Why now
Task D of the first release: the protocol page, the document cards and the reading of a document had just shipped (PR #95, #97, #99), so there were values to refer to.
## 5. Out of scope
- The number, the PDF, the vote table and sums in words: [protocol-pdf](../protocol-pdf/PRD.md).
- Reading a file into a card: [document-reading](../document-reading/PRD.md). The page, the values and «Перед PDF»: [protocol-page](../protocol-page/PRD.md).
- A chat, a list of earlier proposals, proposing for a whole protocol, building a computed sum by hand.
- Contacts, bank accounts and the fund as data for the model: their words live in a template.

## 6. Status quo and alternatives
### Status quo
The item is written by hand; values are inserted from cards, a missing sum is typed. Cost in time: N/A - not recorded at the time.
### Alternatives
N/A - not recorded at the time (no product research was made).

## 7. Strategic approaches
Taken from «Considered options» of ADR-0023. For whom, outcome metric and effort signal: N/A - not recorded at the time.
### Approach A — Words by the model, values by references
- **Thesis**: the model answers with its own words and references to card values; spilno puts in and computes the values.
- **AI boundary**: the model writes wording and picks references; sums, percents and the opening of the report are made by spilno.
- **Key trade-off**: the text is checked by form, not by meaning; a wrong document for a sum is visible only to a person.
- **Recommended?** ●
### Approach B — Ready text, checked afterwards
- **Thesis**: the model writes finished text; its numbers are searched and compared with the cards.
- **Key trade-off**: a wrong digit has to be recognised, while in A it has nowhere to appear unnoticed.
- **Recommended?** ◯
### Approach C — Fixed templates with blanks, no model
- **Key trade-off**: does not cover the variety of the real protocols.
- **Recommended?** ◯

## 8. Multi-perspective feedback
N/A - not recorded at the time (the reviews that exist are of the code, see the tasks).

## 9. Trade-offs and edge cases
### Trade-offs per approach
See §7; the consequences are in ADR-0023 «Consequences».
### Edge cases
- No document, only «Ваш опис»; more than 10 files or 40 MB.
- Two documents with different sums; a sum that counts a document's money twice.
- A document unlinked, a card changed, the item deleted while the model writes.
- A template deleted between a proposal and its refinement.
- Orders to the model in a file, a card, a comment or a template.
## 10. Risks
- A number reaches a signed record without a source → every number typed as text is listed before the text can be taken.
- Personal data in whole files goes to Google → the (i) beside the button says so and advises against such files.
- Another building's share replaces the right one → a refinement keeps the template, or none.
## 11. RICE — Claude proposed
N/A - not recorded at the time. **State**: proposed
## 12. Feasibility — Claude proposed
No feasibility score was made. The task was judged READY on 2026-12-27 with a plan of five waves (task-lead log, `decision-text/plan.md`); the adjacent module existed: the Gemini client of document reading. **State**: proposed
## 13. Recommendation
**Selected: Approach A** (ADR-0023). It keeps the rule «the model never decides a sum» by its shape (§16) and leaves a person's press between a proposal and the protocol (§7). It ran in the request, not in a job, because one person waits for one answer. Citations of §8, §11 and §12: N/A, those sections have no evidence.
The owner tried the page with the fake model and accepted it without remarks (task-lead log, `decision-text/user-review.md`); the default model changed to `gemini-3.8-flash` after a hand run, with the owner's agreement.
**Locked-in pointer**: a proposal is stored apart from the wording; the wording changes only by a person's action.

## 14. Parked & rejected approaches
| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | Ready text searched afterwards | rejected | a wrong digit must be recognised | N/A |
| 2 | Fixed templates with blanks | rejected | does not cover the real protocols | N/A |
| 3 | A job in a worker | rejected | one person waits for one answer | N/A |
| 4 | A conversation with an assistant (parent US-12) | rejected | a person would have to find which message holds the text | N/A |
| 5 | Sending only card fields and «Ваш опис» (recommended in the prompt) | rejected | product owner, 2026-12-27: the files of the item go to Google | N/A |
| 6 | On a refinement, take a lost value from the earlier proposal after the same words | dropped | only the weaker model lost it (task-lead log, `decision-text-fixes/plan.md`, wave 3) | N/A |
| 7 | A list of typed pieces as the answer format | replaced in PR #111 | value pieces came without document and field in 2 of 10 answers | N/A |
## 15. Open questions
Moved to [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth
| Value in the document | Source | Written by | Who may change it |
|---|---|---|---|
| sum, number, date, counterparty, ЄДРПОУ | картка документа, newest version | data | член правління, on the card |
| computed sum | card sums, added or subtracted | spilno | nobody; follows the cards |
| share of the building and its percent | areas of the шаблон рішення, copied into the text | spilno | nobody in a saved text |
| meeting date, головуючий | the meeting | data | член правління, on the protocol |
| number and date of the basis document | its card, copied as text | data | член правління, in the text |
| connecting wording, name of the item | documents, «Ваш опис», template | AI | член правління |

## 17. Repo reference
- **Bounded context**: `governance` (existing)
- **Adjacent modules**: `services/core/internal/governance/adapters/gemini`, `apps/web/src/features/governance/protocols`
- **Sentinel error seeds**: `governance.proposal_in_progress`, `governance.proposal_outdated`, `governance.proposal_input_invalid`, `governance.template_conflict`, `governance.template_limit_reached`
## 18. Legal and competence check
- **Who decides**: the board, on paper; a proposal decides nothing.
- **Charter limits**: not checked here; charter checks are Stage 2 of board-protocol.
- **Meeting decisions that apply**: the basis document of a template may be one (for the частка будинку).
- **What happens if this is wrong**: a protocol with a wrong text or document; hence the remarks and «Обов’язково перечитайте текст».

## DoD self-check
All 18 sections are present; no AI row of §16 holds a number. Not met, because this is a retrospective: `status: Confirmed`, confirmed RICE and Feasibility, §13 citing §8, §11 and §12.

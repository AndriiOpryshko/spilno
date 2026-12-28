---
status: Draft
skill: ao-discovery
retrospective: true
sources: ["PR #106", "PR #107", "docs/adr/0009", "association-onboarding US-11", "task-lead logs association-requisites, required-marks"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
stage: "01"
depth: easy
value_score:
  rice: "N/A"
  state: proposed
feasibility_state: proposed
---

# Idea Brief — association-requisites

> Written after the feature shipped, from PR #106 and #107, their code and [association-onboarding](../association-onboarding/PRD.md) (US-11). No discovery interview was run; the owner's words come from the prompt and the task-lead log.

## 1. Raw idea

The owner's words on 2026-12-27, from the prompt for the installation setup:

> щодо банку в нас наприклад фонд, який діє за договорм з управляючєю компанією. я б хотів додати цей догововір та інфу по фонду такожю рахунок банку окремо в нас теж є

The same answer asked for the phone and mail of the ОСББ, its IBAN and bank. After the first trial (task-lead log, answers.md):

> може налаштування розбити на таби по категоріям а не все в одному? воно ж опціонально? не всі осбб працюють з управляйкою (я б мав якісь флаг), не у всіх управляйка фондом керує (теж флаг)

> що рекваред має бути помічено зірочкою якщо є таке

## 2. Problem

An association that serves itself had no place in spilno for its phone, mail and bank account, nor for the fund its general meeting set up, the company that manages the building and the agreement with it. Board decisions cite all of these ([ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)). Time spent and mistakes made without it: N/A - not recorded at the time.

## 3. Users

- Член правління and the адміністратор of the installation: enter and correct the values.
- Ревізор: reads them.
- How often: N/A - not recorded at the time.

## 4. Why now

The second part of the setup of a self-hosted installation, right after the first run in the browser ([self-hosted-setup](../self-hosted-setup/PRD.md)). The printed protocol was to use the values next.

## 5. Out of scope

The owner approved a split into three PRs: first run, this feature, the move of the files (task-lead log, answers.md).

- Opening the association and editing its name, code and address: [self-hosted-setup](../self-hosted-setup/PRD.md).
- Moving the files to another Drive account.
- Printing the values in a protocol, and the fund's wording in decisions.
- A screen for the contracts of finance.

## 6. Status quo and alternatives

### Status quo
No field for these values existed in spilno. How the board kept them elsewhere: N/A - not recorded at the time.

### Alternatives
N/A - no competitor research was recorded.

## 7. Strategic approaches

N/A - three approaches were not compared at the time. The options for where the data lives are in [ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md), «Considered alternatives».

## 8. Multi-perspective feedback

N/A - no feedback on the idea from other roles was recorded. The owner tried two running versions (§13); reviewers read the code, not the idea ([_epic](./tasks/_epic.md)).

## 9. Trade-offs and edge cases

- Not every association has a managing company, and not every company manages the fund: two saved flags say which case it is.
- An empty company cannot be told from «no company»: hence flags, not a guess from empty fields.
- A linked document could be deleted under the fund: it is refused.
- Two people save at once: the last save wins, and the fee still has one record.
- The fee without a date, or a date without a fee: refused, they come together.

## 10. Risks

- A wrong account number stays unnoticed; the check number of the IBAN catches typing errors only.
- The rule for an IBAN is written twice and may drift (ADR 0009).

## 11. RICE — Claude proposed

N/A - not recorded at the time. State: proposed.

## 12. Feasibility — Claude proposed

Shown by the merge of PR #106 and #107; no estimate was recorded before the work. State: proposed.

## 13. Recommendation

The owner's decisions (task-lead log, answers.md and user-review.md, 2026-12-27):

- One fund, not a legal entity; its money belongs to the співвласники. Exactly two accounts: the fund's and the association's own.
- The contract is kept twice in kind: the file in the library and the record in finance, whose amount gets a period.
- The first trial ended with «ок, все гуд», then the tabs, the two flags and the asterisks were asked for.

What was built: the association's own requisites and the fund are two separate records; the monthly service fee is stored once, as a contract of finance; the agreement's files stay in the document library and are only linked.

## 14. Parked & rejected approaches

Rejected ones with reasons: [ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md), «Considered alternatives». Parked by the owner: a mark on a tab with unsaved changes, as a separate small PR (task-lead log, required-marks/user-review.md).

## 15. Open questions

See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth

| Value | Source | Written by | Who may change it |
|---|---|---|---|
| Phone, mail, IBAN and bank of the ОСББ | typed in «Налаштування» | person | член правління, адміністратор |
| The fund's name, account, contribution | typed in «Налаштування» | person | the same |
| Name and ЄДРПОУ of the company | typed in «Налаштування» | person | the same |
| Monthly service fee and the addendum's date | the one contract of finance the form keeps | person | the same, through the fund form only |
| Contract and addendum files | the document library | upload | replaced by picking another document |

No value is written by AI.

## 17. Repo reference

- **Bounded contexts**: `identity` (requisites), `finance` (fund, contract), `governance` (documents).
- **Adjacent modules**: `services/core/internal/finance`, `services/core/internal/identity`, `apps/web/src/features/finance`.
- **Sentinel error seeds**: `identity.application_invalid`, `governance.document_in_use`.

## 18. Legal and competence check

- **Who decides**: the general meeting set the fund up ([CONTEXT](../association-onboarding/CONTEXT.md), «фонд»); the board only records it here. The company pays from the fund after the board's written approval; its monthly fee needs none (task-lead log, answers.md).
- **Meeting decisions that apply**: the general meeting's decision on the fund, seen by the owner; its text is not kept in the repo.
- **Charter limits**: N/A - not recorded at the time.
- **What happens if this is wrong**: decisions and printed protocols cite a wrong account or company.

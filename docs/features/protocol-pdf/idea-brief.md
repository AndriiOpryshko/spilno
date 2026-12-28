---
status: Draft
skill: ao-discovery
retrospective: true
sources: ["PR #109", "board-protocol ADR-0024", "board-protocol T49", "the owner's prompt of 2026-12-27 (not in the repo)", "task-lead log, plan-2.md, user-review.md, review.md"]
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: L
stage: "01"
ticket: "https://github.com/AndriiOpryshko/spilno/pull/109"
value_score: {rice: "N/A", state: proposed}
feasibility_state: proposed
---

# Idea Brief — protocol-pdf

> Written after the feature shipped, from PR #109, its code and [ADR-0024](../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md), [T49](../board-protocol/tasks/T49-protocol-number-pdf-and-vote.md) of board-protocol.

## 1. Raw idea
The owner, 2026-12-27, before the work started (prompt, not in the repo):

> Має бути не пдф, а має бути гугл док, я потім з нього можу що завгодно зробити. нехай буде і превью і посилання на сам док

The same day they chose a PDF instead (ADR-0024, Context). What shipped follows their words after the first build, 2026-12-28 (task-lead log, user-review.md):

> одна дата, але ми можемо її редагувати. думаю нам треба дві пдф. якщо ми ще не голосували - це приглад і один коли вже проголосували з номерами.

> так, вірно, як голосування відбулось - ми закріпляємо номер.

## 2. Problem
The protocol page ended with an inactive «Підготувати PDF» (PR #109, Why): a finished protocol could not be voted on in
spilno, numbered or printed. Time and error figures: N/A - not recorded at the time.

## 3. Users
- член правління: makes the PDF, votes, finishes the vote, corrects the number or the date, signs on paper.
- ревізор, and the адміністратор who is not on the board: read the PDFs and the votes.
- How often: N/A - not recorded at the time.

## 4. Why now
Task E in the order of the first release, right after the item texts ([epic](../board-protocol/tasks/_epic.md)).

## 5. Out of scope
- The signed scan and locking, withdrawal, the registry; notices, a deadline or an automatic result of the vote.
- A Google Doc, a changeable layout, printing the vote's result.

## 6. Status quo and alternatives
### Status quo
Protocols were numbered outside spilno, on paper; spilno does not know those numbers (parent AC-101).
### Alternatives
N/A - no product research was recorded. The options compared are in §7.

## 7. Strategic approaches
The three options of ADR-0024.
### Approach A — PDF laid out by spilno
- **Thesis**: the file voted on and signed holds exactly the text and sums spilno holds.
- **Key trade-off**: the layout changes only with a release. **AI boundary**: the file is rendered from data; the model may only ask for a sum in words. **Recommended?** ●
### Approach B — Google Doc
- **Key trade-off**: a Doc can be edited past spilno, so somebody must compare it; stray copies; the look cannot be tested. **Recommended?** ◯
### Approach C — separate renderer
- **Key trade-off**: one more program or container to run. **Recommended?** ◯
- For whom, outcome metric and effort signal per approach: N/A - not recorded at the time.

## 8. Multi-perspective feedback
N/A - not recorded at the time. The code reviews of the PR are summed up in [_epic.md](./tasks/_epic.md#reviews).

## 9. Trade-offs and edge cases
### Edge cases
- The storage fails, the page is closed or the button is pressed twice while the file is made; a document card, the requisites or the board change between the layout and the record.
- Two votes finish at the same moment; a number is already held by another protocol.
- The date turns out wrong after the vote, and the board on the new date is another one; numbers do not follow the meeting dates; the list changes before it is accepted.

## 10. Risks
- A released number may stand on two PDFs: a void one and the current one of another protocol (ADR-0024, Negative).
- A copy already printed may be signed although it became void; the screens only warn.

## 11. RICE — Claude proposed
N/A - not recorded at the time; no inputs are invented here.

## 12. Feasibility — Claude proposed
- [☑] **Tech**: tried on 2026-12-27 with invented text before the decision (ADR-0024, Decision outcome).
- **Skills**, **Time**: N/A - not recorded at the time.
- **State**: proposed

## 13. Recommendation
**Selected: Approach A.** A PDF is not easily changed, so spilno and the paper cannot drift apart, and the layout can be
checked without Google. There are two PDFs: a проєкт for the vote and a numbered one after it.
**Locked-in pointer**: a vote always runs on a stored file; every numbered file is made by one all-or-nothing path.

## 14. Parked & rejected approaches
| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | Google Doc | rejected | can be edited past spilno; stray documents | N/A - not recorded |
| 2 | Separate renderer | rejected | adds a program or a container | N/A - not recorded |
| 3 | Number at creation of a чернетка | rejected 2026-12-28 | built first; the owner fixes the number when the vote took place | - |
| 4 | Refuse a new date after the vote | rejected 2026-12-28 | proposed as the safe variant; the owner: «це можна по ідеї міняти якщо дуже треба» | - |

## 15. Open questions
In [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth
| Value in the document | Source | Written by | Who may change it |
|---|---|---|---|
| Protocol number | the protocol | spilno, when the vote is finished | член правління, in готовий до підпису |
| Meeting date | the meeting | член правління | член правління, in чернетка or готовий до підпису |
| Texts, sums, board, головуючий, requisites | the content kept when the vote opened | data | nobody; a return to чернетка starts over |
| Sum in words | the same sum | data | nobody |
| Present, votes, result, signatures | the signed paper | people, by hand | - |

## 17. Repo reference
- **Bounded context**: `governance` (existing); `identity` gives the requisites.
- **Adjacent modules**: `services/core/internal/governance/adapters/gdrive`, `apps/web/src/features/governance/protocols`.
- **Sentinel error seeds**: [CONTEXT.md](./CONTEXT.md#sentinel-errors).

## 18. Legal and competence check
- **Who decides**: the board at its meeting; the vote in spilno is an internal poll and says so (parent AC-41).
- **Charter limits**: quorum and majority are not checked here.
- **What happens if this is wrong**: N/A - not recorded at the time.

**Related:** [CONTEXT.md](./CONTEXT.md) · [PRD.md](./PRD.md) · parent [board-protocol](../board-protocol/PRD.md)

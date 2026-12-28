---
status: Draft
skill: ao-discovery
retrospective: true
sources: ["PR #99", "PR #105", "PR #108", "PR #111", "PR #112", "task-lead log"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
stage: "01"
depth: easy
ticket: ""
value_score:
  rice: N/A
  state: proposed
feasibility_state: proposed
---

# Idea Brief — document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

No discovery interview was run. The feature is task C of the order in [board-protocol _epic](../board-protocol/tasks/_epic.md).

## 1. Raw idea

The owner's prompt for task C, 2026-12-27:

> Модель заповнює картку: тип, номер, дата, контрагент, предмет, строк, суми […]. Чого немає в документі, лишається
> порожнім, а не вигадується. «Ваш опис» пише людина. Модель нічого не підтверджує.

The owner after the first trial, the same day (task-lead log, user-review.md; the file's name is left out):

> я знайшов кейс, коли один файл то 2 різних документа […]. треба тоді у формі два одразу заповнити мабуть та
> засплітати документ.

And after trying the split:

> коли я роблю спліт я хочу в одному вікні підтвердити оби два документа. потім працюємо з кожним як з окремим

## 2. Problem

Typing the картка документа by hand is the slow part of making a protocol
([T47](../board-protocol/tasks/T47-gemini-reads-a-document.md) «Why»). A decision text reads the card live, and number,
date and counterparty have no confirmation, so a wrong value written straight into the card could reach a PDF unnoticed
([ADR-0021](../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md)).
Time per card and error rate: N/A - not recorded at the time.

## 3. Users

The член правління who uploads an estimate, invoice, contract or act and needs its card. The ревізор reads the result
and can neither ask for a reading nor split a file.

## 4. Why now

Cards ([document-library](../document-library/PRD.md)) and values bound to them in the text (ADR-0020) had shipped; this
was the next task in the order. The split joined the same PR because the owner met such a file in the first trial.

## 5. Out of scope

- Reading right after an upload, several files at once, reading in the background.
- Computing or correcting a printed sum; currencies other than UAH; filling «Ваш опис».
- Proposing the texts of an item: [decision-text](../decision-text/PRD.md).
- The library, the card itself and its confirmation: [document-library](../document-library/PRD.md).

## 6. Status quo and alternatives

### Status quo
A person typed every field of the card beside the open document.

### Alternatives
N/A - no market research recorded at the time.

## 7. Strategic approaches

Three product approaches were not written down. The options considered are technical: ADR-0021 (in the request or by a
worker; a reading of its own or straight into the card) and
[ADR-0022](../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md) (cut the PDF, several cards on one
document, or several documents over one file).

## 8. Multi-perspective feedback

N/A - not recorded before the work. Eight reviewers read the finished diff ([review](../board-protocol/_review/review-2026-12-27-t47.md)).

## 9. Trade-offs and edge cases

- Trade-off (ADR-0021): the person waits, at most a minute; one «Зберегти» accepts all fields, so a careless save still
  accepts a wrong number, date or counterparty.
- Several possible totals, another currency or unclear digits: no sums, with the reason.
- The document is edited, replaced or deleted while it is read; the page is closed.
- One file holds several documents, or two documents share a sheet.
- The text of a document gives orders to the model.
- A damaged, locked or hostile PDF.

## 10. Risks

- **A confidently wrong sum**, named by the owner as the worst error. The model confirms nothing, but its accuracy was not
  measured (ADR-0021, «Model comparison»).
- **Personal data in a file sent to Google**: on a press only, and spilno cannot verify that the key is a paid one.

## 11. RICE — Claude proposed

N/A - not recorded at the time; no inputs exist to compute it from.

## 12. Feasibility — Claude proposed

N/A - not recorded before the work. The feature shipped in PR #99 on 2026-12-27.

## 13. Recommendation

**Shipped:** read in the request, keep the answer as a proposal, let a person save it (ADR-0021); cut a file with several
documents by pages, delete the original, and show all new cards in one window (ADR-0022). The owner chose the last three
in person and accepted the result after trying it: «чудово, воно» (task-lead log, user-review.md, on bdf71c4).

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | A River job in a worker with polling | parked | a process, tables and polling for no visible gain while one person waits seconds | work nobody waits for |
| 2 | Values straight into a card revision | rejected | every reader of a card would need to know which values are unchecked | none recorded |
| 3 | Several cards on one document | rejected | every reader and every link would have to say which card | none recorded |
| 4 | Several documents over one stored file | rejected | download, preview and deletion would all need page ranges | none recorded |
| 5 | A joint operation that saves and confirms all cards | rejected | a second way to save a card | none recorded |

## 15. Open questions

See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth

| Value in the card | Source | Written by | Who may change it |
|---|---|---|---|
| Type, number, date, counterparty, subject, term | the document | AI proposes, a person saves | член правління |
| Без ПДВ, ПДВ, Сума до сплати | the document, as printed | AI proposes, a person saves, then confirms | член правління |
| «Ваш опис» | the person | the person | член правління |
| Page borders of a split | the file | AI proposes, a person checks | член правління |

## 17. Repo reference

- **Bounded context**: `governance`
- **Adjacent modules**: `services/core/internal/governance/app/documents.go`, `apps/web/src/features/governance/documents/`
- **Sentinel error seeds**: [CONTEXT.md](./CONTEXT.md#sentinel-errors)

## 18. Legal and competence check

- **Who decides**: the board; the model decides, saves and confirms nothing.
- **Charter limits**, **meeting decisions that apply**: N/A - none recorded for this feature.
- **What happens if this is wrong**: a wrong value a person accepted can reach a protocol; an unconfirmed sum cannot reach a
  PDF (parent AC-60).

## Related
[PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [privacy](../../privacy.md) · parent [board-protocol](../board-protocol/PRD.md)

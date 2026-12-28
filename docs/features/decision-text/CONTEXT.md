---
status: Living
updated_at: "2026-12-28"
retrospective: true
sources: [PR #105, PR #108, PR #111, task-lead log]
---

# Domain Context — decision-text

> Written after the feature shipped, from PR #105, #108 and #111, their code, the task-lead log and [board-protocol CONTEXT](../board-protocol/CONTEXT.md).

## Glossary

Defined in [board-protocol CONTEXT](../board-protocol/CONTEXT.md) and used here unchanged: помічник протоколу, шаблон рішення, пункт протоколу, документ ОСББ, картка документа, частка будинку, головуючий, член правління, ревізійна комісія (ревізор), адміністратор, чернетка, перед PDF.

- документ-підстава — the документ ОСББ that the two areas of a шаблон рішення come from; its number and date may stand in a text, its file is never sent. NOT a document of the item.
- зауваження — one line beside a пропозиція about a fact typed as plain text (from the person's words, from the template, or from nowhere) or about a reference that was thrown out. NOT попередження (a notice about a charter clause); NOT a refusal.
- обчислена сума — sums of cards added or subtracted, and optionally the building's share of the result, computed by spilno from the current cards each time it is shown. NOT a number written by the model; NOT a stored amount.
- питання пропозиції — one future пункт протоколу inside a пропозиція, with its documents, name and three texts. NOT уточнення.
- пропозиція — what the помічник протоколу answered for one пункт, checked and kept beside the person's text until it is taken, rejected or overtaken by a saved wording. NOT the text of the protocol.
- розгляд, запропонував, вирішили — the three texts of a пункт: what was reported and why, what was proposed, what was decided. Only an empty «Вирішили» blocks the PDF.
- уточнення — one of up to three short questions of the model about what no document, comment or template says; answering is optional. NOT a conversation.

## Invariants

- A пропозиція can never change a wording, a card or the revision of a protocol; only a person's action does.
- A sum in a proposed text always comes from a card or from arithmetic over cards that spilno did.
- A reference the пункт cannot fill always becomes «___» with a зауваження; it is never guessed.
- A number, date, company name or «без ПДВ» typed as plain text by the model must always be shown to the person as a зауваження when the search finds it; the search goes by form and does not know names of people.
- A model's computed sum can never count one document's money twice.
- A share is always computed from the two areas and rounded once; the printed percent is never used to compute.
- A later change of a шаблон рішення can never change a saved text.
- At most one пропозиція of a пункт is being made at a time.
- Taking several питання пропозиції always succeeds whole or changes nothing.
- Nothing is ever sent to the model without a person's press.
- A person's tax number (ten digits) can never be kept as the ЄДРПОУ of a counterparty.

## Sentinel errors

- governance.proposal_in_progress
- governance.proposal_outdated
- governance.proposal_input_invalid
- governance.template_conflict
- governance.template_limit_reached

Used here and owned by neighbouring features: see [PRD §5.1](./PRD.md#51-error-catalogue).

## Org-filter invariant

`decision_templates` and `decision_proposals` carry `association_id`; every query filters by it explicitly and runs under forced row-level security ([board-protocol ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md)). An id of another association answers as a missing one (not found); a template of another association is a broken field `/template_id`, a foreign basis document `/basis_document_id`.

## Out of scope

Reading a file into a card, the protocol page itself, the PDF and sums in words: [document-reading](../document-reading/PRD.md), [protocol-page](../protocol-page/PRD.md), [protocol-pdf](../protocol-pdf/PRD.md).

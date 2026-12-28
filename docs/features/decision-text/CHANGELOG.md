# Changelog — decision-text

> Written after the feature shipped, from PR #105, #108, #111 and the documents of this folder.

## decision-text — Gemini proposes the texts of an agenda item

**PRs:** #105, #108, #111. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** for a питання Gemini proposes «Розгляд», «Запропонував» and «Вирішили» from its documents, a short description and a шаблон рішення. The model names which value belongs where; spilno inserts and computes every sum and lists each fact the model typed itself. A person takes, changes or rejects the proposal.

**Why:** who pays, from which money and why stands in no document, and a wrong sum in a protocol has consequences ([ADR-0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `PUT /governance/associations/{association_id}/documents/{document_id}/card` (`saveDocumentCard`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/proposals` (`proposeAgendaItemTexts`)
- `DELETE /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/proposals/{proposal_id}` (`rejectItemProposal`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/proposals/{proposal_id}/apply` (`applyItemProposal`)
- `GET /governance/associations/{association_id}/decision-templates` (`listDecisionTemplates`)
- `POST /governance/associations/{association_id}/decision-templates` (`createDecisionTemplate`)
- `PUT /governance/associations/{association_id}/decision-templates/{template_id}` (`saveDecisionTemplate`)
- `DELETE /governance/associations/{association_id}/decision-templates/{template_id}` (`deleteDecisionTemplate`)
- `PUT /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/wording` (`saveAgendaItemWording`)

**Operational notes:**

- Migrations: `00067`-`00071`, applied at start. Rollback drops the templates, the proposals, the texts «Розгляд» and «Запропонував» and the counterparty codes.
- Config: the same `GEMINI_API_KEY` and `GEMINI_MODEL` as [document-reading](../document-reading/CHANGELOG.md). The files of the питання go to Google.

**Acceptance criteria:** 23, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

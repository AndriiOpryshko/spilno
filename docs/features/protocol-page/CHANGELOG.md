# Changelog — protocol-page

> Written after the feature shipped, from PR #97 and the documents of this folder.

## protocol-page — a protocol is made on one page

**PRs:** #97. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** a protocol starts from a date. On one page a person adds питання, links documents, writes the texts and inserts sums from document cards. A value in a text is read from its card, never copied, and «Перед PDF» names everything still missing.

**Why:** a person first had to make a справа, and the sums of a decision were copies that nothing kept in step with the documents ([ADR-0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `DELETE /governance/associations/{association_id}/documents/{document_id}` (`deleteDocument`)
- `POST /governance/associations/{association_id}/documents/{document_id}/card/confirmations` (`confirmDocumentAmount`)
- `POST /governance/associations/{association_id}/protocols` (`createProtocol`)
- `GET /governance/associations/{association_id}/protocols/{protocol_id}` (`getProtocol`)
- `PUT /governance/associations/{association_id}/protocols/{protocol_id}/meeting` (`updateProtocolMeeting`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items` (`addAgendaItem`)
- `DELETE /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}` (`deleteAgendaItem`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/documents` (`linkAgendaItemDocuments`)
- `DELETE /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/documents/{item_document_id}` (`unlinkAgendaItemDocument`)
- `PUT /governance/associations/{association_id}/protocols/{protocol_id}/agenda-items/{agenda_item_id}/wording` (`saveAgendaItemWording`)

**Operational notes:**

- Migrations: `00056`-`00058`, applied at start; `00057` links the documents of existing drafts to their питання.
- Rollback: `00056` and `00058` drop those links and the descriptions of питання.
- «Справи» left the menu; their data stays.

**Acceptance criteria:** 20, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

# Changelog — document-library

> Written after the feature shipped, from PR #95; deletion and one confirmation in #97 and the documents of this folder.

## document-library — the association's documents live in one library

**PRs:** #95; deletion and one confirmation in #97. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** «Документи» keeps every file of the association once, with its versions, a preview and a картка: type, number, date, counterparty, subject, term and sums. A person confirms the sums; it is recorded who and when. A document that nothing rests on can be deleted, its files go to the Drive trash.

**Why:** one кошторис serves several protocols, while a справа tied it to one ([ADR-0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /governance/associations/{association_id}/documents` (`listDocuments`)
- `POST /governance/associations/{association_id}/documents` (`uploadDocument`)
- `GET /governance/associations/{association_id}/documents/{document_id}` (`getDocument`)
- `DELETE /governance/associations/{association_id}/documents/{document_id}` (`deleteDocument`)
- `PUT /governance/associations/{association_id}/documents/{document_id}/card` (`saveDocumentCard`)
- `POST /governance/associations/{association_id}/documents/{document_id}/card/confirmations` (`confirmDocumentAmount`)

**Operational notes:**

- Migrations: `00053`-`00055`, applied at start. Documents of existing справи appear in the library, nothing is copied.
- Rollback: `goose down` of `00053` fails while a document without a справа exists, on purpose; `00054` drops all cards.

**Acceptance criteria:** 20, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

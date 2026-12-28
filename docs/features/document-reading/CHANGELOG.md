# Changelog — document-reading

> Written after the feature shipped, from PR #99; fixes in #108, #111 and the documents of this folder.

## document-reading — Gemini fills the card of a document

**PRs:** #99; fixes in #108, #111. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** on a person's press Gemini reads one file and proposes the values of its card; only «Зберегти» writes them and the sums still wait for «Підтвердити». A PDF that holds several documents is split by pages after a person checks the borders. Reading accuracy on real documents was **not measured**.

**Why:** typing a card was the slow part ([ADR-0021](../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0022](../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /governance/associations/{association_id}/documents/{document_id}` (`getDocument`)
- `PUT /governance/associations/{association_id}/documents/{document_id}/card` (`saveDocumentCard`)
- `POST /governance/associations/{association_id}/documents/{document_id}/readings` (`readDocument`)
- `POST /governance/associations/{association_id}/documents/{document_id}/split` (`splitDocument`)

**Operational notes:**

- Migrations: `00059`-`00062`, applied at start. Rollback drops the stored readings; saved cards stay.
- Config: `GEMINI_API_KEY`, optional; without it the function is off. `GEMINI_MODEL`, optional, default `gemini-3.8-flash`. Use a key of a paid project ([self-hosting](../../self-hosting.md)).
- The file leaves the server for Google ([privacy](../../privacy.md)). 100 requests in 24 hours, shared with the texts of питання.

**Acceptance criteria:** 19, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

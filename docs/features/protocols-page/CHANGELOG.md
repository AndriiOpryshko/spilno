# Changelog — protocols-page

> Written after the feature shipped, from PR #110 and the documents of this folder.

## protocols-page — one page for all protocols

**PRs:** #110. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** «Протоколи» holds the tabs «Усі» and «Підписані рішення», one search and a filter by status. Old addresses of the реєстр still work.

**Why:** there were two entries for protocols and the search was only in one of them.

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /governance/associations/{association_id}/protocols` (`listProtocols`)
- `GET /governance/associations/{association_id}/protocols/{protocol_id}` (`getProtocol`)
- `GET /governance/associations/{association_id}/registry/decisions` (`searchRegistry`)

**Operational notes:**

- Migrations and settings: none.
- «Підписані рішення» stays empty until the signed copy can be uploaded.

**Acceptance criteria:** 12, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

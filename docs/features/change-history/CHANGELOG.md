# Changelog — change-history

> Written after the feature shipped, from PR #112 and the documents of this folder.

## change-history — who changed what, for three years

**PRs:** #112. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** the tab «Історія» shows the board, the адміністратор and the ревізор who changed which value and when, with the old and the new value: data of the ОСББ, requisites, fund, storage, roster, settings, templates and documents, also deleted ones.

**Why:** every save replaced what was there, so nobody could say what an account number was before ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /governance/associations/{association_id}/history` (`listChangeHistory`)

**Operational notes:**

- Migration: `00073`, applied at start. Rollback drops the records.
- For most values the history starts with the update; the roster, protocol settings and cards are shown from what was already kept.
- Records older than 3 years are not shown; they are deleted at the next recorded change or start. What is kept: [privacy](../../privacy.md#history-of-changes).

**Acceptance criteria:** 14, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

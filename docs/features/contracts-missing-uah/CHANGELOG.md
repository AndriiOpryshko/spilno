# Changelog — contracts-missing-uah

> Written after the feature shipped, from PR #71 and the documents of this folder.

## contracts-missing-uah — contracts still without a hryvnia equivalent

**PRs:** #71. **Release:** 0.4.0.

**What:** the list of contracts takes `uah_equivalent=missing` and answers only contracts in EUR or USD that have no гривневий еквівалент yet.

**Why:** a contract is saved even when the NBU rate cannot be read, and nothing listed the ones left without it (issue #70).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /finance/associations/{association_id}/contracts` (`listContracts`)

**Operational notes:**

- Migrations and settings: none.
- API only, no screen uses it.

**Acceptance criteria:** 5, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

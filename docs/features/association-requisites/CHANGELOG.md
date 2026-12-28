# Changelog — association-requisites

> Written after the feature shipped, from PR #106; marks of required fields in #107 and the documents of this folder.

## association-requisites — contacts, bank account and fund

**PRs:** #106; marks of required fields in #107. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** «Налаштування» has tabs and keeps the phone, mail and bank account of the ОСББ, the managing company with its agreement, and the fund with its fee and service fee. Required fields are marked in the forms. A contract says whether its amount is the whole value or a month's.

**Why:** decisions of the board cite these values and spilno had nowhere to keep them ([repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `POST /finance/associations/{association_id}/contracts` (`createContract`)
- `GET /finance/associations/{association_id}/contracts` (`listContracts`)
- `GET /finance/associations/{association_id}/contracts/{id}` (`getContract`)
- `POST /finance/associations/{association_id}/contracts/{id}/uah-equivalent` (`resolveContractUahEquivalent`)
- `GET /finance/associations/{association_id}/fund` (`getAssociationFund`)
- `PUT /finance/associations/{association_id}/fund` (`updateAssociationFund`)
- `GET /identity/associations/{association_id}/requisites` (`getAssociationRequisites`)
- `PUT /identity/associations/{association_id}/requisites` (`updateAssociationRequisites`)

**Operational notes:**

- Migrations: `00064`-`00066`, applied at start, no backfill. Rollback drops the requisites, the fund and the period of a contract.
- A document linked to the fund cannot be deleted or split.

**Acceptance criteria:** 19, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

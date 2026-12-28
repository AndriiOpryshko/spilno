---
status: Draft
skill: ao-data-model
retrospective: true
sources: ["PR #106", "docs/adr/0009", "services/core/migrations/00064..00066"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
ticket: "association-onboarding T137"
contexts: [identity, finance]
---

# Data model - association-requisites

> Written after the feature shipped, from PR #106, the live migrations and the parent data models of [association-onboarding](../association-onboarding/data-model.md) and [contract-uah-equivalent](../contract-uah-equivalent/data-model.md).

The live files are the truth: [`00064`](../../../services/core/migrations/00064_create_association_requisites.sql), [`00065`](../../../services/core/migrations/00065_create_association_funds.sql), [`00066`](../../../services/core/migrations/00066_add_contracts_amount_period.sql). PR #107 changed no table.

## ER diagram

```mermaid
erDiagram
    %% identity
    associations ||..o| association_requisites : "id only"
    association_requisites {
        uuid association_id PK
        varchar phone
        varchar email
        varchar iban
        varchar bank_name
        timestamptz created_at
    }
    %% finance
    associations ||..o| association_funds : "id only"
    contracts |o--o| association_funds : "holds the fee of"
    association_funds {
        uuid association_id PK
        boolean has_managing_company
        boolean company_manages_fund
        varchar name
        varchar iban
        varchar bank_name
        bigint contribution_kopiyky
        varchar managing_company_name
        varchar managing_company_edrpou
        uuid contract_document_id
        uuid agreement_document_id
        uuid contract_id FK
        timestamptz created_at
    }
    contracts {
        uuid id PK
        bigint amount_cents
        varchar amount_period
    }
    %% governance
    case_documents |o..o{ association_funds : "id only"
```

## Context ownership

| Table | Owning context | Aggregate root | New / existing | Referenced by (id only) |
|---|---|---|---|---|
| `association_requisites` | identity | association | new | - |
| `association_funds` | finance | fund | new | - |
| `contracts` | finance | contract | existing, one column added | - |

## Entities

### `association_requisites` (identity)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `association_id` | `UUID` | PK | AC-01 | one row per association; no foreign key |
| `phone` | `VARCHAR(13)` | NULL | AC-01 | `+380XXXXXXXXX` |
| `email` | `VARCHAR(320)` | NULL | AC-01 | |
| `iban` | `VARCHAR(29)` | NULL | AC-01 | UA and 27 digits, check number verified in Go |
| `bank_name` | `VARCHAR(200)` | NULL | AC-01 | |
| `created_at` | `TIMESTAMPTZ` | NOT NULL `DEFAULT now()` | rules | |

### `association_funds` (finance)

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `association_id` | `UUID` | PK | AC-04 | one fund per association; no foreign key |
| `has_managing_company`, `company_manages_fund` | `BOOLEAN` | NOT NULL, no default | AC-07 | the query that creates the row writes `false`, `false` |
| `name`, `bank_name` | `VARCHAR(200)` | NULL | AC-04 | |
| `iban` | `VARCHAR(29)` | NULL | AC-04 | the same rule as above |
| `contribution_kopiyky` | `BIGINT` | NULL | AC-04 | kopiyky per m² a month, UAH; 1..99999999999999 in Go |
| `managing_company_name` | `VARCHAR(200)` | NULL | AC-04 | required in Go while the first flag is on |
| `managing_company_edrpou` | `VARCHAR(8)` | NULL | AC-04 | 8 digits |
| `contract_document_id`, `agreement_document_id` | `UUID` | NULL | AC-10 | versions in `case_documents` of governance; no foreign key |
| `contract_id` | `UUID` | NULL, FK → `contracts (id)` | AC-04 | the only link to the fee and its date |
| `created_at` | `TIMESTAMPTZ` | NOT NULL `DEFAULT now()` | rules | |

### `contracts` (finance) — added column

| Column | Type | Constraints | Origin | Notes |
|---|---|---|---|---|
| `amount_period` | `VARCHAR(8)` | NULL | AC-14 | `one_off` or `month`; `NULL` reads as `one_off` |

The contract of the fee: `counterparty` = the company, `amount_cents` = the fee in kopiyky a month, `currency` = `UAH`, `signed_at` = the date of the addendum, `ends_at` = `NULL`, `amount_period` = `month`.

**Mutability:** all three are updated in place; replaced values are kept outside these tables since #112 ([change-history](../change-history/PRD.md)).
**RLS:** both new tables have the policy `association_isolation` (`USING` and `WITH CHECK`), `ENABLE` and `FORCE`; the policy of `contracts` is per row and did not change.

## Indexes

| Index | Table | Columns | Kind | Query it serves |
|---|---|---|---|---|
| `idx_association_funds_contract_id` | `association_funds` | `(contract_id)` | btree | the foreign key check when a contract is deleted |

## Query -> index map

| Query (sqlc name) | Context | Flow / AC | WHERE | Served by |
|---|---|---|---|---|
| `GetRequisites`, `SaveRequisites` | identity | AC-01 | `association_id` | PK |
| `GetFund` | finance | AC-04 | `association_id`, joined to `contracts` by id | PK, PK |
| `AddFund`, `LockFund`, `SaveFund` | finance | Flow 1 | `association_id` | PK |
| `FundLinksDocument` | finance | Flow 3 | `association_id` and either document id | PK |
| `UpdateContractTerms`, `DeleteContract` | finance | Flow 1 | `id AND association_id` | PK |
| `HoldDocument` | governance | Flow 1 | `association_id AND id`, `FOR KEY SHARE` | PK |

## Error catalogue -> constraints

| Code | Kind | Backed by | Notes |
|---|---|---|---|
| `identity.application_invalid` | validation | app only | rules live in Go |
| `governance.document_in_use`, `governance.case_in_use` | conflict | app only for the fund's link | no foreign key across contexts; row locks keep it true |

## Migration plan / expand-contract map

| Order | Live file | Change | Phase | Ships in | Down | Backfill note |
|---|---|---|---|---|---|---|
| 1 | `00064_create_association_requisites.sql` | new table | - | #106 | drop table | - |
| 2 | `00065_create_association_funds.sql` | new table, index | - | #106 | drop table | - |
| 3 | `00066_add_contracts_amount_period.sql` | nullable column | expand | #106 | drop column | none: `NULL` = `one_off` |

`00065` was edited inside PR #106 when the two flags came; it was not on main yet (task-lead log, plan.md).

**Reversibility:** PRD §9. Proved both ways by `TestFundMigrationsKeepContracts`.

## Deviations from the rules

None: no `CHECK`, trigger or business default; the `BOOLEAN` columns have no default on purpose.

## Seeds

None.

## Test fixtures

- `testdb.NewTwoAssociations(t)` for scoped tests; `fundInput` in `services/core/cmd/api/requisites_fund_test.go`. The IBAN in tests is synthetic.

## Drift

- Schema vs source: none found by reading.
- Model vs spec: the upper bound of the amounts is only in Go; neither the contract nor the parent AC-38 names it (PRD §8).

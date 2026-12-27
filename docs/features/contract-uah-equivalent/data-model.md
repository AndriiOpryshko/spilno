---
status: Accepted
owner: "Andrii Opryshko"
updated_at: "2026-12-27"
feature_size: "S"
prd: "PRD.md"
sad: "sad.md"
mode: "brownfield"
stage: "07"
contexts: [finance]
---

# Data model — contract-uah-equivalent

Brownfield delta on one table owned by `finance`. Decision: [ADR-0002](./adr/0002-store-the-hryvnia-equivalent-on-the-contract-and-never-recompute-it.md).

## Entities

### `contracts` (existing) — added columns

| Column | Type | Null | Meaning | Origin |
|---|---|---|---|---|
| `uah_amount_kopiyky` | `BIGINT` | yes | the гривневий еквівалент in kopiykas | PRD AC-01, AC-02 |
| `uah_rate_micros` | `BIGINT` | yes | the офіційний курс of `signed_at`, hryvnia × 10⁶ per unit of `currency` | PRD AC-09 |

Invariant (app, not `CHECK`): both `NULL` or both set; set only when `currency` is not `UAH`; once set, never
changed. `rate_date` = `signed_at` and `source` = `NBU` are derived, not stored.

### `contracts` — `amount_period` (T137, live `00066`)

| Column | Type | Null | Meaning | Origin |
|---|---|---|---|---|
| `amount_period` | `VARCHAR(8)` | yes | `one_off` or `month`; `NULL` reads as `one_off`, so no backfill | PRD AC-12 |

For a `month` contract `uah_amount_kopiyky` is the equivalent of one month.

### `association_funds` (new, T137, live `00065`) — [repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)

| Column | Type | Null | Meaning |
|---|---|---|---|
| `association_id` | `UUID` | PK | one fund per association; RLS `association_isolation`, `FORCE` |
| `has_managing_company`, `company_manages_fund` | `BOOLEAN` | no | works with a управляюча компанія; that company manages the fund. No default: every save writes both |
| `name` | `VARCHAR(200)` | yes | the fund's name |
| `iban`, `bank_name` | `VARCHAR(29)`, `VARCHAR(200)` | yes | the fund's account |
| `contribution_kopiyky` | `BIGINT` | yes | contribution per m² a month, UAH |
| `managing_company_name`, `managing_company_edrpou` | `VARCHAR(200)`, `VARCHAR(8)` | yes | the управляюча компанія |
| `contract_document_id`, `agreement_document_id` | `UUID` | yes | versions in the governance library; no foreign key |
| `contract_id` | `UUID` | yes | FK → `contracts(id)`: the monthly service fee; the fee and its date are stored only there |
| `created_at` | `TIMESTAMPTZ` | no | `now()` |

## Indexes

`idx_association_funds_contract_id` on `association_funds (contract_id)`, for the foreign key. None for the new columns of `contracts`: no query filters or orders by them.

## Query → index map

| Query (sqlc) | Change | Index |
|---|---|---|
| `CreateContract` | inserts the two columns (may be `NULL`) | — |
| `GetContract`, `ListContracts` | `SELECT *` already returns them | existing `idx_contracts_association_created` |
| `GetFund`, `LockFund`, `SaveFund`, `FundLinksDocument` (T137) | by `association_id` | primary key |
| `UpdateContractTerms`, `DeleteContract` (T137) | only the fund's contract, by id and association | primary key |
| `SetContractUAHEquivalent` (new) | `UPDATE contracts SET ... WHERE id = $1 AND association_id = $2 AND uah_amount_kopiyky IS NULL RETURNING *` | primary key |

## Error catalogue → constraints

No database constraint backs the `finance.*` codes of PRD §5.1; all four are decided in `app`.

## Migration plan

| Order | Staged file | Phase |
|---|---|---|
| 1 | [`NNNNN_add_contracts_uah_equivalent.sql`](./migrations/NNNNN_add_contracts_uah_equivalent.sql) | expand only: nullable columns, no backfill, no contract step |
| 2 | [`NNNNN_create_association_funds.sql`](./migrations/NNNNN_create_association_funds.sql) (T137) | expand: new table |
| 3 | [`NNNNN_add_contracts_amount_period.sql`](./migrations/NNNNN_add_contracts_amount_period.sql) (T137) | expand: nullable column, no backfill |

Row-level security on `contracts` (live `00046`) is per row and needs no change.

## Deviations from the rules

None. The table predates the rules (`CHECK`s, `updated_at` trigger stay); the new columns follow them.

## Seeds / fixtures

None. Tests create contracts through the API.

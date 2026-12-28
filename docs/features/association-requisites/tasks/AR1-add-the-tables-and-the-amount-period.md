---
id: AR1
title: "Add the requisites and fund tables and the period of a contract amount"
layer: migration
ao_layer: migration
context: finance
deps: []
acs: [AC-03]
adrs: ["0009"]
errors: []
files_hint: ["services/core/migrations/00064_create_association_requisites.sql", "services/core/migrations/00065_create_association_funds.sql", "services/core/migrations/00066_add_contracts_amount_period.sql", "services/core/internal/platform/postgres/fund_migration_test.go"]
est: S
owner: "Andrii Opryshko"
status: done
commits: ["f539f36", "4c55e57"]
---

# AR1 - Add the requisites and fund tables and the period of a contract amount

## Why

The values need a home under row-level policies, and the monthly fee a contract whose amount says it is monthly. Satisfies AC-03 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `00064`: `association_requisites` (identity); `00065`: `association_funds` (finance), one row per association, index on `contract_id`.
- `00066`: nullable `contracts.amount_period`, `NULL` = `one_off`, no backfill.
- The two flag columns joined `00065` before it reached main (4c55e57).

Commits: `f539f36`, `4c55e57`.

## Definition of Done

- [x] Existing contracts survive up and down: `TestFundMigrationsKeepContracts`.
- [x] Both tables have the policy `association_isolation` with `FORCE` (the migrations).

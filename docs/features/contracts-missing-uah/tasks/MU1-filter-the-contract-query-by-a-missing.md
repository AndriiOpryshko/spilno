---
id: MU1
title: "Filter the contract query by a missing equivalent"
layer: infra
ao_layer: sqlc
context: finance
deps: []
acs: [AC-01, AC-02, AC-03]
adrs: ["contract-uah-equivalent/0002", "association-onboarding/0003"]
errors: []
files_hint: ["services/core/internal/finance/adapters/postgres/queries/finance.sql", "services/core/internal/finance/adapters/postgres/contracts.go", "services/core/internal/finance/adapters/postgres/contracts_list_test.go", "services/core/internal/finance/ports/ports.go"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71"]
---

# MU1 - Filter the contract query by a missing equivalent

> Written after the feature shipped, from PR #71. Commits: `bca8f5a`.

## Why

The repository listed every contract only. [PRD](../PRD.md) AC-01, AC-02, AC-03; [SAD](../sad.md) §6. [contract-uah-equivalent ADR-0002](../../contract-uah-equivalent/adr/0002-store-the-hryvnia-equivalent-on-the-contract-and-never-recompute-it.md), [association-onboarding ADR-0003](../../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md).

## What

`ports.ContractFilter` and one more condition in `ListContracts`, inside the same `(created_at, id)` keyset. No migration.

## Definition of Done

- [x] Only foreign-currency contracts without an equivalent; the zero filter lists all: `TestContractsListMissingUAHEquivalent`.
- [x] Pages repeat and skip nothing: `TestContractsListMissingUAHEquivalentPages`.
- [x] The query keeps `association_id = sqlc.arg(association_id)`: `queries/finance.sql`.

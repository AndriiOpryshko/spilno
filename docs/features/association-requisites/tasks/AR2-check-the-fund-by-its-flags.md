---
id: AR2
title: "Check the fund, its flags and its money in the domain"
layer: domain
ao_layer: domain
context: finance
deps: []
acs: [AC-06, AC-07, AC-08, AC-14]
adrs: ["0009"]
errors: []
files_hint: ["services/core/internal/finance/domain/fund.go", "services/core/internal/finance/domain/contract.go"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["f539f36", "1102e4e", "4c55e57"]
---

# AR2 - Check the fund, its flags and its money in the domain

## Why

Every rule of the fund is a business rule, so it lives in Go and not in the database. Satisfies AC-06, AC-07, AC-08, AC-14 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `Fund.Normalize`: trims, rewrites the IBAN, reports every broken field at once without its value.
- Values a flag rules out are refused once and dropped before other checks.
- Sums in kopiyky 1..99999999999999; `AmountPeriod` `one_off` / `month`.
- `ServiceContract`: the contract the fee amounts to.

Commits: `f539f36`, `1102e4e`, `4c55e57`.

## Definition of Done

- [x] Broken values: `TestFundNormalize`.
- [x] All combinations of the flags: `TestFundNormalizeByFlags`.

## Notes

Review: a NUL in a name answered 500 and sums had no bound; fixed in 1102e4e.

---
id: AR6
title: "Serve the fund and the amount period, wire the contexts"
layer: ports
ao_layer: http
context: finance
deps: [AR4, AR5]
acs: [AC-03, AC-04, AC-05, AC-06, AC-08, AC-10, AC-11, AC-12, AC-14]
adrs: ["0009"]
errors: [identity.board_only, identity.self_hosted_only, governance.document_in_use]
files_hint: ["services/core/api/openapi.yaml", "services/core/internal/finance/adapters/http/fund.go", "services/core/internal/finance/adapters/http/handler.go", "services/core/internal/finance/module.go", "services/core/cmd/api/main.go", "services/core/cmd/api/requisites_fund_test.go"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["f539f36", "4c55e57", "05d4aac"]
---

# AR6 - Serve the fund and the amount period, wire the contexts

## Why

The web app needs the fund as one record, and each context must reach the other without importing it. Satisfies AC-03, AC-04, AC-05, AC-06, AC-08, AC-10, AC-11, AC-12, AC-14 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `getAssociationFund`, `updateAssociationFund`; both flags are required in the input.
- `amount_period`: optional in `createContract`, always in a contract that is answered.
- `financeOf` in `cmd/api` wires both directions.

Commits: `f539f36`, `4c55e57`, `05d4aac`.

## Definition of Done

- [x] The whole life of a fund, its contract and documents: `TestAssociationFund`.
- [x] `TestContractWithoutAPeriodIsOneOff`, `TestContractAmountPeriod`.

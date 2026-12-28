---
id: MU3
title: "Take uah_equivalent=missing on listContracts and refuse any other value"
layer: ports
ao_layer: http
context: finance
deps: [MU2]
acs: [AC-01, AC-02, AC-03, AC-05]
adrs: []
errors: []
files_hint: ["services/core/api/openapi.yaml", "services/core/internal/finance/adapters/http/handler.go", "services/core/internal/finance/adapters/http/handler_test.go", "services/core/internal/finance/module_test.go", "services/core/internal/finance/list_missing_uah_test.go"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71"]
---

# MU3 - Take uah_equivalent=missing on listContracts and refuse any other value

> Written after the feature shipped, from PR #71. Commits: `631777d`, `21e84df`, `fb25840`.

## Why

The contract came first (`631777d`), the handler after the repository; a review finding then closed a fail-open. [PRD](../PRD.md) AC-01, AC-02, AC-03, AC-05; [SAD](../sad.md) §6.

## What

An optional enum parameter, its generated server and client, the mapping in the handler, and a 422 built by the handler itself for a value that passed the validator.

## Definition of Done

- [x] `TestListContractsMissingUahEquivalent` and `TestListContractsMissingUahEquivalentPages` through the router.
- [x] 422 names the parameter: `TestListContractsRejectsUnknownUahEquivalentFilter`; without the validator: `TestListContractsRefusesUnknownUahEquivalentWithoutTheValidator`.
- [x] PR #71 on `fb25840`: `mise run lint`, `mise run test` and `mise run e2e` (39) passed.

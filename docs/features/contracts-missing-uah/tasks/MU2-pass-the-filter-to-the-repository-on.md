---
id: MU2
title: "Pass the filter to the repository on every page"
layer: app
ao_layer: app
context: finance
deps: [MU1]
acs: [AC-01, AC-03]
adrs: []
errors: []
files_hint: ["services/core/internal/finance/app/contracts.go", "services/core/internal/finance/app/contracts_test.go"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71"]
---

# MU2 - Pass the filter to the repository on every page

> Written after the feature shipped, from PR #71. Commits: `21e84df`.

## Why

A filter lost on the second page would mix the lists. [PRD](../PRD.md) AC-01, AC-03; [SAD](../sad.md) §6.

## What

`ContractService.List` takes the filter and hands it on with every cursor.

## Definition of Done

- [x] `TestListPassesTheFilterToTheRepository`: first and next page.

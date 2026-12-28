---
id: PG4
title: "Filter the protocol list by status"
layer: ui
ao_layer: web
context: governance
deps: ["PG2"]
acs: ["AC-11"]
adrs: []
errors: []
files_hint: ["apps/web/src/features/governance/registry/filters.ts", "apps/web/src/features/governance/registry/registry-filters.tsx", "apps/web/src/features/governance/protocols/protocols-screen.tsx", "apps/web/src/i18n/uk.ts"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG4 - Filter the protocol list by status

> Written after the feature shipped, from PR #110 and its code. Commits: `918863b`.

## Why

The owner asked for it after the first trial (task-lead log, user-review.md; [AC-11](../PRD.md)). The `state` parameter of `listProtocols` existed without a field.

## What

- «Статус» on «Усі» only; it survives a switch of tabs and is never sent to the реєстр.
- Готовий до підпису was left out because nothing set it; PR #109 made it a real state and the filter now offers it.

## Definition of Done

- [x] `protocols.test.tsx` «sends the status on «Знайти»…», «keeps the status across a switch of tabs…», «offers every status that a protocol can have…» (the last one as changed by PR #109)

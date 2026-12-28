---
id: AR9
title: "Walk the requisites and the fund end to end"
layer: tests
ao_layer: e2e
context: finance
deps: [AR7]
acs: [AC-01, AC-04, AC-09, AC-11]
adrs: []
errors: []
files_hint: ["apps/web/e2e/self-hosted.spec.ts"]
est: S
owner: "Andrii Opryshko"
status: done
commits: ["0d7be7a", "4c55e57"]
---

# AR9 - Walk the requisites and the fund end to end

## Why

The self-hosted mode has one spec; the new tabs join it. Satisfies AC-01, AC-04, AC-09, AC-11 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- The admin fills both forms, reloads, switches the fund flag off and finds its values gone.
- The ревізор sees the fields disabled.

Commits: `0d7be7a`, `4c55e57`.

## Definition of Done

- [x] e2e passed in CI in both modes on a9edbc8 (PR #106).
- [ ] A document is linked to the fund in the browser: not covered.

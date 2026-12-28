---
id: DR10
title: "Walk reading and splitting in a browser"
layer: tests
ao_layer: e2e
context: governance
deps: [DR8, DR9]
acs: [AC-01, AC-03, AC-05, AC-06, AC-08, AC-12, AC-13, AC-17]
adrs: []
errors: []
files_hint: [apps/web/e2e/us16-read-document.spec.ts, apps/web/e2e/us16-split-document.spec.ts, apps/web/e2e/document-support.ts, .github/workflows/ci.yml]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR10 - Walk reading and splitting in a browser

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The whole way, from an upload to a confirmed sum, has to work with the fake reader and without it. Derives from [PRD §5](../PRD.md#5-acceptance-criteria).

## What

Six scenarios of reading and three of splitting, on invented files.

**Commits:** 6e9f38a, e8bef23, bdf71c4

## Definition of Done

- [x] Read, save, confirm; an unsaved reading; a refusal; reading off: `us16-read-document.spec.ts`
- [x] Split from a protocol, confirm both, go back: `us16-split-document.spec.ts`
- [x] Green in CI on db4fe8b in both modes (PR #99, Checks)

## Verification

`mise run e2e` (not run while this file was written)

---
id: PP7
title: "Take the browser specs through the page"
layer: tests
ao_layer: e2e
context: governance
deps: [PP4, PP6]
acs: [AC-01, AC-07, AC-08, AC-10, AC-11, AC-12, AC-13, AC-15, AC-16]
adrs: []
errors: []
files_hint: [apps/web/e2e/protocol-draft.spec.ts, apps/web/e2e/association-support.ts]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP7 - Take the browser specs through the page

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `9c9204e` (+264 -108 lines)

## Why

The specs went through «Справи», which left the interface.

## What

One walk from a new protocol to a text whose sum follows its card, one over a draft started from a справа. Deleting a справа is checked through the API.

## Definition of Done

- [x] `protocol-draft.spec.ts`: «US-15: from a new protocol to a text whose sum follows the card of its document».
- [x] `protocol-draft.spec.ts`: «AC-66: a draft started from a справа opens with its name…».
- [x] CI on `9945443`: e2e 43 of 43 (PR #97).

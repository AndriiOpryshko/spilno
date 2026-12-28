---
id: WN8
title: "Lead the e2e suite and the parent test plan through the new places of the links"
layer: tests
ao_layer: e2e
context: identity
deps: [WN5, WN6, WN7]
acs: [AC-08, AC-10]
adrs: []
errors: []
files_hint: ["apps/web/e2e/support.ts", "apps/web/e2e/access.spec.ts", "apps/web/e2e/association-support.ts", "apps/web/e2e/protocol-draft.spec.ts", "apps/web/e2e/refusals.spec.ts", "docs/features/association-onboarding/test-plan.md"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90", "PR #98"]
---

# WN8 - Lead the e2e suite and the parent test plan through the new places of the links

> Written after the feature shipped, from PR #90, PR #98. Commits: `a0afa9d`, `9c13c69`, `8e9be2e`, `fc95f39`, `bdb98b2`.

## Why

The specs reach pages by clicking, so moved links broke them. [PRD](../PRD.md) AC-08, AC-10; [SAD](../sad.md) §6.

## What

One locator `settingsLink`, helpers that go through «Налаштування», a scoped locator in `refusals.spec.ts`, and the parent's test plan.

## Definition of Done

- [x] PR #90: the full Playwright suite, 40 passed, on a throwaway database.
- [x] PR #98 on `bdb98b2`: 43 of 43 with one worker on a throwaway database.

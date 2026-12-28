---
id: PG8
title: "Let web tests end after the last load"
layer: tests
context: web
deps: []
acs: []
adrs: []
errors: []
files_hint: ["apps/web/src/features/identity/shell/entry-page.test.tsx", "apps/web/src/test/setup.ts", "apps/web/src/features/governance/registry/registry.test.tsx"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG8 - Let web tests end after the last load

> Written after the feature shipped, from PR #110 and its code. Commits: `b27a739`, `2a2c695`.

## Why

CI on `main` failed with «window is not defined» while every test passed (PR #110). It has no AC: test stability only.

## What

- `entry-page.test.tsx` waits for the router to settle.
- The shared cleanup lets queued query answers land before jsdom goes.

## Definition of Done

- [x] CI `web` green at `a0dae17` (PR #110)

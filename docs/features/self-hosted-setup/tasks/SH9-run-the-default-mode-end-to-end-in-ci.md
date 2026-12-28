---
id: SH9
title: "Run the default mode end to end in CI"
layer: tests
ao_layer: e2e
context: identity
deps: [SH8]
acs: [AC-01, AC-06, AC-08, AC-09, AC-10, AC-16, AC-20]
adrs: ["0007", "0008"]
errors: [identity.board_only]
files_hint: [apps/web/e2e/self-hosted.spec.ts, apps/web/playwright.config.ts, .github/workflows/ci.yml]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #103"]
updated_at: "2026-12-28"
---

# SH9 - Run the default mode end to end in CI

> Written after the work, from PR #100, #103. Commits: `bd7129d`, `cb206a0`, `16b44d0`, `d9db349`.

## Why

The default mode must be proved as the other one is: one API serves one mode. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-01, AC-06, AC-08, AC-09, AC-10, AC-16, AC-20 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

`self-hosted.spec.ts` with `E2E_SELF_HOSTED=1` against a second API and an empty database; no retry, since a retry would skip the first run.

## Definition of Done

- [x] CI green on f12fd23 (PR #100) and 49342cc (PR #103).
- [ ] A whole hosted run green on the local machine: each lost one or two specs to a crashed browser (PR #100, #103).

## Notes

d9db349 is a review fix.

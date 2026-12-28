---
id: CH5
title: "Serve listChangeHistory on a self-hosted installation"
layer: ports
ao_layer: http
context: governance
deps: [CH4]
acs: [AC-08, AC-08b, AC-11]
adrs: ["0010"]
errors: [identity.session_required, identity.not_current_member, identity.association_disabled, identity.self_hosted_only]
files_hint: [services/core/api/openapi.yaml, services/core/internal/governance/adapters/http/history.go, services/core/internal/identity/guard.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "e632e91"]
updated_at: "2026-12-28"
---

# CH5 - Serve listChangeHistory on a self-hosted installation

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `e632e91`.

## Why

[Contract delta](../contracts/openapi.yaml); [SAD §6](../sad.md) Flow 3.

## What

- `listChangeHistory` with `Limit` and `Cursor`, and four schemas.
- The guard lists it as self-hosted only.

## Definition of Done

- [x] `TestHistoryIsRefused`: 401 and both 403
- [x] `TestHistoryPagesAndKeepsThreeYears`: 422 for a bad cursor, 404 when hosted
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`

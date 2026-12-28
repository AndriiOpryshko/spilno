---
id: DL7
title: "Keep the uploaded file when the outcome of the commit is unknown"
layer: app
ao_layer: app
context: governance
deps: [DL6]
acs: [AC-20]
adrs: []
errors: []
files_hint: [services/core/internal/platform/db/db.go, services/core/internal/platform/db/commit_test.go, services/core/internal/governance/app/cases.go, services/core/internal/governance/upload_commit_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL7 - Keep the uploaded file when the outcome of the commit is unknown

> Written after the feature shipped, from PR #95 and its commits: `e9d62cb`.

## Why

Serves AC-20 of the [PRD](../PRD.md); SAD §6 Flow 1 ([sad](../sad.md)).

## What

A lost answer to COMMIT counted as a failed write, so the clean-up deleted the file of a recorded document. `db.ErrCommitUnknown` now marks that case; the file stays and its storage id is logged. Both upload paths are covered.

## Definition of Done

- [x] File kept on an unknown outcome, removed on a definite failure: `TestUploadKeepsTheFileWhenTheCommitOutcomeIsUnknown`
- [x] Which errors are unknown: `TestCommitError`

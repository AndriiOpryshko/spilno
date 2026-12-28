---
id: CH4
title: "Record template changes and keep the changes of deleted documents"
layer: app
ao_layer: app
context: governance
deps: [CH2, CH3]
acs: [AC-01, AC-02, AC-03, AC-04, AC-06, AC-07]
adrs: ["0010"]
errors: []
files_hint: [services/core/internal/governance/app/history.go, services/core/internal/governance/app/templates.go, services/core/internal/governance/app/documents.go, services/core/internal/governance/app/cases.go, services/core/internal/governance/app/split.go, services/core/internal/governance/module.go, services/core/internal/governance/history_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #112", "e632e91", "0a264fb"]
updated_at: "2026-12-28"
---

# CH4 - Record template changes and keep the changes of deleted documents

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md). Commits: `e632e91`, `0a264fb`.

## Why

A deletion took every change of the card with it; [SAD §6](../sad.md) Flows 1 and 2.

## What

- `HistoryService`: `Record`, `List`, `Forget`, `Purge`; `RecordChange` and `PurgeHistory` in `module.go`.
- Templates record create, change and delete; the three deletions (document, справа, split) take `Forget`.
- `0a264fb`, from the first review round: a newer version of a template's basis is no change; a version under the same file name is told from a first upload; a справа reads the author and purges once.

## Definition of Done

- [x] `TestRecordChange`, `TestHistoryTemplates`, `TestHistoryOfATemplateWhoseBasisGotAVersion`
- [x] `TestHistoryOfDeletedDocuments`, `TestHistoryOfADeletedDocumentOlderThanThreeYears`, `TestHistoryOfAVersionWithTheSameFileName`
- [x] CI green on PR #112 (`core`, `web`, `e2e`) and on the merge commit `cf8821a`

---
status: Draft
skill: ao-api-forge
updated_at: "2026-12-28"
retrospective: false
state: in progress
snapshot: "60c026e, 2026-12-28"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# api-sync-report — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

**Verdict:** PASS (with deferrals)
**Run at:** 2026-12-28T18:04:28+0200 (run 1, first run, `previewProtocol` only); updated by hand at `60c026e` when the delta got all its operations
**Sources read:** PRD.md ✓ · sad.md §6 ✓ · data-model ✓ · migrations ✓ · ADR-0025 ✓ · CONTEXT.md ✓ · services/core/api/openapi.yaml of the branch ✓
**Scenario:** A — the data model is specified
**Contract version:** `info.version: 0.1.0`, OpenAPI 3.1.0
**Codegen:** scratch codegen: not run

[`openapi.yaml`](./openapi.yaml) holds 16 operations: `previewProtocol`, `setProtocolLayout`, `listProtocolLayouts`, `createProtocolLayout`,
`saveProtocolLayout`, `deleteProtocolLayout`, `previewSample`, `readExample`, `composeSamples`, `composeSamplesFromScan`, `keepExampleFile`, and the
changed `listDecisionTemplates` (`composing_available`), `createDecisionTemplate`, `saveDecisionTemplate`, `addAgendaItem`, `downloadFile`.
Compared at `60c026e` as parsed YAML: all 16 operations equal those of the live contract, and so do their components but the example `Protocol`.

## A. Field origins

The table of run 1 covers `previewProtocol`; the fields of the other operations follow [data-model](../data-model.md) and the parent report's addendum, and were not traced one by one here.

| schema_path | origin | confidence |
|---|---|---|
| `previewProtocol.proposals` | PRD AC-03, the switch | high |
| `previewProtocol` 200 `application/pdf`, `Cache-Control: no-store` | PRD AC-02, stored nowhere | high |
| `previewProtocol` 409 | PRD §5.1 `governance.transition_not_allowed`, `governance.settings_missing` | high |

## B. Drift checklist

The checklist of run 1 was read for `previewProtocol` and passed. It has not been read for the other 15 operations.

### Findings and resolutions

| # | Point | Finding | Resolution |
|---|---|---|---|
| 1 | 6 | the parent delta of `previewProtocol` had no `settings_missing`, the live operation has | Resolved: the parent delta lists it |
| 2 | 8 | the parent delta writes `setProtocolLayout` without the association prefix; the parent report says it is added on merging | Accept |
| 3 | 3 | `SampleComposition.new_facts` had at most 100 entries and nothing said that there are more | Resolved: at most 1000, an answer with more is refused whole (`domain/compose.go`) |
| 4 | 2 | the three upload operations of the delta listed no 413 | Resolved: the delta and the live contract list it |

## C. unresolved_origins

none

## D. Deferrals

| What | Next step |
|---|---|
| field origins and checklist for the 15 operations added after run 1 | run `--reconcile`, owner Andrii Opryshko |
| the example `Protocol` differs from the live contract | cut again or merge by hand |

## E. Merge notes for services/core/api/openapi.yaml

- New tags: none. Security: the existing session cookie.
- All operations of the delta are in the live contract.
- Operations that call Drive or Gemini, or take a file, are in `outsideIOOperations` of `internal/identity/guard.go`.

---
id: DT1
title: "Add the contract and tables of proposed texts, drop the conversation"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-01, AC-18]
adrs: ["0023", "0015"]
errors: []
files_hint: [services/core/migrations/00067_create_decision_templates.sql, services/core/migrations/00068_create_decision_proposals.sql, services/core/migrations/00069_add_agenda_item_versions_report_motion.sql, services/core/migrations/00070_index_agenda_item_versions_proposal.sql, services/core/migrations/00071_add_counterparty_code.sql, services/core/api/openapi.yaml]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, 2ac3058, ae1a1cb]
updated_at: "2026-12-28"
---

# DT1 - Add the contract and tables of proposed texts, drop the conversation

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-01, AC-18 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md), [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md).

## What
Five additive goose files, seven operations answered by stubs, the shared table of computed sums. `createAssistantTurn`, `listAssistantTurns` and the unused amount recommendation leave the code; their tables stay.

Commits: `2ac3058`, `ae1a1cb`.

## Definition of Done
- [x] Old rows survive down to 63 and up - `TestProposalMigrationsKeepTexts` in `proposal_migration_test.go`.
- [x] Both deletes work with proposals pointing across items - `TestDeleteWithProposals` in `decision_texts_test.go`.
- [x] Down and up on a filled throwaway database - recorded in PR #105 «Checks».

## Notes
Merged after #106, so the live numbers start at 00067 (task-lead log, `decision-text/plan.md`).

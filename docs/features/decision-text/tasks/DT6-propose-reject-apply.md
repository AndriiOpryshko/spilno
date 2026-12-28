---
id: DT6
title: "Propose, refine, reject and apply the texts of an item"
layer: app
ao_layer: app
context: governance
deps: [DT4, DT5]
acs: [AC-01, AC-02, AC-07, AC-08, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-20, AC-22, AC-23]
adrs: ["0021", "0023", "0015"]
errors: [governance.proposal_in_progress, governance.proposal_outdated, governance.proposal_input_invalid, governance.reading_limit_reached, governance.reading_unavailable, governance.reading_refused, governance.storage_unavailable, governance.drive_not_connected, governance.transition_not_allowed, governance.draft_revision_conflict, identity.board_only, identity.not_current_member]
files_hint: [services/core/internal/governance/app/proposals.go, services/core/internal/governance/adapters/http/proposals.go, services/core/internal/governance/adapters/postgres/protocols.go, services/core/internal/governance/adapters/postgres/queries/proposals.sql, services/core/internal/identity/guard.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, 63fb8fb]
updated_at: "2026-12-28"
---

# DT6 - Propose, refine, reject and apply the texts of an item

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-01, AC-02, AC-07, AC-08, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-20, AC-22, AC-23 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md), [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md).

## What
Three steps with the model outside any transaction; one per item and 100 a day with readings under one lock; the latest succeeded proposal is offered; several питання become items in one transaction.

Commits: `63fb8fb`.

## Definition of Done
- [x] Refusals send and record nothing - `TestProposalRefusals`.
- [x] Every failure class, the earlier proposal stays - `TestProposalFailures`.
- [x] One at a time and the shared limit under concurrency - `TestOneProposalAtATime`, `TestProposalAndReadingShareTheLimit`.
- [x] All or nothing - `TestApplyIsAllOrNothing`, `TestConcurrentApply`.
- [x] Scope and log - `TestProposalIsScoped`, `TestProposalLog`.

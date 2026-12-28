---
id: PP9
title: "Close the races and the lost input found in review"
layer: ui
ao_layer: web
context: governance
deps: [PP8]
acs: [AC-04, AC-08, AC-09, AC-10, AC-14]
adrs: ["0009"]
errors: []
files_hint: [services/core/internal/governance/adapters/postgres/protocols.go, services/core/internal/governance/app/protocol_page.go, services/core/internal/governance/protocol_concurrency_test.go, apps/web/src/features/governance/leave-guard.tsx, apps/web/src/features/governance/protocols/tokens.ts, apps/web/src/components/ui/kbd.tsx]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP9 - Close the races and the lost input found in review

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `654abf2`, `e19102f`, `9945443` (+616 -114 lines)

## Why

PR #97 records eight reviews; these commits hold the fixes. [ADR-0009](../../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md)

## What

Core: a read that overlaps a change starts over, moving a meeting no longer deadlocks with adding a справа, a головуючий off the board is reported. Web: an edit that cuts into a value removes it whole, leaving a card with unsaved fields asks first. `9945443` restores a shared component removed by mistake.

## Definition of Done

- [x] `TestProtocolReadWhileItChanges`, `TestUpdateProtocolMeetingWhileACaseIsAdded`, `TestBeforePDFReportsAChairOffTheRoster`.
- [x] `tokens.test.ts`: «an edit that cuts into a token takes the whole token (AC-59)».
- [x] `documents.test.tsx`: «leaving a card with unsaved fields».

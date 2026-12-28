---
id: PD11
title: "Close what the review of PR #109 left"
layer: ui
ao_layer: web
context: governance
deps: [PD8]
acs: [AC-11, AC-21, AC-22]
errors: [governance.draft_revision_conflict, governance.register_start_locked]
est: M
owner: "Andrii Opryshko"
status: in_progress
retrospective: true
updated_at: "2026-12-28"
---

# PD11 - Close what the review of PR #109 left

**Why.** Items deferred by the reviews ([PRD §8](../PRD.md#8-open-questions)). In PR #114, open; not on `main`. [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** A refusal that outlived its button gets «Прибрати». The hint of the перший номер names 999 999. `MarkReadyForSigning`, `EnsureReadyForSigning` and their tests go. Web tests wait five seconds for a first render. The parent's T49 is closed.

**Files.** `apps/web/src/features/governance/protocols/protocol-page.tsx`, `apps/web/src/features/governance/protocols/writes.tsx`, `apps/web/src/features/governance/settings/settings-form.tsx`, `apps/web/src/test/setup.ts`, `apps/web/vite.config.ts`, `services/core/internal/governance/domain/protocol.go`, `services/core/internal/governance/domain/readiness.go`, `services/core/internal/governance/protocol_numbers_test.go`

**Commits.** `de8d676`, `d7409e8`, `4ed3ad8`, `df3a74b`, `9f1cedc` (PR #114)

## Definition of Done

- [ ] PR #114 is merged
- [ ] `TestFinishTriesAgainWithoutTheClient` passes
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green

## Notes

The task spans the web and the core, as the branch does; its layer is that of the visible change.

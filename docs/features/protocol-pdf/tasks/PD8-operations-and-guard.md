---
id: PD8
title: "Answer the nine operations"
layer: ports
ao_layer: http
context: governance
deps: [PD6, PD7]
acs: [AC-01, AC-04, AC-07, AC-09, AC-13, AC-17, AC-21, AC-23, AC-24]
errors: [governance.draft_incomplete, governance.settings_missing, governance.draft_revision_conflict, governance.transition_not_allowed, governance.protocol_locked, governance.poll_not_open, governance.vote_on_behalf, governance.protocol_number_taken, governance.renumbering_changed, governance.drive_not_connected, governance.storage_unavailable, identity.board_only, identity.not_current_member]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD8 - Answer the nine operations

**Why.** The web and the core meet in one contract ([delta](../contracts/openapi.yaml)). [ADR-0012](../../board-protocol/adr/0012-integrate-contexts-through-synchronous-module-facades.md), [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** Six operations added, three stubs answered, `markProtocolReadyForSigning` removed. The five that make a PDF are checked by the guard without holding a transaction. `identity` gives the requisites.

**Files.** `services/core/api/openapi.yaml`, `services/core/internal/governance/adapters/http/polls.go`, `services/core/internal/governance/adapters/http/final_pdf.go`, `services/core/internal/identity/guard.go`, `services/core/internal/identity/module.go`, `services/core/cmd/api/main.go`

**Commits.** `0579369`, `8b70d43`, `e0992a6`, `1e439e4` (PR #109)

## Definition of Done

- [x] Who may do what: `TestFinalPDFAuthorization`, `TestAdminOffTheBoardOnlyReadsProtocols`
- [x] Guard: `TestFinalPDFOperationsAreOutsideIO`
- [x] The delta equals the live contract ([report](../contracts/api-sync-report.md))

---
id: PS2
title: "Show a чернетка as the PDF of the vote with marks"
layer: ports
ao_layer: http
context: governance
deps: []
acs: [AC-01, AC-02, AC-03, AC-05, AC-14]
adrs: ["0025"]
errors: [governance.transition_not_allowed, governance.settings_missing, identity.not_current_member, identity.association_disabled]
files_hint: [services/core/internal/governance/app/preview.go, services/core/internal/governance/app/poll.go, services/core/internal/governance/domain/print_preview.go, services/core/internal/governance/adapters/pdf/marks.go, services/core/internal/governance/adapters/pdf/printer.go, services/core/internal/governance/adapters/http/preview.go, services/core/internal/governance/preview_test.go, services/core/api/openapi.yaml]
est: L
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS2 - Show a чернетка as the PDF of the vote with marks

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 1a, commit `a68ce07`. The vote and the preview share `compose`; marks for missing, unconfirmed, «___», empty and possibly old facts; proposals on request; a deleted item hands its proposal to the item that took a text from it.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Tests exist: `TestPreviewIsThePDFOfTheVote`, `TestPreviewShowsAndMarksWhatIsNotReady`, `TestPreviewWithOfferedProposals`, `TestPreviewMarksAnOldSumFromASample`, `TestPreviewAccess`, `TestPreviewLogsNoText`
- [ ] They are green (not run for this document; the PR's CI was green on `e3825cb`)
- [x] Committed [`a68ce07`]
- [ ] `mise run lint` and `mise run test` green

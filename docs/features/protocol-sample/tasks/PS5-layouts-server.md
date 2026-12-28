---
id: PS5
title: "Read the layout from a text and keep the association's own"
layer: ports
ao_layer: http
context: governance
deps: [PS2, PS4]
acs: [AC-05, AC-09, AC-10, AC-11, AC-12, AC-14, AC-20, AC-21]
adrs: ["0025"]
errors: [governance.layout_conflict, governance.layout_invalid, governance.layout_limit_reached, governance.sample_facts_unconfirmed, governance.draft_revision_conflict, identity.board_only]
files_hint: [services/core/internal/governance/adapters/pdf/, services/core/internal/governance/app/, services/core/internal/governance/domain/, services/core/api/openapi.yaml]
est: L
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS5 - Read the layout from a text and keep the association's own

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 2a. The printer reads a layout text; the standard one gives the pages of T49; the vote freezes its text.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] The standard layout draws the same words at the same places as before [`TestStandardLayoutGivesThePagesMadeBeforeLayouts`]
- [x] A layout changed or deleted during a vote changes nothing of it [`TestVoteKeepsItsLayout`, `TestDeletingALayoutLeavesVotedAndSignedProtocols`]
- [x] History records with old and new text [`TestHistoryProtocolLayouts`]
- [ ] `mise run test` green

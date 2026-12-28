---
id: PP3
title: "Make and edit a protocol through the API"
layer: app
ao_layer: app
context: governance
deps: [PP1, PP2]
acs: [AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08, AC-09, AC-10, AC-11, AC-13, AC-14, AC-17, AC-18, AC-20]
adrs: ["0009", "0015", "0020"]
errors: [governance.settings_missing, governance.draft_revision_conflict, governance.protocol_locked, governance.transition_not_allowed, governance.document_in_text, governance.document_superseded, identity.session_required, identity.not_current_member, identity.association_disabled, identity.board_only]
files_hint: [services/core/internal/governance/app/protocol_page.go, services/core/internal/governance/app/slots.go, services/core/internal/governance/adapters/http/protocol_page.go, services/core/internal/governance/adapters/postgres/queries/agenda_items.sql, services/core/internal/governance/adapters/postgres/queries/documents.sql, services/core/internal/governance/protocol_page_test.go]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP3 - Make and edit a protocol through the API

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `f8bbe17`, `1363509` (+1624 -93 lines)

## Why

Every change of a чернетка goes through one guard: its state and the revision the person saw. [ADR-0009](../../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md) · [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) · [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md)

## What

Use cases, queries and handlers of `createProtocol`, `updateProtocolMeeting`, `addAgendaItem`, `deleteAgendaItem`, `linkAgendaItemDocuments`, `unlinkAgendaItemDocument` and `saveAgendaItemWording`; «Перед PDF» read with the protocol; a new version of a replaced document is refused through a справа too. `identity.board_only` came later, with #100.

## Definition of Done

- [x] `TestCreateProtocol`, `TestUpdateProtocolMeeting`, `TestAgendaItemsAreAddedAndDeleted`, `TestLinkAgendaItemDocuments`, `TestSaveAgendaItemWording`, `TestUnlinkAgendaItemDocument`.
- [x] `TestConcurrentProtocolChanges`: of two changes exactly one is stored.
- [x] `TestProtocolPageIsIsolatedBetweenAssociations`: a foreign id answers like a missing one.
- [x] `TestProtocolPageLogsNoPersonalData`.
- [x] `TestAddCaseDocumentRefusesAVersionOfAReplacedOne`.

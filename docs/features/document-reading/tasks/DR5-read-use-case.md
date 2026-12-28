---
id: DR5
title: "Read a document and keep the answer as a proposal"
layer: app
ao_layer: app
context: governance
deps: [DR1, DR2]
acs: [AC-01, AC-02, AC-04, AC-06, AC-07, AC-08, AC-09, AC-15, AC-19]
adrs: ["0021"]
errors: [governance.reading_in_progress, governance.reading_limit_reached, governance.reading_unavailable, governance.reading_timeout, governance.reading_refused, governance.document_unreadable, governance.document_superseded, governance.storage_unavailable, identity.not_current_member]
files_hint: [services/core/internal/governance/app/readings.go, services/core/internal/governance/app/documents.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR5 - Read a document and keep the answer as a proposal

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

A paid answer must not be lost when the page closes, and must not overwrite what a person did meanwhile. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md).

## What

Three steps: a transaction that checks and records `started`, the download and the model outside any transaction, a transaction that records the outcome. The work outlives the client.

**Commits:** cb34b27, 4e9de0a, a677a4e, 1d4aa23; later aa1d765 (PR #111)

## Definition of Done

- [x] The card and the protocols are unchanged until a save: `TestReadingIsAProposalUntilSaved`
- [x] One reading at a time; the 101st is refused, also for two at once: `TestOneReadingOfAVersionAtATime`, `TestReadingLimit`
- [x] Closed, edited, replaced or deleted meanwhile: `TestReadingOutlivesTheClient`, `TestDocumentChangedWhileRead`
- [x] Another association and a former member send nothing: `TestReadingIsScoped`
- [x] Every failure is recorded and leaves the card alone: `TestReadingFailures`

## Verification

`(cd services/core && go test ./internal/governance -run Reading)` (not run while this file was written)

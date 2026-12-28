---
id: DR7
title: "Serve reading and splitting over HTTP"
layer: ports
ao_layer: http
context: governance
deps: [DR5, DR6]
acs: [AC-06, AC-09, AC-13, AC-15, AC-16]
adrs: ["0021", "0022"]
errors: [governance.drive_not_connected, identity.not_current_member, identity.board_only, identity.association_disabled]
files_hint: [services/core/api/openapi.yaml, services/core/internal/governance/adapters/http/documents.go, services/core/internal/identity/guard.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR7 - Serve reading and splitting over HTTP

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The web needs a reason for every refusal, and both operations talk to outside services, so they run outside the guard's transaction. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0022](../../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md).

## What

`readDocument`, `splitDocument`, `reading_id` on the card and its input, `reading`, `card_reading` and `reading_available` on the detail; the mapping of codes to statuses.

**Commits:** cb34b27, 4e9de0a, 509d685, a677a4e, fa200d5 (rules of repo ADR 0007); later aa1d765 (PR #111)

## Definition of Done

- [x] A code and a status for every class of failure: `TestReadingFailures`, `TestSplitDocumentRefusals`
- [x] A ревізор neither reads nor splits: `TestAuditorNeitherReadsNorSplits`
- [x] Another association gets the answer of a missing id: `TestSplitIsScoped`

## Verification

`(cd services/core && go test ./internal/governance/... ./internal/identity/...)` (not run while this file was written)

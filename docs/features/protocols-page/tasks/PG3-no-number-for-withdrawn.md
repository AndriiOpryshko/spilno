---
id: PG3
title: "Show no number for a withdrawn protocol"
layer: ports
ao_layer: http
context: governance
deps: ["PG1"]
acs: ["AC-12"]
adrs: ["board-protocol 0007", "board-protocol 0017"]
errors: []
files_hint: ["services/core/api/openapi.yaml", "services/core/internal/governance/adapters/http/protocols.go", "services/core/internal/governance/adapters/http/registry.go", "services/core/internal/governance/adapters/postgres/queries/registry.sql", "services/core/internal/governance/app/registry.go", "services/core/internal/governance/ports/registry.go", "apps/web/src/features/governance/registry/registry-results.tsx", "apps/web/src/features/governance/protocols/protocol-page.tsx"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG3 - Show no number for a withdrawn protocol

> Written after the feature shipped, from PR #110 and its code. Commits: `5f0695a`.

## Why

The owner said after the first trial that a withdrawn protocol reserves no number (task-lead log, user-review.md; [AC-12](../PRD.md), [ADR-0017](../../board-protocol/adr/0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md)).

## What

- `number` is null for a withdrawn protocol in `listProtocols` and `getProtocol`; the stored one stays.
- `withdrawn_numbers`, its query and the gap rows are removed.

## Definition of Done

- [x] `TestWithdrawnProtocolIsAnsweredWithoutItsNumber`; `TestSearchRegistryListsSignedDecisionsNewestFirst` allows only `items` and `next_cursor`
- [x] `protocol-page.test.tsx` «says nothing about a number of a withdrawn protocol»; `command-search.test.tsx` «finds a withdrawn protocol by its name…»

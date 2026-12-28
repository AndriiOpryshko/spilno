---
id: PG1
title: "Search the protocol list like the реєстр"
layer: ports
ao_layer: http
context: governance
deps: []
acs: ["AC-04", "AC-05", "AC-07", "AC-08"]
adrs: ["board-protocol 0007", "board-protocol 0015"]
errors: ["governance.search_invalid", "identity.not_current_member"]
files_hint: ["services/core/api/openapi.yaml", "services/core/internal/governance/adapters/http/protocols.go", "services/core/internal/governance/adapters/postgres/protocols.go", "services/core/internal/governance/adapters/postgres/queries/protocols.sql", "services/core/internal/governance/app/drafts.go", "services/core/internal/governance/ports/protocols.go", "services/core/internal/governance/protocol_search_test.go"]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG1 - Search the protocol list like the реєстр

> Written after the feature shipped, from PR #110 and its code. Commits: `a88d0a1`.

## Why

«Протоколи» can replace the реєстр only when its list has the same search ([AC-04, AC-05](../PRD.md), [sad §6 Flow 1](../sad.md)).

## What

- `listProtocols` takes counterparty, subject, sum and date bounds; `validateFilter` is shared with `searchRegistry`.
- `ListProtocols` matches a signed protocol by its registry entries, any other by one item; `MatchDocumentsByCard` finds the documents first.

## Definition of Done

- [x] `protocol_search_test.go`: `TestSearchProtocolsByCardsOfDrafts`, `TestSearchProtocolsBySignedValues`, `TestSearchProtocolsByKyivDate`, `TestSearchProtocolsPagesAndRefusals`, `TestSearchProtocolsIsolatesAssociations`
- [x] No migration (PR #110)

---
id: PG5
title: "Compare text in one form and refuse broken text"
layer: ports
ao_layer: http
context: governance
deps: ["PG1", "PG3"]
acs: ["AC-05", "AC-07", "AC-08", "AC-10"]
adrs: ["board-protocol 0015"]
errors: ["governance.search_invalid"]
files_hint: ["services/core/internal/governance/adapters/postgres/queries/protocols.sql", "services/core/internal/governance/adapters/postgres/queries/registry.sql", "services/core/internal/governance/app/registry.go", "services/core/internal/governance/protocol_search_test.go"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG5 - Compare text in one form and refuse broken text

> Written after the feature shipped, from PR #110 and its code. Commits: `c96a0e6`.

## Why

Review findings 1, 4 and 7 (task-lead log, review.md): a name stored decomposed was found in a draft and lost once signed, a NUL byte answered 500, the isolation test was weak ([AC-05, AC-07](../PRD.md)).

## What

- Both searches compare NFC forms.
- A NUL character or invalid UTF-8 is `governance.search_invalid`.
- Tests for isolation with a foreign document, one decision meeting all filters, and spans.

## Definition of Done

- [x] `TestSearchProtocolsBySignedValues` (composed and decomposed text in both searches)
- [x] `TestSearchProtocolsPagesAndRefusals` (broken text on both paths, not echoed)
- [x] `TestSearchTextStaysOutOfSpans`

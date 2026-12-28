---
id: DR4
title: "Count and cut PDF pages in a bounded child process"
layer: infra
context: governance
deps: []
acs: [AC-12, AC-13]
adrs: ["0022"]
errors: [governance.document_unreadable]
files_hint: [services/core/internal/governance/ports/pages.go, services/core/internal/governance/adapters/pdfpages/cutter.go, services/core/internal/governance/adapters/pdfpages/child.go, services/core/internal/governance/adapters/pdfpages/detach.go, services/core/internal/governance/adapters/pdfpages/layers.go, services/core/.golangci.yml]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR4 - Count and cut PDF pages in a bounded child process

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The library parses an untrusted upload and copies whatever a kept page refers to. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0022](../../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md).

## What

The adapter empties the other pages before a cut. After the review the library runs as `api pdf-pages` with a memory limit, a deadline and no environment: a 60 KB file could take all the memory of the API (P1, 3cb112b). Round 2 found content lost without a word, so a file that cannot be cut exactly is refused (9c6ac72).

**Commits:** 755ce44, 3cb112b, 9c6ac72, db4fe8b

## Definition of Done

- [x] A part holds nothing of the other page: `TestCutLeavesNothingOfTheOtherPage`
- [x] Hostile files end in bounded time and memory: `TestHostileFiles`, `TestMemoryBombs`, `TestRunBoundsTheChild`
- [x] A cut keeps what the page draws or is refused: `TestCutKeepsWhatContentStreamsName`, `TestCutRefusesAFieldOnlyTheFormDraws`
- [ ] The last fixes (9c6ac72, db4fe8b) reviewed again

## Verification

`(cd services/core && go test ./internal/governance/adapters/pdfpages/...)` (not run while this file was written)

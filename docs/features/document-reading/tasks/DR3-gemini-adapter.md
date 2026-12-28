---
id: DR3
title: "Read a file with Gemini behind a port"
layer: infra
context: governance
deps: [DR2]
acs: [AC-01, AC-06, AC-10, AC-11, AC-19]
adrs: ["0021", "0004"]
errors: [governance.reading_unavailable, governance.reading_refused, governance.reading_timeout, governance.document_unreadable]
files_hint: [services/core/internal/governance/ports/reader.go, services/core/internal/governance/adapters/gemini/reader.go, services/core/internal/governance/adapters/gemini/prompt.go, services/core/internal/governance/adapters/readerfake/fake.go, services/core/internal/platform/config/config.go, services/core/cmd/api/main.go, services/core/.golangci.yml, infra/vps/compose.yaml]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR3 - Read a file with Gemini behind a port

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

One package knows the provider; its errors may quote the request or the key, so none leaves it. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0004](../../board-protocol/adr/0004-use-gemini-api-for-document-reading-and-drafting.md).

## What

The adapter, its prompt and answer schema, one retry, fixed error classes, the fake reader, the settings, a depguard rule and the comparison test. Found on the real API: it refuses `maxItems` in the schema (04f2f63), and a request it refuses must not blame the file (a677a4e).

**Commits:** 360aa3f, cb8cf8e, 4e9de0a (list of documents), 04f2f63, a677a4e, 1d4aa23; later 0412563 (PR #108), 4370015 (PR #111)

## Definition of Done

- [x] The file goes inline and the model gets no tools: `TestReadSendsTheFileInline`
- [x] Only 429, 500 and 503 are asked again, once: `TestReadStatuses`
- [x] No key, answer or provider text leaks: `TestReadLeaksNothing`, `TestNewTakesNothingFromTheEnvironment`
- [x] Bad reader settings are refused: `TestDocumentReader`, `TestDevReaderIsRefusedOffLocalhost`
- [ ] Accuracy measured on real documents with `TestCompareWithExpected`
- [ ] A photo close to 20 MB and a damaged PDF tried on the real API

## Verification

`(cd services/core && go test ./internal/governance/adapters/gemini/... ./cmd/api/...)` (not run while this file was written)

---
id: DL1
title: "Record the decision and the criteria of the document library"
layer: docs
ao_layer: docs
context: governance
deps: []
acs: [AC-01, AC-05, AC-10]
adrs: ["0019"]
errors: []
files_hint: [docs/features/board-protocol/]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL1 - Record the decision and the criteria of the document library

> Written after the feature shipped, from PR #95 and its commits: `247b007`, `4be4753`.

## Why

Serves AC-01, AC-05, AC-10 of the [PRD](../PRD.md); [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md).

## What

ADR-0019, US-14 with its criteria, glossary, data model, test plan and task T45 in the parent folder, then the operations in the parent's contract delta.

## Definition of Done

- [x] ADR-0019 is Accepted and amends ADR-0005 (`247b007`)
- [x] The new problem codes entered `ErrorRegistry` with the delta (`4be4753`)

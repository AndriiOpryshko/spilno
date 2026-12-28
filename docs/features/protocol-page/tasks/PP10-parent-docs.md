---
id: PP10
title: "Record the page in the board-protocol documents"
layer: docs
ao_layer: docs
context: governance
deps: [PP9]
acs: []
adrs: ["0019", "0020"]
errors: []
files_hint: [docs/features/board-protocol/PRD.md, docs/features/board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md, docs/features/board-protocol/tasks/T46-protocol-page.md]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP10 - Record the page in the board-protocol documents

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `b592ecc`, `f8dad6e`, `fd8e24b`, `840a2d4` (documents only lines)

## Why

The plan was written into the parent folder before the code; this folder was added after it. [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md) · [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md)

## What

US-15 with AC-55 to AC-67, ADR-0020 and its acceptance, the staged migrations, the contract delta, T46; T17, T23, T37 and T38 marked as replaced. The first three commits came before the code.

## Definition of Done

- [x] ADR-0020 is Accepted (`fd8e24b`).
- [x] T46 names what it replaces (`b592ecc`).

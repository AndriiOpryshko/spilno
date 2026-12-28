---
id: PP4
title: "Start the work from the list of protocols"
layer: ui
ao_layer: web
context: governance
deps: [PP3]
acs: [AC-01, AC-02, AC-16]
adrs: ["0019"]
errors: [governance.settings_missing]
files_hint: [apps/web/src/features/governance/protocols/new-protocol-dialog.tsx, apps/web/src/features/governance/protocols/protocols-screen.tsx, apps/web/src/routes/, apps/web/src/components/app-shell.tsx]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP4 - Start the work from the list of protocols

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `f27f137` (+988 -4147 lines)

## Why

The protocol is what a person comes to make, so it opens first. [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md)

## What

«Протоколи» as the first page, «Новий протокол», the protocols of a document in «Документи». The справа screens and the mock protocol are deleted, their addresses lead to «Документи». #110 later merged the list with the registry.

## Definition of Done

- [x] `protocols.test.tsx`: «creates from the date and the chair of the board on that date, then opens the protocol».
- [x] `protocols.test.tsx`: «names the missing settings with a link to them».
- [x] `protocols.test.tsx`: old addresses lead to «Документи».

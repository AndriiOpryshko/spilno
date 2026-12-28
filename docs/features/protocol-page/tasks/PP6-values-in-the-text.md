---
id: PP6
title: "Put values of document cards into the text"
layer: ui
ao_layer: web
context: governance
deps: [PP5]
acs: [AC-08, AC-10, AC-11, AC-12, AC-15]
adrs: ["0020", "0011"]
errors: []
files_hint: [apps/web/src/features/governance/protocols/decision-text.tsx, apps/web/src/features/governance/protocols/tokens.ts, apps/web/src/features/governance/protocols/sum-dialog.tsx]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP6 - Put values of document cards into the text

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `9cea44c`, `7fcdda2`, `d6959bb` (+1343 -221 lines)

## Why

A sum in the text must follow its document and be told apart from a typed one. [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) · [ADR-0011](../../board-protocol/adr/0011-store-decision-text-as-fragments-with-slot-placeholders.md)

## What

Named tokens in a plain text field with the real text under it, the mark of a typed sum, the window that corrects a sum on its card. After the owner tried the page: the upload opens on demand, and an item says why a sum cannot be inserted yet.

## Definition of Done

- [x] `tokens.test.ts`: «writes each value as a named token and reads the same fragments back».
- [x] `protocol-page.test.tsx`: «saves the whole card, confirms all sums at once, and the text shows the new sum».
- [x] `protocol-page.test.tsx`: «says in sight which cards have no values and leads to each, keeping unsaved text» (`d6959bb`).
- [x] Stories `TextWithValues`, `SumWindow`, `UnconfirmedCard`.

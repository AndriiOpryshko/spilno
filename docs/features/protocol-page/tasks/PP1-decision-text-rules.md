---
id: PP1
title: "Add the rules of a decision text on document cards"
layer: domain
ao_layer: domain
context: governance
deps: []
acs: [AC-08, AC-10, AC-11, AC-14, AC-15]
adrs: ["0020", "0011"]
errors: []
files_hint: [services/core/internal/governance/domain/decision_text.go, services/core/internal/governance/domain/decision_text_test.go]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# PP1 - Add the rules of a decision text on document cards

> Written after the feature shipped, from PR #97, its code and [T46](../../board-protocol/tasks/T46-protocol-page.md).

**Commits:** `ed4f302` (+525 lines)

## Why

A text reads the card of its document, so the rules had to exist before storage and screens. [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md) · [ADR-0011](../../board-protocol/adr/0011-store-decision-text-as-fragments-with-slot-placeholders.md)

## What

`CheckWording`, `ChangedAmounts`, `BeforePDF`, `HasTypedAmount` and the fragment kind `{document, field}`, all without a database. At this commit the text showed the last confirmed card; PP8 changed that.

## Definition of Done

- [x] `TestCheckWording`, `TestParseFragments`: a value of no document of the item is refused, texts are stored in one form.
- [x] `TestChangedAmounts`: «було / стало» for a changed, emptied and unchanged sum.
- [x] `TestBeforePDF`: one row per kind and all at once.
- [x] `TestHasTypedAmount`: sums in гривні only.

---
id: DR8
title: "Fill the card form with a reading"
layer: ui
ao_layer: web
context: governance
deps: [DR7]
acs: [AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08]
adrs: ["0021"]
errors: []
files_hint: [apps/web/src/features/governance/documents/reading.tsx, apps/web/src/features/governance/documents/amounts.tsx, apps/web/src/features/governance/documents/card-form.tsx, apps/web/src/features/governance/documents/documents.stories.tsx, apps/web/src/i18n/uk.ts]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# DR8 - Fill the card form with a reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47.

## Why

The person has to see which values are the model's and decide what they replace. Derives from [PRD §5](../PRD.md#5-acceptance-criteria), [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md).

## What

«Заповнити з документа» with its (i), the window «Замінити всі» / «Лише порожні», the mark «Заповнила модель», the reason of empty sums, the offer of an unsaved reading.

**Commits:** c404fc3, 8953529; later 94da201 (PR #108)

## Definition of Done

- [x] Replace and fill rules, sums as one group: `reading.test.ts`
- [x] Every refusal is worded and the form keeps what was typed: `documents.test.tsx`, «Заповнити з документа» (US-16)
- [x] Stories `FilledByModel`, `SumsNotRead`, `ReplaceWindow`, `NotSavedReading`, `ReadingOff`

## Verification

`pnpm --filter @spilno/web test` (not run while this file was written)

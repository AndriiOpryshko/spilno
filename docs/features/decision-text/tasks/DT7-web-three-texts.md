---
id: DT7
title: "Edit three texts of an item and the ЄДРПОУ in the web"
layer: ui
ao_layer: web
context: governance
deps: [DT2, DT3]
acs: [AC-04, AC-05, AC-18, AC-19]
adrs: ["0020", "0023"]
errors: [governance.document_in_text]
files_hint: [apps/web/src/features/governance/protocols/decision-text.tsx, apps/web/src/features/governance/protocols/computed-sum.tsx, apps/web/src/features/governance/protocols/computed.ts, apps/web/src/features/governance/protocols/tokens.ts, apps/web/src/features/governance/documents/card-form.tsx, apps/web/src/features/governance/documents/amounts.tsx]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, cc681a1]
updated_at: "2026-12-28"
---

# DT7 - Edit three texts of an item and the ЄДРПОУ in the web

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-04, AC-05, AC-18, AC-19 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md), [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
Three editors with the same inserted values; a computed sum shows how it was counted and «не підтверджено»; the card form refuses a ten-digit tax number.

Commits: `cc681a1`.

## Definition of Done
- [x] The same sums as Go - `computed.test.ts` «computed sums (AC-85, AC-86)».
- [x] Tokens read back - `tokens.test.ts` «computed sums and shares (AC-85, AC-86)».
- [x] A ten-digit number refused with its words - `split-window.test.tsx`.
- [x] Story `ThreeTexts` in `protocol-page.stories.tsx`.

---
id: DL8
title: "Build the library and the card page"
layer: ui
ao_layer: web
context: web
deps: [DL6]
acs: [AC-01, AC-02, AC-05, AC-07, AC-08, AC-11, AC-12, AC-15]
adrs: []
errors: [governance.document_superseded, governance.document_card_conflict]
files_hint: [apps/web/src/features/governance/documents/, apps/web/src/routes/o.$associationId.documents.index.tsx, apps/web/src/routes/o.$associationId.documents.$documentId.tsx, apps/web/src/i18n/uk.ts, apps/web/e2e/us14-document-library.spec.ts]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL8 - Build the library and the card page

> Written after the feature shipped, from PR #95 and its commits: `e5778e2`, `4a7e028`, `b58f043`, `62244bd`.

## Why

Serves AC-01, AC-02, AC-05, AC-07, AC-08, AC-11, AC-12, AC-15 of the [PRD](../PRD.md); SAD §6 Flows 1 and 2 ([sad](../sad.md)).

## What

«Документи» in the menu, search and filters, upload that opens the card, versions, the card form. `4a7e028` added the e2e; `b58f043` keeps the cached library in step with the справа screens; `62244bd` stops the form from losing input silently.

## Definition of Done

- [x] Typed values survive a refused save: `documents.test.tsx`, «two people with one card»
- [x] The main path in a browser: `us14-document-library.spec.ts`
- [x] Stories of the library and the card: `documents.stories.tsx`

---
id: WN9
title: "Make «Пошук і команди» open pages, protocols and documents and start a protocol"
layer: ui
ao_layer: web
context: governance
deps: [WN6]
acs: [AC-12, AC-13, AC-14, AC-15]
adrs: []
errors: []
files_hint: ["apps/web/src/features/governance/command-search.tsx", "apps/web/src/features/governance/command-search.test.tsx", "apps/web/src/components/app-shell.tsx", "apps/web/src/routes/o.$associationId.tsx", "apps/web/src/i18n/uk.ts"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #102"]
---

# WN9 - Make «Пошук і команди» open pages, protocols and documents and start a protocol

> Written after the feature shipped, from PR #102. Commits: `3095687`.

## Why

The search in the menu was a picture that the product owner tried to use. [PRD](../PRD.md) AC-12, AC-13, AC-14, AC-15; [SAD](../sad.md) §6.

## What

A button in the sidebar and on phones, ⌘K / Ctrl+K by the key's place, one window over `listProtocols` and `listDocuments`.

## Definition of Done

- [x] `command-search.test.tsx`: opening, finding, failure, and «Новий протокол» for the board only.
- [x] PR #102: `mise run lint`, 662 web tests and 93 story tests passed; checked by hand at 1280 and 375 px.
- [ ] `/code-review` and `/security-review` of PR #102.

## Notes

PR #102 left the e2e suite to CI and says `/code-review` and `/security-review` were not run.

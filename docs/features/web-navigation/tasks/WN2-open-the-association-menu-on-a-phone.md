---
id: WN2
title: "Open the association menu on a phone and link the brand to the entry page"
layer: ui
ao_layer: web
context: governance
deps: []
acs: [AC-04]
adrs: []
errors: []
files_hint: ["apps/web/src/components/app-shell.tsx", "apps/web/src/components/app-shell-layout.stories.tsx"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90"]
---

# WN2 - Open the association menu on a phone and link the brand to the entry page

> Written after the feature shipped, from PR #90. Commits: `a0afa9d`, `a7287c2`.

## Why

The menu was hidden below `lg`, so phones had none. [PRD](../PRD.md) AC-04; [SAD](../sad.md) §6.

## What

The links are shared by the sidebar and a menu button; the brand block leads to `/`.

## Definition of Done

- [x] The phone menu opens the same links after «Головна»: `shell.test.tsx`, story `Mobile`.
- [x] PR #90: the phone menu was also checked by hand in a browser.

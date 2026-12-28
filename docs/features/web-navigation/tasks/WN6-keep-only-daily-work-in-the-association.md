---
id: WN6
title: "Keep only daily work in the association menu"
layer: ui
ao_layer: web
context: governance
deps: [WN2, WN5]
acs: [AC-08]
adrs: []
errors: []
files_hint: ["apps/web/src/components/app-shell.tsx", "apps/web/src/components/app-shell.stories.tsx", "apps/web/src/features/identity/shell/shell.test.tsx"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #98"]
---

# WN6 - Keep only daily work in the association menu

> Written after the feature shipped, from PR #98. Commits: `9c13c69`.

## Why

The menu mixed daily work with settings, заявки and the оператор's section. [PRD](../PRD.md) AC-08; [SAD](../sad.md) §6.

## What

«Налаштування» stands next to «Вийти»; the links to заявки and the оператор left the menu; the «Збори» placeholder is removed.

## Definition of Done

- [x] `shell.test.tsx` «holds the daily sections and «Налаштування», nothing else, after the link home».

## Notes

PR #110 later removed «Реєстр протоколів».

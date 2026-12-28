---
id: PG6
title: "Check the date of a new protocol on the server"
layer: ui
ao_layer: web
context: governance
deps: ["PG2", "PG4"]
acs: ["AC-06"]
adrs: []
errors: []
files_hint: ["apps/web/src/features/governance/protocols/new-protocol-dialog.tsx", "apps/web/src/features/governance/protocols/protocols-screen.tsx", "apps/web/src/features/governance/registry/registry-filters.tsx", "apps/web/src/components/app-shell.tsx", "apps/web/src/i18n/uk.ts"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG6 - Check the date of a new protocol on the server

> Written after the feature shipped, from PR #110 and its code. Commits: `2a514a1`.

## Why

Review findings 2, 5 and 6 (task-lead log, review.md): the window read the 100 newest protocols and said nothing when that failed ([AC-06](../PRD.md), [sad §6 Flow 3](../sad.md)).

## What

- The window asks for the chosen date, waits for the answer, and shows a failure with a retry.
- The menu marks «Протоколи» for a screen reader on a signed protocol; the text fields stop at 500 characters.

## Definition of Done

- [x] `protocols.test.tsx` «asks for the protocols of the chosen date…», «says that the date could not be checked…», «holds the submit button while the date is being checked»
- [x] `registry.test.tsx` «stops the text filters at the 500 characters of the contract»
- [ ] The same date picked again waits for a fresh answer: deferred ([PRD §8](../PRD.md#8-open-questions))

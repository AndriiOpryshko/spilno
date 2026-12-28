---
id: PS3
title: "Put the preview beside the texts"
layer: ui
ao_layer: web
context: governance
deps: [PS2]
acs: [AC-01, AC-02, AC-03]
adrs: ["0025"]
errors: []
files_hint: [apps/web/src/features/governance/protocols/protocol-page.tsx, apps/web/package.json, apps/web/src/i18n/uk.ts]
est: M
owner: "Andrii Opryshko"
status: review
state: in progress
---

# PS3 - Put the preview beside the texts

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; T51 on that branch holds the running record.

## What

Lead's piece 1b. Pages drawn with `pdfjs-dist`, loaded only here; a tab below `lg`; refreshed after a save and a ready proposal; the switch for proposals.

Criteria: [PRD §5](../PRD.md) · design: [SAD §5, §6](../sad.md).

## Definition of Done

- [x] Stories and component tests with the a11y check [`pdf-pages.stories.tsx` with `a11y: error` in `.storybook/preview`; `protocol-page.test.tsx` «the preview (AC-119–AC-121)»]
- [x] Unsaved typing is said not to be in it [`protocol-page.test.tsx` «stands beside the texts, says what is not in it and names its marks»]
- [ ] `mise run lint` and `mise run test` green

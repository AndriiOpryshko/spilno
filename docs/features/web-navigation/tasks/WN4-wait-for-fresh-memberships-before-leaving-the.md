---
id: WN4
title: "Wait for fresh memberships before leaving the entry page"
layer: ui
ao_layer: web
context: identity
deps: [WN1]
acs: [AC-07]
adrs: []
errors: []
files_hint: ["apps/web/src/routes/index.tsx", "apps/web/src/features/identity/shell/entry-page.test.tsx"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90"]
---

# WN4 - Wait for fresh memberships before leaving the entry page

> Written after the feature shipped, from PR #90. Commits: `fa84609`.

## Why

A person accepted after their first visit had an empty list in the cache; the redirect also cancelled its refresh. [PRD](../PRD.md) AC-07; [SAD](../sad.md) §6.

## What

The entry page shows a skeleton while the memberships are being read again.

## Definition of Done

- [x] `entry-page.test.tsx` «leads a newly accepted person into their association, not back to the заявки».

## Notes

PR #93 later covered a quick return to `/` in the same place.

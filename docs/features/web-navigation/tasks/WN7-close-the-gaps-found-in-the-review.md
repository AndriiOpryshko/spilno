---
id: WN7
title: "Close the gaps found in the review of the settings area"
layer: ui
ao_layer: web
context: identity
deps: [WN4, WN5]
acs: [AC-02, AC-07, AC-11]
adrs: []
errors: [identity.not_current_member]
files_hint: ["apps/web/src/features/identity/applications/filing-form.tsx", "apps/web/src/routes/o.$associationId.tsx", "apps/web/src/features/identity/shell/settings-shell.tsx", "apps/web/src/features/identity/shell/site-header.tsx", "apps/web/src/features/identity/shell/settings-shell.test.tsx"]
est: M
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #98"]
---

# WN7 - Close the gaps found in the review of the settings area

> Written after the feature shipped, from PR #98. Commits: `fc95f39`.

## Why

Two majors of the review: a false «Заявку подано» after switching the kind of the form, and a newly approved person sent to «Немає доступу». [PRD](../PRD.md) AC-02, AC-07, AC-11; [SAD](../sad.md) §6.

## What

A change of kind drops the outcome, the refusal and the file, and detaches a late answer; the association route waits for the memberships; unknown addresses keep the header.

## Definition of Done

- [x] `settings-shell.test.tsx`: «a change of `kind` on /applications/new», «a person approved while the list of their memberships is cached empty».
- [x] `site-header.test.tsx` «stays on an unknown address, so a signed-in person has a way out».

## Notes

What was deferred is in PRD §8.

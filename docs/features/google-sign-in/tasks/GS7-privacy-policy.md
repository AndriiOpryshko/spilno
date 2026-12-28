---
id: GS7
title: "Publish the privacy policy Google asks for"
layer: docs
ao_layer: docs
context: identity
deps: [GS6]
acs: [AC-12]
adrs: ["0006"]
errors: []
files_hint: [docs/privacy.md]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #92"]
updated_at: "2026-12-28"
---

# GS7 - Publish the privacy policy Google asks for

> Written after the feature shipped, from PR #92, its code and the ADR below. Commits: `997cc61`.

## Why

Google publishes an OAuth app only with a privacy policy; unpublished, the storage consent expires after 7 days.
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-12.

## What

- [privacy.md](../../../privacy.md): what the sign-in and the Drive permission give. Later PRs extended it.

## Definition of Done

- [x] `docs/privacy.md` is on main and names `openid`, `email` and `drive.file`

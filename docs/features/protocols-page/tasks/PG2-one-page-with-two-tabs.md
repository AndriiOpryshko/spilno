---
id: PG2
title: "Keep protocols and their registry on one page"
layer: ui
ao_layer: web
context: governance
deps: ["PG1"]
acs: ["AC-01", "AC-02", "AC-03", "AC-08", "AC-09"]
adrs: ["association-onboarding 0007"]
errors: ["identity.association_disabled", "identity.session_required"]
files_hint: ["apps/web/src/features/governance/protocols/protocols-screen.tsx", "apps/web/src/features/governance/registry/registry-screen.tsx", "apps/web/src/features/governance/registry/signed-protocol-screen.tsx", "apps/web/src/features/governance/command-search.tsx", "apps/web/src/components/app-shell.tsx", "apps/web/src/routes/o.$associationId.protocols.index.tsx", "apps/web/src/routes/o.$associationId.registry.index.tsx", "apps/web/src/i18n/uk.ts", "apps/web/e2e/protocol-draft.spec.ts"]
est: L
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG2 - Keep protocols and their registry on one page

> Written after the feature shipped, from PR #110 and its code. Commits: `640d3cf`.

## Why

The menu had two entries for protocols ([AC-01, AC-02, AC-03](../PRD.md)).

## What

- Tabs «Усі» and «Підписані рішення» (`?tab=signed`) with one form; the search is kept in the page, not in the address.
- «Реєстр протоколів» leaves the menu and ⌘K; `/registry` redirects to the tab; the breadcrumb of a signed protocol leads there.

## Definition of Done

- [x] `protocols.test.tsx` «keeps the applied search and the typed text across a switch of tabs, neither in the address»
- [x] `registry.test.tsx` «leads the old address of the реєстр to the tab»
- [x] e2e step in `protocol-draft.spec.ts`; green in CI, not run locally (PR #110)

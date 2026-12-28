---
id: DL3
title: "Add the library operations to the live contract"
layer: wiring
ao_layer: wiring
context: governance
deps: []
acs: [AC-01, AC-07, AC-10, AC-14, AC-15]
adrs: []
errors: [identity.session_required, identity.board_only, identity.association_disabled]
files_hint: [services/core/api/openapi.yaml, services/core/internal/identity/guard.go, services/core/internal/identity/middleware_outside_io_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL3 - Add the library operations to the live contract

> Written after the feature shipped, from PR #95 and its commits: `ab19e87`.

## Why

Serves AC-01, AC-07, AC-10, AC-14, AC-15 of the [PRD](../PRD.md).

## What

`listDocuments`, `uploadDocument`, `getDocument`, `saveDocumentCard`, `confirmDocumentAmount` with generated code; handlers answered 501 until DL6. `identity.board_only` came to these operations with PR #100.

## Definition of Done

- [x] Contract and generated code landed in one commit (`ab19e87`)
- [x] The upload runs outside the guard's transaction: `middleware_outside_io_test.go`

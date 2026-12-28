---
id: DL4
title: "Model the card, its confirmations and the state of its sums"
layer: domain
ao_layer: domain
context: governance
deps: []
acs: [AC-05, AC-08, AC-10, AC-11]
adrs: ["0019"]
errors: []
files_hint: [services/core/internal/governance/domain/document_card.go, services/core/internal/governance/domain/document_card_test.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #95"]
updated_at: "2026-12-28"
---

# DL4 - Model the card, its confirmations and the state of its sums

> Written after the feature shipped, from PR #95 and its commits: `e96b632`.

## Why

Serves AC-05, AC-08, AC-10, AC-11 of the [PRD](../PRD.md); [ADR-0019](../../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md).

## What

Limits of the fields, every broken one named at once; a confirmation carried while the sum is unchanged; стан сум; the card a new version starts with.

## Definition of Done

- [x] States, one kopiyka off included: `TestDocumentCardAmountsState`
- [x] Confirmation kept or dropped: `TestDocumentCardConfirmationIsCarriedOrDropped`
- [x] Limits and the new version: `TestDocumentCardLimits`, `TestDocumentCardNewVersion`

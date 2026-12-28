---
id: DT2
title: "Keep the counterparty's ЄДРПОУ on a document card"
layer: domain
ao_layer: domain
context: governance
deps: [DT1]
acs: [AC-19]
adrs: ["0023"]
errors: []
files_hint: [services/core/internal/governance/domain/document_card.go, services/core/internal/governance/domain/document_reading.go, services/core/internal/governance/adapters/gemini/prompt.go, services/core/internal/governance/adapters/postgres/documents.go]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, d92c83d]
updated_at: "2026-12-28"
---

# DT2 - Keep the counterparty's ЄДРПОУ on a document card

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-19 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
An optional field of the card, offered by a reading, copied to a new version and to the parts of a split. Eight digits only; a refused number is repeated neither in the answer nor in the log.

Commits: `d92c83d`.

## Definition of Done
- [x] Seven and ten digits refused at `/counterparty_code` and not logged; kept by a confirmation and a new version - `TestCounterpartyCode`.
- [x] A reading and each part of a split carry it - `TestReadingCounterpartyCode`.
- [x] The rule in the domain - `TestDocumentCardCounterpartyCode`.

## Notes
The form field came with DT7.

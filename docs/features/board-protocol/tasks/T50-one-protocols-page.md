---
id: T50
title: "One page «Протоколи» with the search of the реєстр"
layer: "ports"
deps: ["T43", "T46"]
acs: ["AC-107", "AC-108", "AC-109", "AC-110", "AC-111", "AC-112", "AC-113", "AC-114"]
files_hint:
  - "services/core/api/openapi.yaml"
  - "services/core/internal/governance/"
  - "apps/web/src/features/governance/"
  - "apps/web/src/features/identity/shell/"
  - "apps/web/src/routes/"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
owner: "Andrii Opryshko"
estimate: "L"
status: "done"
---

# T50 — One page «Протоколи» with the search of the реєстр

## Why

The menu had two lists of protocols, «Протоколи» and «Реєстр протоколів». The product owner asked for one page, with the
search of the реєстр on the list of all protocols.

**Satisfies:** [PRD §5](../PRD.md) US-19, AC-107–AC-114.

## What

- **Contract and core:** `listProtocols` takes the filters of `searchRegistry`, except the exact `amount_kopiyky`, with the same validation (NUL bytes and invalid UTF-8 are refused too); `ListProtocols`
  and `MatchDocumentsByCard` ([data-model.md](../data-model.md) §Indexes). No migration.
- **Web:** tabs «Усі» and «Підписані рішення» (`/o/{id}/protocols?tab=signed`), one search form for both;
  `/o/{id}/registry` redirects; «Реєстр протоколів» leaves the menu and ⌘K.
- **Same-date warning:** «Новий протокол» asks the server for the chosen date (no limit of the 100 newest), says when that
  check failed, and never refuses (AC-109, AC-113).
- **Status filter:** «Статус» on «Усі», sent as the `state` parameter of `listProtocols` (AC-113).
- **No number for a withdrawn protocol:** `number` is null in `listProtocols` and `getProtocol`; `withdrawn_numbers`, its
  query and the gap rows are removed. Stored data is not changed (AC-114).

## Not here

- Writing `registry_entries`: [T29](./T29-lock-with-signed-copy.md).
- Searching computed sums and shares themselves.

## Definition of Done

- [ ] Each of AC-107–AC-114 has a test that fails without the change
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green

---
id: T140
title: "Keep a history of changes; mark the required fields of the split and the template form"
layer: "app"
deps: ["T139"]
acs: ["AC-50", "AC-51", "AC-52", "AC-53", "AC-54", "AC-55", "AC-56", "AC-57", "AC-58", "AC-59"]
files_hint:
  - "services/core/"
  - "apps/web/src/features/governance/"
  - "apps/web/src/routes/"
  - "docs/"
owner: "Andrii Opryshko"
estimate: "L"
status: "in_progress"
---

# T140 — Keep a history of changes; mark the required fields of the split and the template form

## Why

Nothing said who changed an account number or a document card, or what was there before.

**Satisfies:** [PRD §5](../PRD.md) US-12, AC-50..AC-59 and the 2026-12-28 amendment of AC-48 · **Blocked by:** [T139](./T139-mark-required-fields-in-the-remaining-forms.md)

## What

- `change_records` (live `00073`), `listChangeHistory`, the port identity and finance write through, the purge at start
  ([repo ADR 0010](../../../adr/0010-keep-the-history-of-changes-in-governance.md)).
- The tab «Історія» of «Налаштування».
- Required marks on the page numbers of a split and on the decision template form.

Not here: a purge job (needs the worker, board-protocol T14); the history on a hosted installation.

## Definition of Done

- [ ] Acceptance: The board, the ревізор and the admin of a self-hosted installation read who changed what, when, with the old and new values for 3 years, also of deleted documents; `mise run lint`, `mise run test` and `mise run e2e` are green.

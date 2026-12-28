---
id: T139
title: "Mark the required fields in the remaining forms"
layer: "ui"
deps: ["T137"]
acs: ["AC-49"]
files_hint:
  - "apps/web/src/features/identity/"
  - "apps/web/src/features/governance/"
  - "docs/"
owner: "Andrii Opryshko"
estimate: "S"
status: "done"
---

# T139 — Mark the required fields in the remaining forms

## Why

T137 marked the required fields of the first-run and settings forms only; a person should see them in the other forms too.

**Satisfies:** [PRD §5](../PRD.md) AC-49 and [board-protocol AC-98](../../board-protocol/PRD.md) · **Blocked by:** [T137](./T137-association-contacts-accounts-fund.md)

## What

- The filing and refiling form, the оператор's check, decision and disabling forms, the roster form.
- The «Новий протокол» and meeting dialogs, the document upload.
- Fixes from the review of 4c55e57: a reverted settings edit no longer hides a later save; Back keeps the tab; a blank fee asks for no date.
- A partly typed term end in the filing and roster forms is refused at its field; nothing is sent.

Not here: the document card, the amounts, the split window and the agenda item (after PR #105), and the decision template form of «Налаштування» (came with PR #105). [T140](./T140-history-of-changes.md) settles these.

## Definition of Done

- [ ] Acceptance: Every field the server refuses when empty is marked in the filing, operator, roster, new protocol, meeting and upload forms, and optional fields are not; `mise run lint`, `mise run test` and `mise run e2e` are green.

---
id: T137
title: "Keep the contacts, bank accounts, fund and managing company of the association"
layer: "app"
deps: ["T136"]
acs: ["AC-34", "AC-35", "AC-36", "AC-37", "AC-38", "AC-39", "AC-40", "AC-41", "AC-42", "AC-43"]
files_hint:
  - "services/core/"
  - "apps/web/src/"
  - "apps/web/e2e/self-hosted.spec.ts"
  - "docs/"
owner: "Andrii Opryshko"
estimate: "L"
status: "in_progress"
---

# T137 — Keep the contacts, bank accounts, fund and managing company of the association

## Why

[Repo ADR 0009](../../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md): what the association's decisions cite (contacts, accounts, the fund, the managing company and its agreement) has one place.

**Satisfies:** [PRD §5](../PRD.md) AC-34..AC-43 · **Blocked by:** [T136](./T136-set-up-the-association-in-the-browser.md)

## What

- `getAssociationRequisites` / `updateAssociationRequisites` (identity) and `getAssociationFund` / `updateAssociationFund` (finance), self-hosted only.
- The fee is one finance contract; `contracts.amount_period` (live `00064`..`00066`).
- A document the fund links cannot be deleted or split.
- «Контакти і рахунок ОСББ» and «Фонд і управляюча компанія» in «Налаштування».

Not here: the fund's wording in protocols and the counterparty's code on the document card belong to a later board-protocol task; printing belongs to board-protocol T27–T29; finance contracts get no screen of their own.

## Definition of Done

- [ ] Acceptance: The board and the admin of a self-hosted installation keep the association's contacts and bank account and its fund, managing company, agreement and monthly service fee, linked documents cannot be removed, and a hosted installation answers 404; `mise run lint`, `mise run test` and `mise run e2e` are green.

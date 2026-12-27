---
id: T137
title: "Keep the contacts, bank accounts, fund and managing company of the association"
layer: "app"
deps: ["T136"]
acs: []
files_hint:
  - "services/core/"
  - "apps/web/src/"
owner: "Andrii Opryshko"
estimate: "L"
status: "todo"
---

# T137 — Keep the contacts, bank accounts, fund and managing company of the association

## Scope

Not specified yet.

- Contacts of the association: phone, mail.
- Two bank accounts, IBAN and bank: the association's own and the fund's.
- The fund: one, not a legal entity, its money belongs to the co-owners.
- The managing company that services the fund's account and pays only after the board's written approval.
- The contract or addendum with it, kept both as a file in the library and as a record in finance, where the amount gets a period («на місяць»).

Not here: the fund's wording in protocols and the counterparty's code on the document card belong to a later board-protocol task; printing belongs to board-protocol T27–T29.

## Definition of Done

- [ ] Acceptance: The association's contacts, bank accounts, fund, managing company and its contract are kept as listed in the task's scope.

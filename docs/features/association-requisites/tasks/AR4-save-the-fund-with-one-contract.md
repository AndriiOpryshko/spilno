---
id: AR4
title: "Save the fund and keep its fee as one contract"
layer: app
ao_layer: app
context: finance
deps: [AR1, AR2]
acs: [AC-04, AC-05, AC-06, AC-08, AC-13]
adrs: ["0009"]
errors: []
files_hint: ["services/core/internal/finance/app/funds.go", "services/core/internal/finance/ports/ports.go", "services/core/internal/finance/adapters/postgres/funds.go", "services/core/internal/finance/adapters/postgres/queries/funds.sql", "services/core/internal/finance/adapters/postgres/queries/finance.sql"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["f539f36", "1102e4e"]
---

# AR4 - Save the fund and keep its fee as one contract

## Why

The fee must not be stored twice, and two saves at once must not make two contracts. Satisfies AC-04, AC-05, AC-06, AC-08, AC-13 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `FundService.Save`: holds the documents in ascending id order, locks the fund row, creates, updates or deletes the contract, saves the fund.
- `HoldDocument` is a port; the fund never reads a document.

Commits: `f539f36`, `1102e4e`.

## Definition of Done

- [x] Two saves at once: `TestConcurrentFundSavesMakeOneContract`.
- [x] Lock order and ruled-out documents: `TestFundSaveHoldsDocumentsInIDOrder`, `TestFundSaveDoesNotLookUpARuledOutDocument`.
- [x] Another association sees and changes nothing: `TestFundIsScopedToItsAssociation`.

## Notes

Review: documents were held in field order, which could deadlock with a delete and answer 500; fixed in 1102e4e.

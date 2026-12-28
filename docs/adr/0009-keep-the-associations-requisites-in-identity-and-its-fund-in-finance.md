---
status: accepted
date: 2026-12-27
---

# 0009 Keep the association's requisites in identity and its fund in finance

## Context and problem statement

An association that serves itself ([ADR 0007](0007-one-association-per-installation-by-default.md)) had no place for
its phone, mail and bank account, nor for the fund its general meeting set up: the fund's own account, the
contribution and, where the association works with one, the company that manages the building and, if that company
manages the fund, the addendum that lets it service the account and its monthly service fee. Board decisions cite all
of these. They touch three contexts: identity holds the association,
finance holds contracts, governance holds the document library.

## Decision drivers

- One fact is stored once.
- Money belongs to finance, with integer minor units and a currency.
- One association never sees another's data (RLS).
- A context imports another only through its `module.go`; no foreign keys across contexts
  ([board-protocol ADR-0014](../features/board-protocol/adr/0014-keep-board-protocol-in-governance-and-add-only-an-identity-context.md)).
- One developer: no new context unless the existing ones cannot hold the data.

## Decision outcome

Both parts apply only without `SPILNO_HOSTED=true`; with it the four operations answer
`404 identity.self_hosted_only`.

- **identity owns the association's requisites**: phone, mail, IBAN and bank in `association_requisites`, a new table
  with an RLS policy.
- **finance owns the fund**: its name, account and contribution per square metre a month, the managing company's name
  and ЄДРПОУ, the ids of the main contract and of the addendum, in `association_funds`. The primary key is
  `association_id`, so an association has exactly one fund.
- **Working with a company is a stored fact**, two flags on the fund row: `has_managing_company` and
  `company_manages_fund` (only with the first), both false until saved. An empty company cannot be told from «no
  company», and not every company manages the fund. The server refuses a value that a flag rules out; the database has
  no `CHECK` for it, because business rules live in the app.
- **The service fee is stored once, as a finance contract** (the company as counterparty, UAH, `amount_period = month`,
  `signed_at` = the addendum's date). The fund row holds only its `contract_id`. Saving the fund creates the contract,
  updates it under the same id, or deletes it when the fee and date are cleared. The fund row is locked for the save,
  so two saves at once make one contract.
- **`contracts.amount_period`** is `one_off` or `month`. The column is nullable and `NULL` reads as `one_off`, so the
  contracts that exist need no backfill.
- **Ids across contexts, no foreign keys, ports in both directions**, wired in `cmd/api`. finance asks governance
  whether a document is in the library and holds its row until the transaction ends. governance asks finance whether
  the fund links a document before it deletes or splits it, or deletes the справа that holds it.

### Consequences

- Good: each context keeps its own tables; no new context, tag, depguard rule or spec wiring.
- Good: a linked document cannot disappear under the fund.
- Bad: nothing records who changed an account number, or what it was before; the last save wins
  ([ADR 0008](0008-the-admin-configures-the-installation-in-the-browser.md)).

  > **Amended 2026-12-28** by [ADR 0010](0010-keep-the-history-of-changes-in-governance.md): the history of
  > changes keeps who, what and the replaced value.

- Bad: finance and governance now call each other. No package imports the other, but the pair must be wired in both
  directions: without the second call a linked document can be deleted.
- Bad: the IBAN rule is written twice, in `identity/domain` and `finance/domain`, because contexts share no domain
  code. A change to it must be made in both.
- Bad: clearing the fee and date deletes the finance record; what was agreed before is not kept.

  > **Amended 2026-12-28** by [ADR 0010](0010-keep-the-history-of-changes-in-governance.md): the history of changes keeps it.

- Neutral: a link is to one version of a document; uploading a newer version does not move it.
- Neutral: a monthly contract in EUR or USD carries the hryvnia equivalent of one month. The fund's contract is in
  UAH.

## Considered alternatives

- A new context for the association's profile or for funds: rejected, it costs the whole context wiring for two
  tables and still has to ask finance for the fee and governance for the documents.
- Columns on `associations`: rejected, that table has no RLS policy, so the id in the query would be the only guard of
  account numbers.
- Everything in identity: rejected, identity would hold money and a contract beside finance's.
- The fee stored both in the fund and in the contract: rejected, the two can disagree.
- Extracting справи and documents into their own context, which
  [board-protocol ADR-0014](../features/board-protocol/adr/0014-keep-board-protocol-in-governance-and-add-only-an-identity-context.md)
  foresees for the day finance cites documents: not needed. finance keeps an id and asks two questions through ports;
  it reads no document data and no transaction needs a shared table. Extract them when finance has to query or join
  documents.
- `contracts.funding_source`
  ([board-protocol ADR 0012](../features/board-protocol/adr.ao-architecture/0012-add-a-funding-source-to-finance-contracts-and-read-contracts-in-force-through-finance-module.md),
  deferred): not this. It says which fund pays a contract; this decision records the one fund and its agreement.

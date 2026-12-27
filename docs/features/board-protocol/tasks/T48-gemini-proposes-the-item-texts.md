---
id: T48
title: "Gemini proposes the texts of an agenda item"
layer: "ports"
deps: ["T46", "T47"]
acs: ["AC-26", "AC-84", "AC-85", "AC-86", "AC-87", "AC-88", "AC-89", "AC-90", "AC-91", "AC-92", "AC-93", "AC-94", "AC-95", "AC-96", "AC-97"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/cmd/api/main.go"
  - "services/core/internal/governance/"
  - "apps/web/src/features/governance/protocols/"
  - "apps/web/src/features/governance/documents/"
  - "apps/web/src/features/governance/settings/"
  - "apps/web/src/routes/"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
owner: "Andrii Opryshko"
estimate: "L"
status: "todo"
---

# T48 — Gemini proposes the texts of an agenda item

Task D of the order in [_epic.md](./_epic.md). [T46](./T46-protocol-page.md) and [T47](./T47-gemini-reads-a-document.md) are merged (#97, #99).

## Why

[ADR-0023](../adr/0023-propose-the-item-texts-from-documents-comment-and-template.md): a member of the board links documents, writes a line
of context and gets the item written as they would by hand, with sums that only come from cards.

**Satisfies:** [PRD §5](../PRD.md) US-17, AC-26, AC-84–AC-97 · **Replaces:** [T25](./T25-assistant-propose-draft.md),
[T39](./T39-ui-assistant-panel.md), the fact validator left of [T17](./T17-text-fragments-proposal-rules.md).

## Order of work

1. **Contract and migrations** (staged 35–39 in [data-model.md](../data-model.md), [delta](../contracts/openapi.yaml)), then `mise run gen`.
   Live numbers come after those of PR #103, which merges first: recheck before promoting. `createAssistantTurn`, `listAssistantTurns`,
   their schemas and stubs go; `assistant_turn_id` of an old slot value and the tables stay.
2. **ЄДРПОУ on the card**: column, contract, form, reading schema and prompt, split copies, text field `counterparty_code`.
3. **Three texts and computed values** without a model: domain, saving, «Перед PDF», «було / стало», unlinking and document deletion rules, the editor
   for each text, tokens for a computed sum and a percent, «не підтверджено» on them.
4. **Templates**: use cases, repository, page in «Налаштування».
5. **Proposal**: port `DecisionWriter`, the second request of `adapters/gemini`, its fake (`SPILNO_DEV_READER`), fact search in `domain`, the three
   steps in `app`, apply and reject.
6. **Web of the proposal**: picker and button with their (i), the block beside the text, remarks, other documents' sums, several questions, the model's questions with «Оновити пропозицію» (AC-97).

## Details

- Share: `round_half_up(base × part / whole)` in integers wide enough for the largest card sum (`math/big` or `bits.Mul64`; `BigInt` in the web).
  Table for both sides, invented: 1 000 000 kop × 400000/5000000 = 80 000; a case where the printed percent gives another kopiyka; an exact half; the largest sum.
- Terms are only `net`, `vat`, `total` of documents of the item, 1–20 of them.
- The texts avoid the gender of the speaker («Доповідач: …») and any case ending on an inserted name.
- `T17b` `RecommendAmount` is unused; the rule of AC-22 goes into the instruction, and the unused function is deleted if nothing calls it.
- The answer schema has no `maxItems` (Gemini refused one, T47); counts are checked in Go.
- The comparison test of T47 (`SPILNO_EVAL_DIR`) is the pattern for a hand-run quality check on invented cases: estimate, invoice, contract, act, two
  documents with different sums, a share, a counterparty and a file that give orders.

## Not here

- Number, PDF, sums in words, the vote table: task E. Building a computed sum by hand in the editor.
- A chat or a list of earlier proposals; proposing for the whole protocol at once.
- Checks that a document is newer than the meeting, or that two documents' sums agree.
- Contacts, bank accounts and the fund as data of the association (association-onboarding T137): until then their words live in a template.

## Definition of Done

- [ ] Each of AC-26, AC-84–AC-97 has a test that fails without the change
- [ ] The migrations run over a database with cards, readings and drafts; every earlier text reads as before
- [ ] A proposal changes no wording, card or revision before a person's press; two at once: one runs; the shared limit holds under concurrency
- [ ] An invented reference, a typed number, date, name and «без ПДВ» are each reported
- [ ] Orders in a file, card, comment or template text change neither the schema nor the allowed references (fake writer)
- [ ] Applying several questions is all or nothing, also with a concurrent edit, unlink or deletion
- [ ] A second association can neither see nor use a template, proposal or document; the ревізор sees and asks for nothing
- [ ] No text, comment, card value or provider message in logs, errors, traces or metrics
- [ ] Tests, e2e and CI use only the fake and invented documents
- [ ] Stories pass the a11y check; e2e covers template → documents → comment → proposal → save, and writing by hand with Gemini off
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green
- [ ] Before release, on the real API and with the owner's permission: the quality check above

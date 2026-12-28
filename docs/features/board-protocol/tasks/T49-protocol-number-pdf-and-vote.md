---
id: T49
title: "Number a protocol, make its PDF and vote on it"
layer: "ports"
deps: ["T46", "T48"]
acs: ["AC-100", "AC-101", "AC-102", "AC-103", "AC-104", "AC-105", "AC-106", "AC-30", "AC-31", "AC-32", "AC-41", "AC-05d", "AC-05e", "AC-42", "AC-44", "AC-64"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/cmd/api/"
  - "services/core/internal/governance/"
  - "services/core/internal/identity/module.go"
  - "apps/web/src/features/governance/protocols/"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
  - "docs/privacy.md"
owner: "Andrii Opryshko"
estimate: "L"
status: "review"
---

# T49 — Number a protocol, make its PDF and vote on it

Task E of the order in [_epic.md](./_epic.md). [T48](./T48-gemini-proposes-the-item-texts.md) is merged (#105); fixes from its
review may land meanwhile: whoever merges second merges `main` in.

## Why

[ADR-0024](../adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md): the board gets a finished PDF with the
sums it confirmed, votes on exactly that text in spilno, and signs it on paper.

**Satisfies:** [PRD §5](../PRD.md) US-18, AC-100–AC-106, AC-30–AC-32, AC-41, AC-05d, AC-05e · **Replaces:** [T26](./T26-poll-endpoints.md),
[T27](./T27-gdocs-renderer-adapter.md), [T28](./T28-ready-for-signing-print.md), [T40](./T40-ui-live-poll.md), the printing part of
[T41](./T41-ui-print-withdraw.md).

## Order of work

1. **Contract and migration** ([delta](../contracts/openapi.yaml), staged 41 in [data-model.md](../data-model.md), live `00072` or the next free number), then `mise run gen`.
2. **Number:** taken in `CreateProtocol` and every other path that opens a draft; `setProtocolNumber`; giving back on deletion; deletion rule of AC-44.
   Lock order everywhere: meeting, register, documents (by id), protocol.
3. **Sums in words:** `in_words` on `net`, `vat`, `total` and computed sums; Go and web from one table; the insert menu; the instruction and answer schema of T48.
4. **Layout:** a `ProtocolPrinter` port and `adapters/pdf` on `go-pdf/fpdf` with the embedded font. A port of the association's
   requisites, served by identity's `module.go` and wired in `cmd/api`.
5. **PDF and vote:** the three steps of ADR-0024 in `app`, poll repository, `startPollRound`, `castPollVote`, `returnProtocolToDraft`.
6. **Web:** number with «Змінити», the button with its (i), the PDF beside the vote (`DocumentPreview`), own vote and tally, «Повернути до формування» with a
   warning, earlier PDFs marked «недійсний». In готовий до голосування the texts are not editable. Labels: чернетка is «Формування», готовий до голосування is «Голосування».

## Layout

As in the mock-up the owner approved on 2026-12-27 (kept outside the repo; invented data only in tests):

- A4, margins 25/15/20/20 mm, 12 pt serif, page numbers in the footer.
- Name, ЄДРПОУ, address; phone, mail and account when filled. «ПРОТОКОЛ № N», «засідання правління», date and form.
- «Присутні члени правління (зайвих викреслити)»: the board on the date. Головуючий; «Секретар» as a blank line.
- «Порядок денний», then per item: «Розгляд», «Запропонував» (each left out when empty), a table «№ / Член правління / за, проти, утримався / Підпис»
  with blank cells, a line for the counts and «прийнято / не прийнято», «Вирішили» in bold.
- «Протокол підписують: <signers of the settings>» and a signature line per board member.
- A heading never ends a page; a table row is never split.

## Not here

- The signed scan and locking (T29), withdrawal (T30), the registry, notifying members about a vote, a deadline or an automatic result of the vote.
- A Google Doc, a changeable layout, printing the vote's result.

## Definition of Done

- [ ] Each AC above has a test that fails without the change
- [x] Two creations at once get different numbers; a number of another protocol, or on another protocol's voided PDF, is refused
- [x] Two presses at once make one `print_copies` row, one round and one referenced file; a card changed between the layout and the transaction answers 409 and leaves nothing
- [x] A failed upload or transaction leaves the protocol a чернетка with its number, and a repeat works
- [x] A later change of a card, the requisites, the settings or the board changes neither the PDF nor `poll_rounds.frozen`
- [x] The text of a PDF made in a test holds every part of the layout, Ukrainian letters and markup typed by a person as plain text; long texts and tables run over pages
- [x] Sums in words: 0, 1, 2, 5, 11, 21, 1000, 2000, 1 000 000, the largest card sum, kopiykas; the same table passes in Go and the web
- [x] A vote on behalf, outside the open round, by the ревізор or by the admin off the board is refused
- [ ] A second association sees no protocol, number, PDF or vote; no text, name, requisite or file name in logs, errors, traces or metrics
- [ ] The migration runs over a copy of a database with drafts without a number
- [ ] Stories pass the a11y check; e2e: new protocol → number changed → PDF → vote → return → second PDF with the same number → empty vote
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green
- [ ] Before release, with the owner's permission: one PDF on the real Drive

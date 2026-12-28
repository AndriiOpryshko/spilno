---
id: T49
title: "Number a protocol, make its PDF and vote on it"
layer: "ports"
deps: ["T46", "T48"]
acs: ["AC-100", "AC-101", "AC-102", "AC-103", "AC-104", "AC-105", "AC-106", "AC-115", "AC-116", "AC-117", "AC-118", "AC-30", "AC-31", "AC-32", "AC-41", "AC-05d", "AC-05e", "AC-42", "AC-44", "AC-64"]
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

[ADR-0024](../adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md): the board votes in spilno on a finished
text with the sums it confirmed, gets it as a numbered PDF, and signs it on paper.

**Changed 2026-12-28** (product owner): the number is given when the vote is finished, not at creation; the number, the date
and the order of numbers can be changed afterwards. The first build followed the old rules.

**Satisfies:** [PRD §5](../PRD.md) US-18, AC-100–AC-106, AC-115–AC-118, AC-30–AC-32, AC-41, AC-05d, AC-05e · **Replaces:** [T26](./T26-poll-endpoints.md),
[T27](./T27-gdocs-renderer-adapter.md), [T28](./T28-ready-for-signing-print.md), [T40](./T40-ui-live-poll.md), the printing part of
[T41](./T41-ui-print-withdraw.md).

## Order of work

1. **Contract and migration** ([delta](../contracts/openapi.yaml), staged 41 in [data-model.md](../data-model.md), live `00074`), then `mise run gen`.
2. **Number:** none at creation or deletion; the rules and lock order of ADR-0024; `finishPollRound`, `setProtocolNumber`,
   `setProtocolDate`, `getProtocolDateChange`, the renumbering list and its accept; one engine for every final PDF;
   finish, number, date and renumbering are outside-I/O operations of the identity guard.
3. **Sums in words:** `in_words` on `net`, `vat`, `total` and computed sums; Go and web from one table; the insert menu; the instruction and answer schema of T48.
4. **Layout:** a `ProtocolPrinter` port and `adapters/pdf` on `go-pdf/fpdf` with the embedded font. A port of the association's
   requisites, served by identity's `module.go` and wired in `cmd/api`.
5. **PDF and vote:** the steps of ADR-0024 in `app`, poll repository, `startPollRound`, `castPollVote`, `returnProtocolToDraft`.
6. **Web:** the preview beside the vote (`DocumentPreview`), own vote and tally, «Завершити голосування» with the warning about
   missing votes, in готовий до підпису «Змінити» for number and date with a warning (date: only what
   `getProtocolDateChange` reports), «Перенумерувати за датами» with old and new numbers, «Повернути до формування» with a
   warning, earlier PDFs marked «недійсний». Texts are not editable outside чернетка. Labels: чернетка is «Формування»,
   готовий до голосування is «Голосування», готовий до підпису is «Готовий до підпису».

## Layout

As in the mock-up the owner approved on 2026-12-27 (kept outside the repo; invented data only in tests):

- A4, margins 25/15/20/20 mm, 12 pt serif, page numbers in the footer.
- Name, ЄДРПОУ, address; phone, mail and account when filled. «ПРОТОКОЛ № N» (the preview: no number, and «ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ, НЕ ДЛЯ ПІДПИСУ» on every page), «засідання правління», date and form.
- «Присутні члени правління (зайвих викреслити)»: the board on the date. Головуючий; «Секретар» as a blank line.
- «Порядок денний», then per item: «Розгляд», «Запропонував» (each left out when empty), a table «№ / Член правління / за, проти, утримався / Підпис»
  with blank cells, a line for the counts and «прийнято / не прийнято», «Вирішили» in bold.
- «Підписи членів правління <name of the association>:» and a signature line per board member; the settings' «Хто підписує
  протокол» is not printed.
- A heading never ends a page; a table row is never split.

## Not here

- The signed scan and locking (T29), withdrawal (T30), the registry, notifying members about a vote, a deadline or an automatic result of the vote.
- A Google Doc, a changeable layout, printing the vote's result.

## Definition of Done

Only what the change of rules left as it was stays ticked.

- [ ] Each AC above has a test that fails without the change
- [x] No number in чернетка or voting; two finishes at once get different numbers; a number another protocol holds is refused
- [x] Two presses at once make one `print_copies` row, one round and one referenced file; a card changed between the layout and the transaction answers 409 and leaves nothing
- [x] A failed upload or transaction of any action that makes a PDF changes nothing, and a repeat works
- [x] A later change of a card, the requisites, the settings or the board changes neither the PDF nor `poll_rounds.frozen`
- [x] The text of a PDF made in a test holds every part of the layout, the preview mark on every page, Ukrainian letters and markup typed by a person as plain text; long texts and tables run over pages
- [x] Sums in words: 0, 1, 2, 5, 11, 21, 1000, 2000, 1 000 000, the largest card sum, kopiykas; the same table passes in Go and the web
- [x] A vote on behalf, outside the open round, by the ревізор or by the admin off the board is refused
- [x] Finish, a new number, a new date and renumbering behave as AC-115–AC-118; a return releases the number from both states
- [x] A second association sees no protocol, number, PDF or vote; no text, name, requisite or file name in logs, errors, traces or metrics
- [x] The migration runs over a copy of a database with drafts
- [x] Stories pass the a11y check; e2e: new protocol → preview → vote → finish → number changed → return → second preview → empty vote
- [x] `mise run lint`, `mise run test`, `mise run e2e` green (test and e2e in CI at 017ce49)
- [x] Before release, with the owner's permission: one PDF on the real Drive (2026-12-28)

---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0024 — Make the protocol PDF in the request, and open the vote with it

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Supersedes:** [ADR-0013](./0013-render-signing-copies-from-google-docs-templates.md)
- **Amends:** [ADR-0017](./0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md) (when a number is taken), [ADR-0009](./0009-track-draft-lifecycle-with-states-and-revision-numbers.md) (order of the states), [ADR-0011](./0011-store-decision-text-as-fragments-with-slot-placeholders.md) and [ADR-0020](./0020-bind-values-in-the-decision-text-to-document-cards.md) (sums in words)

## Context

The product owner first asked for an editable Google Doc, then, the same day, chose a PDF: a Doc can be edited past
spilno, so somebody would have to compare it with the text spilno holds; a PDF is not easily changed, so there is nothing
to compare. They also decided that the vote in spilno follows the finished protocol and that going back to forming
resets it, and that signatures stay on paper.

On 2026-12-28 the product owner changed the number rules before this shipped: a number is given when the vote is finished,
not at creation, and only protocols hold numbers. The text below is the current rule.

ADR-0013 renders through Google Docs in a worker. There is no worker, and without an editable Doc nothing needs Google
to lay out a page.

## Decision drivers

- What the board votes on and signs is exactly the text and sums spilno holds.
- A failure in the middle leaves no half-made protocol, second PDF row or second number, and no PDF that disagrees with its number.
- The layout can be checked in tests and CI, without Google.
- One developer: no new service.

## Considered options

1. **Lay the PDF out in Go** with `codeberg.org/go-pdf/fpdf` (MIT) and an embedded font.
2. **Google Docs**: upload a DOCX converted to a temporary Doc, export PDF, delete the Doc.
3. **A headless browser or Typst** next to the API.

## Decision outcome

**Chosen:** Option 1. Tried on 2026-12-27 with invented text: Ukrainian letters, justified paragraphs, bordered tables
and page breaks come out right, a two-page protocol takes well under a second and 40 KB. Option 2 takes four Google calls,
can leave stray Docs with the full text in the folder, and its look cannot be tested in CI. Option 3 adds a binary or a container.

Shape:

- **Start of the vote.** «Сформувати PDF і почати голосування» moves чернетка to готовий до голосування, stores the preview
  PDF and opens the next round. The preview has no number (`print_copies.number` is NULL, which is what a preview is) and
  every page says «ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ, НЕ ДЛЯ ПІДПИСУ». It is refused while «Перед PDF» has a blocking line.
- **End of the vote.** «Завершити голосування» moves it to готовий до підпису, all or nothing: the next number, the final
  PDF from the frozen content with the number and date, the round closed by who pressed, the preview void. Any current
  член правління may, missing votes do not block, no result is computed (assumption, 2026-12-28). T29 takes the signed
  scan from готовий до підпису.
- **Return.** «Повернути до формування» works from both states: closes the round, voids every PDF, releases the number
  (assumption, 2026-12-28).
- **Number** ([ADR-0017](./0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md) amended): held only by
  `protocols.number`. The next one is `max(first number of the settings, largest held + 1)`. `protocol_registers` stays
  as the row lock, its `next_number` is kept equal to that formula after every change. The first number is locked while
  any protocol holds a number. A withdrawn protocol holds none.
- **Changes after the vote** (only in готовий до підпису, each makes the final PDF again and voids the old one):
  - another free number;
  - another meeting date (time of day kept), a rare emergency action decided by the owner on 2026-12-28: never refused
    because of the board or the texts, the vote stays. `poll_rounds.frozen` is never rewritten, it is what the voters
    saw; the later date lives only in the meeting, and the final PDF is the frozen content plus the current number and
    meeting date. The date in the heading and every frozen piece whose value is the meeting date follow it; the board,
    головуючий, signature lines and typed text stay (assumption, 2026-12-28: the board and головуючий stay as voted, an
    inserted date follows). `getProtocolDateChange` tells the web what to warn about. During the vote neither the date
    nor the number changes, and a чернетка changes its date as before (assumption, 2026-12-28);
  - «Перенумерувати за датами»: a preview list, then the same list accepted. Numbers start at the settings' first
    number, ordered by meeting date, then by when the number was given (last transition to готовий до підпису), then id;
    signed protocols keep theirs and are skipped (provisional for the signed ones: the owner's answer «ні, відмови не буде» is an open point of [T29](../tasks/T29-lock-with-signed-copy.md); start and order are an assumption, 2026-12-28). A list that differs from the
    computed one is refused (`governance.renumbering_changed`). Affected numbers are cleared first, for
    `UNIQUE (association_id, number)`.
- **One engine for every final PDF** (finish, number, date, renumbering): read and check in a short transaction → lay out
  → upload to Drive outside any transaction → one transaction that takes the locks, checks that nothing relied on changed
  and writes everything → on any error remove the uploaded files (kept when the commit outcome is unknown). Lock order:
  meeting, register, documents (by id), protocols (by id). Everything that changes or orders numbers, the return from
  готовий до підпису and the save of the first number included, holds the register's lock.
- **A closed page lets the action finish.** Once the first transaction has read the plan, the rest runs detached from
  the request: 3 minutes for all the uploads of an action, 30 s for the recording transaction, one 30 s limit for the
  removal of all its files. On the request's context a client that left (or the server's 60 s read timeout) would lose
  the answer about a file Drive did store, and a long renumbering would always roll back.
- **In the request, no worker.** The preview follows the same steps; its transaction locks the protocol at its revision
  and the linked documents, builds the content again and compares it with what was laid out. A difference or a lost race
  answers 409 and removes the uploaded file. Opening the vote does not raise `protocols.revision`: the state check under
  the protocol's lock and the unique keys (protocol and revision of a copy, protocol and number of a round) keep a second
  press from making a second copy. Finishing, the return and each change after the vote raise it;
  `poll_rounds.protocol_revision` stays the revision voted on.
- **Frozen content.** `poll_rounds.frozen` holds everything printed: the association's name, code, address, phone, mail
  and account, date, form, board, головуючий, and the three texts of every item with their values, plus the card revision
  behind each value. T29 builds the signed snapshot from it. The contract does not return it: the page shows the PDF.
- **Signature block:** «Підписи членів правління <name of the association>:» and a line per board member. The setting
  «Хто підписує протокол» is not printed.
- **Voting** uses the tables and domain of T04 and T18. AC-41 stands: the vote is an internal poll, the paper is
  signed at the meeting, so the PDF carries blank fields and no result.
- **Sums in words** are a flag on a sum in the text (`in_words`), written by spilno in Go and in the web from one shared
  table of cases. The model may only set the flag, when the template or the comment asks.
- **Font:** Liberation Serif (SIL OFL 1.1), regular and bold, embedded with its licence.
- **Drive:** `spilno/Протоколи/Протокол від <date>/`, found again by a private property with the protocol's id and not
  renamed. The preview is `Проєкт протоколу від <date>.pdf`, the final one `Протокол № <number> від <date>.pdf`. A voided
  PDF stays there; only spilno marks it void.

## Consequences

**Positive**
- No Google Docs, template, worker, job polling or stray copy; Drive is only the storage, as for any document.
- The file has a sha256 and moves with the other files when the storage account changes.
- Rule «Drive ids never leave the API» keeps no exception.

**Negative**
- The layout changes only with a release.
- One more Go dependency and about 760 KB of fonts in the binary.
- A process killed between the upload and the transaction leaves an unreferenced PDF in the folder, and so may an upload that runs out of its limit after Drive stored the file. Nothing in spilno points at it.
- A released number can appear on two PDFs: a void copy of one protocol and the current one of another.
- PDFs of one protocol can have the same name in Drive; the later one is current.

## Links

- PRD: [PRD.md](../PRD.md) US-18, AC-100–AC-106, AC-115–AC-118, AC-30–AC-32, AC-41, AC-05d, AC-05e
- Task: [T49](../tasks/T49-protocol-number-pdf-and-vote.md)

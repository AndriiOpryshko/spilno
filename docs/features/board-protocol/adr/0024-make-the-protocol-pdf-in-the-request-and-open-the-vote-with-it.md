---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-27"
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
resets it, that signatures stay on paper, and that a number is given at once and can be changed by hand.

ADR-0013 renders through Google Docs in a worker. There is no worker, and without an editable Doc nothing needs Google
to lay out a page.

## Decision drivers

- What the board votes on and signs is exactly the text and sums spilno holds.
- A failure in the middle leaves no half-made protocol, second PDF row or second number.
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

- **One action, «Сформувати PDF і почати голосування».** It moves чернетка to готовий до голосування, stores the PDF and opens the next
  round. It is refused while «Перед PDF» has a blocking line. `ready_for_signing` stays in the schema and is no longer
  reached; T29 will accept the signed scan from готовий до голосування and close the round.
- **In the request, no worker:** read and check → lay out → upload to Drive outside a transaction → one transaction that
  locks the protocol at its revision and the linked documents, builds the content again and compares it with what was laid out, and writes
  `files`, `print_copies`, `poll_rounds` and the transition. A difference or a lost race answers 409 and removes the uploaded file.
  The unique key on protocol and revision keeps a second press from making a second copy.
- **Frozen content.** `poll_rounds.frozen` holds everything printed: the association's name, code, address, phone, mail
  and account, date, form, signers, board, головуючий, and the three texts of every item with their values, plus the
  card revision behind each value. T29 builds the signed snapshot from it. The contract no longer returns it: the page shows the PDF.
- **Number** ([ADR-0017](./0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md) amended): taken from
  `protocol_registers` under its row lock when a protocol is created, and changeable by hand in чернетка. A number is
  free when no other protocol has it and no PDF of another protocol, voided ones included, carries it. The next one is
  `max(next_number, largest used + 1)`; changing the last number recounts from the largest used one, so a typo like 3400 does not stick. Deleting a never-printed draft with the last number gives it back; another leaves
  a gap that can be entered by hand. A draft made before this change takes a number with its PDF.
- **Voting** uses the tables and domain of T04 and T18. AC-41 stands: the vote is an internal poll, the paper is
  signed at the meeting, so the PDF carries blank fields and no result.
- **Sums in words** are a flag on a sum in the text (`in_words`), written by spilno in Go and in the web from one shared
  table of cases. The model may only set the flag, when the template or the comment asks.
- **Font:** Liberation Serif (SIL OFL 1.1), regular and bold, embedded with its licence.
- **Drive:** `spilno/Протоколи/№ <number> від <date>/`, found again by a private property with the protocol's id.
  Files are named `Протокол № <number> від <date>.pdf`. A voided PDF stays there; only spilno marks it void.

## Consequences

**Positive**
- No Google Docs, template, worker, job polling or stray copy; Drive is only the storage, as for any document.
- The file has a sha256 and moves with the other files when the storage account changes.
- Rule «Drive ids never leave the API» keeps no exception.

**Negative**
- The layout changes only with a release.
- One more Go dependency and about 760 KB of fonts in the binary.
- A process killed between the upload and the transaction leaves an unreferenced PDF in the folder. Nothing in spilno points at it.
- Numbers are given to drafts, so an abandoned draft in the middle can leave a gap.
- Two PDFs of one protocol have the same name in Drive after a return to чернетка; the later one is current.

## Links

- PRD: [PRD.md](../PRD.md) US-18, AC-100–AC-106, AC-30–AC-32, AC-41, AC-05d, AC-05e
- Task: [T49](../tasks/T49-protocol-number-pdf-and-vote.md)

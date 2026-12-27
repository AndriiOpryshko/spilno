---
id: T47
title: "Gemini reads a document and fills the card form"
layer: "ports"
deps: ["T45", "T46"]
acs: ["AC-69", "AC-70", "AC-71", "AC-72", "AC-73", "AC-74", "AC-75", "AC-76", "AC-77", "AC-78", "AC-79", "AC-80", "AC-81", "AC-82"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/.golangci.yml"
  - "services/core/cmd/api/main.go"
  - "services/core/internal/platform/config/"
  - "services/core/internal/governance/"
  - "infra/vps/compose.yaml"
  - "infra/vps/.env.example"
  - "apps/web/src/features/governance/documents/"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
owner: "Andrii Opryshko"
estimate: "L"
status: "done"
---

# T47 — Gemini reads a document and fills the card form

Task C of the order in [_epic.md](./_epic.md). [T45](./T45-document-library-and-card.md) and [T46](./T46-protocol-page.md) are merged (#95, #97).

## Why

[ADR-0021](../adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md): typing a card by hand is
the slow part, and a value of a model may reach a protocol only after a person accepted it.

**Satisfies:** [PRD §5](../PRD.md) US-16, AC-69–AC-82 · **Replaces:** [T24](./T24-gemini-textmodel-adapter.md).
Nothing of [T14](./T14-river-worker-jobs.md) is needed: reading runs in the request.

## What

- **Migrations** (staged 31–33 in [data-model.md](../data-model.md)): `document_readings` with RLS,
  `document_card_revisions.reading_id`, its index built concurrently. Deleting a document or a справа deletes the
  readings after the card revisions. A new version copies no `reading_id`.
- **Contract**: `readDocument`, `DocumentReading`, `reading` and `reading_available` on the detail, `reading_id` on the
  card and its input, from the [delta](../contracts/openapi.yaml); then `mise run gen`. In the live spec the 403 is
  `MemberOrDisabled`, and a reading also answers 409 `drive_not_connected`. The five codes of a reading are in `ErrorRegistry`.
- **Core**: the `DocumentReader` port, its fake, `adapters/gemini` with the prompt and the schema, the depguard rule; the
  three steps of ADR-0021 in `app`; the check of a proposal and the reading of a printed sum in `domain` (table tests:
  `51 300,00`, `51300.00`, `51,300.00`, a non-breaking space, `1.234`, letters, a negative one). A `reading_id` that is
  not a successful reading of this version is a 422 at `/reading_id`.
- **Configuration**: `GEMINI_API_KEY` and `GEMINI_MODEL` in `config`, `compose.yaml` and `.env.example`.
  `SPILNO_DEV_READER=true` swaps in the fake for e2e; it is not passed through on a server and is refused together with a key.
- **Web**: «Заповнити з документа» with its (i) above the fields; the window «Замінити всі / Лише порожні» when fields
  are filled; the fields locked while reading; the mark «Заповнила модель»; the reason of an empty sum; the offer of a
  reading that was never saved. `toInput` carries `reading_id`, so the sum window of a protocol keeps it.
- **Sums on the form**: the three amounts are one group. A printed ПДВ equal to a sixth of the total with no printed
  «Без ПДВ» opens as «У сумі є ПДВ 20%», with «Без ПДВ» shown; anything else opens «Ввести вручну» as printed.
- **Comparison**: a test in `adapters/gemini` that runs only with `SPILNO_EVAL_DIR` set: the same adapter and the same
  checks over a folder outside the repository. It prints counts, tokens and times, never a value or a file name;
  details go into that folder.
- **Sketch**: view `v-document` of `spilno-release/03-screens.html` (outside the repo); its three confirm buttons are
  outdated, AC-49 wins.

## Added 2026-12-27 (product owner, after trying it with a real file)

A file with several documents, [ADR-0022](../adr/0022-split-a-file-with-several-documents-by-pages.md), AC-78–AC-82.

- **Reading**: the schema of the answer becomes a list of documents with pages. One document behaves as before.
- **Migration** 34, a new goose file: 00059–00061 already ran on the stand and are not edited. Every place that deletes
  readings deletes their parts first.
- **Contract**: `splitDocument`, `parts` and `page_count` on `DocumentReading`, the code `governance.document_not_splittable`
  (already in `ErrorRegistry`).
- **Core**: a port that counts and cuts pages, its pdfcpu adapter and a depguard rule; the use case in the order of the ADR.
- **Web**: the offer with the found documents, their editable pages and the preview beside them; hints on (i); after the
  split one window with every new card, filled and not saved, and one press that saves them and confirms their sums.
- **Prompt**: the term goes to `due_text` and not into `subject`. The first real reading put «Строк виконання: 10 днів»
  into the subject and left the term empty.

- [x] Each AC-78–AC-81 has a test that fails without the change
- [x] A failure at any step leaves the original whole and no stray file or document; two splits at once: one succeeds
- [x] A split and a concurrent link, new version, card save or protocol change: nothing is lost or left dangling
- [x] A damaged, encrypted or hostile PDF is refused in bounded time; ranges out of the file and gaps are a 422
- [x] A second association can neither split nor see parts
- [x] AC-82: the window works for two and more documents, on a phone and by keyboard, with names and announcements for a
  screen reader (axe and tests; not tried with a real one)
- [x] AC-82: a partly refused press names what is saved, keeps the typed text, and the next press sends only the rest
- [ ] Before release, on the real API: a photo close to 20 MB (ADR-0021) and a damaged or locked PDF
- [x] A request Google refuses for its own shape is not shown as an unreadable file

## Not here

- Reading right after an upload, several files at once, reading in the background.
- Computing or correcting a printed sum; currencies other than UAH; filling «Ваш опис».
- Proposing the decision text: task D. A screen of spending or of past readings.

## Definition of Done

- [x] Each AC-69–AC-77 has a test that fails without the change
- [x] The migrations run over a database that holds cards; the cards are unchanged
- [x] A second association can neither read a document, nor see a reading, nor save a card with its `reading_id`
- [x] Two readings of one version at once: one runs. The 101st reading of a day is refused, also when two arrive together
- [x] A document deleted, replaced or edited while it is being read: nothing is overwritten, no row is left behind
- [x] A document whose text orders the model to change a sum has its answer pass the same checks (fake reader)
- [x] An import of the SDK outside `adapters/gemini` fails lint
- [x] A test proves that an SDK error text, an answer and a file name do not reach the log
- [x] Tests, e2e and CI use only the fake and invented documents
- [x] Stories pass the a11y check; e2e covers upload → read → save → confirm, and manual entry with reading off
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green

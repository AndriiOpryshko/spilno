---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0025 — Keep samples of items and the protocol's layout as text with named variables, and preview the real PDF

- **Status:** Accepted
- **Date:** 2026-12-28
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0023](./0023-propose-the-item-texts-from-documents-comment-and-template.md) (what a template is, one more request to the model, how its facts are reported), [ADR-0024](./0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md) (the layout is no longer fixed in the program)

## Context

A template of ADR-0023 is a name and a hint. The product owner, 2026-12-28: it does not help enough; he wants a text shaped like
a real protocol, written by hand or made from an example, and wants to see the whole protocol, vote table included, while the texts are written.

His answers of the same day: both the questions and the layout itself (header, headings, order, signatures) are samples;
several layouts, one of them the default; a button makes the sample from an example with the model and puts it into a large field he edits;
facts of the example are replaced before anything goes to Google, by variables with clear names, not by blanks; after the first draft of this ADR: tables inside the text, scans too, a sample from each question of an example, the original may be kept beside it; the old templates become samples;
the preview stands beside the text and is a tab on a phone; it is refreshed after a ready answer, not word by word.

His 33 paper protocols (outside the repository) show: one layout for all of the board's own; no table inside an item in 32 of them, lists are plain lines; some hold several questions of different structure;
a simple search by form split 29 of 33 files into their parts and found sums, dates, numbers and companies. The subject of the work and the reason have no form to search by.

## Decision drivers

- An old number of an example never gets into a new protocol unnoticed.
- The preview is what will be voted on, not something similar.
- A protocol already voted on never changes its look.
- Names and sums of an old protocol do not go to Google unless a scan leaves no other way and the person agrees each time.

## Considered options

Layout: **(1)** text with named variables, read by the printer of ADR-0024; **(2)** the uploaded `.docx` as the layout, filled and converted; **(3)** a visual editor of blocks.

Preview: **(a)** the PDF of the same printer with coloured marks; **(b)** the same protocol again in HTML.

Example: **(i)** spilno replaces the facts, a person looks, the model gets the rest; **(ii)** the whole text goes to the model; **(iii)** no model.

## Decision outcome

**Chosen:** 1, a and i. 2 needs a converter beside the API and lets a file bring its own content. 3 is far more to build for the same result.
b is a second copy of the rules that drifts. ii sends names and old sums. iii leaves the subject and the reason to be marked by hand; it stays possible, since any text can be typed or pasted.

**Variables.** `{назва}`: Ukrainian letters, digits and `_`, at most 40 characters. Two closed lists and free names:

- of the layout, filled by spilno: `{назва_осбб}`, `{реквізити}`, `{номер_протоколу}`, `{дата_засідання}`, `{форма_засідання}`, `{список_присутніх}`, `{головуючий}`,
  `{порядок_денний}`, `{підписи}`, and between `{початок_питання}` and `{кінець_питання}`: `{номер_питання}`, `{назва_питання}`, `{розгляд}`, `{запропонував}`,
  `{таблиця_голосування}`, `{вирішили}`;
- of an item's sample, naming a value of a card: `сума`, `сума_без_пдв`, `пдв`, `номер`, `дата` with the kind of document (`_рахунка`, `_договору`, `_акта`, `_кошторису`, `_документа`),
  `{постачальник}`, `{код_постачальника}`, `{частка_суми}`, `{відсоток_частки}`, `{номер_підстави}`, `{дата_підстави}`, `{доповідач}`, `{дата_засідання}`;
- any other name in an item's sample is free, such as `{причина}`: the model fills it from the documents and the comment, or leaves «___» and may ask.

**Sample of an item** is `decision_templates` with three more texts (розгляд, запропонував, вирішили). The old context becomes an optional note; areas and the basis document stay.
Existing rows are samples without texts and work as before. The interface says «зразок», the code keeps `template`.

A sample travels in the request as data. The model puts references (`{D1.total}`) where the variables stand. The parser of ADR-0023 does not change: a variable left in an answer is a bad reference,
so it becomes «___» and is reported. A fact that comes from a sample or its note is highlighted in the proposal like one found nowhere, with the words «зі зразка»; before, it was only listed.

**Layout** (`protocol_layouts`): a name and one text, at most 10 per association, at most one the default. The standard layout is part of the program, is always there and is the default until another is chosen.
Markup: `**жирний**` and `>>по центру<<` for a line; an unpaired mark is plain text; markup in a value or an item's text is never read. Sizes follow what a line holds (number, requisites), so there is no markup for them.
Paragraphs are parted by an empty line, and one whose `{розгляд}` or `{запропонував}` is empty is left out with its heading.
`{розгляд}`, `{запропонував}` and `{вирішили}` stand alone on their line; `{номер_протоколу}` prints «№ 34», and nothing before there is a number. A line's size follows from what it holds (`{номер_протоколу}` 14 pt, `{реквізити}` 10 pt, the rest and table cells 12 pt), the gap above it from what it and its neighbours hold and whether an empty line stands before it.
Refused on saving, all reasons at once: an unknown variable; a missing `{назва_осбб}`, `{номер_протоколу}`, `{дата_засідання}`, `{список_присутніх}`, `{порядок_денний}`, `{підписи}`, item block, `{назва_питання}`, `{запропонував}`,
`{таблиця_голосування}` or `{вирішили}`; an item's variable outside the block or another one inside it; a table, list or block that stands twice or shares its line. Outside the text, always by spilno: page numbers, the preview's «ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ…», the columns of the table.
The printer has one path: it reads the standard layout as any other, and that gives the pages ADR-0024 gave.

A чернетка names its layout or follows the default. The start of the vote copies the text of the layout into `poll_rounds.frozen`; every later PDF of that vote uses the copy. A frozen content without one, made before this, is printed with the standard layout as it was then. Deleting a layout moves its чернетки to the default. Changes of samples and layouts are recorded in the history of [repo ADR 0010](../../../adr/0010-keep-the-history-of-changes-in-governance.md).

**Facts typed in a sample or a layout.** On saving, spilno searches the text as in ADR-0023 (numbers, dates, companies) and for names of people (three words with a patronymic, a surname with initials).
What it finds is listed, and only a second press saves it. In the preview they stay marked.
Of a sample of an item the name and the note are searched too, since the name becomes the item's; a change asks again only when the name, the note or a text changed. A variable in the name is «___» in the item's name, and typed facts of the name are marked in the preview while the sample exists.
A name of a person held by any sample sent is reported in a proposal in its other case forms too, by the beginning of each word; a name that changes inside («Швець», «Шевця») slips. An address or a decision's date may be meant to stay, so they are not forbidden.

**Tables in a text** (an item, a sample, a layout). Neighbouring lines that start and end with `|` and have at least two cells are a table, the first line its heading:
`| Рахунок | Сума |`. The bars are typed text and the cells hold ordinary fragments, so sums in them are values of cards or computed ones, and «Перед PDF», the search for facts, the ban on removing a used document and the storage work unchanged.
A bar inside a value never makes a cell. The printer, the preview and the screen draw the lines with borders, equal columns and the heading repeated on a new page; at most 8 columns, more are printed as plain lines. The editor has a button that inserts one. The model may write such lines when the sample or the comment has or asks for a table.
A table has as many columns as its longest row, shorter rows filled with empty cells; its heading is bold; only typed line breaks part its rows; a content frozen without a layout has none.

**From an example.** Two ways in, one way out:

1. *With text*: a `.docx`, a PDF with text, or pasted text. spilno takes the text out and replaces the facts by variables; no Google, nothing stored. A `.docx` is read in the API: `archive/zip` and `encoding/xml` open only `word/document.xml`, at most 10 MB,
   5 MB of that part unpacked and counted while reading, 1,000 entries, 100,000 characters; its tables become `|` lines; relations, macros, pictures and embedded files are never opened. The text of a PDF is taken out in the browser by the library of the preview and sent to our API as text.
   The answer lists each fact with its variable. The person sees the exact text that will go, puts a fact back or replaces more, and presses; only that text goes to Gemini.
2. *Scan or photo*: PDF without text, JPEG or PNG, at most 20 MB. Its facts cannot be replaced before it is read, so the whole file goes to Gemini, names, signatures and sums included. The screen says exactly this and needs its own press each time. The model is told to put variables in place of the facts.

The answer of either is at most one layout and one sample per question; questions of the same structure come once. spilno runs its own search over it: a fact that was not in the sent text, and for a scan every fact left, is reported, and so is an unknown variable of a layout.
The texts stand in editable fields; the person unticks what is not needed and one press saves the rest, each as a sample of its own. Nothing is saved before that.

**The original** is kept beside what was made from it: with the press that saves, the file goes to the Drive folder as other files do, and the samples and the layout name it (`example_file_id`). It is only shown and downloaded, never read again or sent anywhere. The person can untick keeping it or remove it later; it goes to the Drive trash when nothing names it. If keeping it fails, the samples stay saved and the screen offers to try again.

Compositions share the limit of 100 readings and proposals in 24 hours. They are counted in `sample_compositions`: who, when, outcome, tokens; no text.

**Several samples in a protocol.** «Додати питання» may take several samples: each becomes an item of its own, in the chosen order, with the sample's name and the sample already picked for its proposal (`agenda_items.template_id`). Its texts stay empty until written or proposed, so no variable gets into a protocol.

**Preview** is the printer's PDF of the current чернетка, made on each request and stored nowhere: no number, no Drive, no vote, no change of a revision. It prints what ADR-0024 refuses to vote on: an empty text, «___», an unconfirmed sum.
Marks are colour under the text and a line in the margin, never extra words, so lines and pages break as in the PDF of the vote. Marked: an unconfirmed or missing value, «___», a fact typed in the layout, and with the switch on the offered proposals, put in place of the saved texts with «пропозиція» in the margin.
It is refreshed after a save and after a ready proposal. Unsaved typing is not in it, and the screen says so.

**Shown with `pdfjs-dist`**, loaded only with the preview. The frame used for documents starts at page one after each refresh, and phones show a PDF in a frame badly or not at all. The library draws the pages, keeps the place and gives the text to a screen reader. Its worker is served from our own origin.

## Consequences

**Positive**
- One text shows the whole shape of a protocol, and changing it needs no release.
- The preview cannot disagree with the PDF: the same code makes both.
- Names and sums of old protocols with text stay in spilno unless a person leaves them in.

**Negative**
- The search for names goes by form: an unusual one stays in the text. The person has to read what is sent, and the screen says so.
- A scan goes to Google whole, with names and signatures.
- An old `.doc` has to be saved as `.docx` or PDF first: neither spilno nor the model reads it.
- Columns of a table are equal; their widths cannot be set.
- A layout can be made ugly or legally thin; spilno guards only that the parts are there.
- The default changes also the чернетки that follow it.
- One more web dependency, about 550 KB compressed, on the protocol page and in the settings.

**Neutral**
- A preview costs a page layout per refresh, well under a second for two pages (ADR-0024).

## Links

- PRD: [PRD.md](../PRD.md) US-20, AC-119–AC-135, AC-87, AC-90, AC-91, AC-94
- Data model: [data-model.md](../data-model.md) `decision_templates`, `protocol_layouts`, `sample_compositions`
- Task: [T51](../tasks/T51-samples-layout-and-preview.md)

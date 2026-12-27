---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-27"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0022 — Split a file that holds several documents by pages

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0021](./0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md) (one answer may describe several documents)

## Context

The product owner photographed an invoice and an estimate into one PDF. A library document has one card, one confirmed
sum and one line of versions ([ADR-0019](./0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md)),
and a protocol names a document. A model that expects one document may mix the number of one with the sum of the other.

Product owner, 2026-12-27: split the file and fill both; delete the original; do it in the same pull request as reading.

## Considered options

1. **Cut the PDF by pages into separate library documents.**
2. **Several cards on one document.** Every reader of a card, and every link from a text, would need to say which one.
3. **Several documents over one stored file with a page range.** No cutting, but a download, a preview and a deletion
   would each need to know about ranges and shared files.

## Decision outcome

**Chosen:** Option 1: after the split nothing else in spilno has to know that the file was one.

Shape:

- **One request.** The answer is a list of documents, each with its first and last page and its fields. One document
  works as before. With two or more the form is not filled; they are kept as `document_reading_parts` and offered for a split.
  Beside two that were read, a document found but not read is offered too, with its pages and no values, so that its
  pages do not end up in another document.
- **A person decides.** They see each document with its pages and can move the borders. Every page belongs to at least
  one document; two documents on one sheet both take that page. Ranges are checked against the real file in Go.
- **Values.** A new document whose pages stayed as proposed gets the values as its own successful reading, so its card
  opens like any other reading: nothing is saved or confirmed. A document with moved borders, or one that was not read, gets none and can be read again.
  A copied reading counts towards the daily limit, and the readings of the original stop counting with it; a split
  calls no model, and the monthly cap covers the rest (ADR-0021).
- **One window after the split** (product owner, 2026-12-27, after trying it: «в одному вікні підтвердити оби два документа»).
  It shows every new card with its pages; one press saves them and confirms their sums. It uses the operations of one
  document: for each, `saveDocumentCard`, then `confirmDocumentAmount` with the revision that save returned, so only
  what the person saw is confirmed. It is not one transaction: the documents are independent, a refusal stays at its
  document, and the next press reads from the cards what is left. A joint endpoint would add a second way to save a card.
- **Order.** The new files are stored first; then one transaction locks the original, creates the documents, moves the
  links and deletes the original; then its file goes to the Drive trash. If the transaction fails, the new files are removed.
- **Protocols.** An item of a чернетка that rests on the original rests on all the new documents instead, through the
  protocol's revision guard. A split is refused while its text holds a value of the original, or a protocol outside чернетка uses it.
- **Not split:** a photo (there is nothing to cut) and a document with earlier versions (its history belongs to one document).
- **Library.** `github.com/pdfcpu/pdfcpu` v0.16.4 (2026-10-27, Apache-2.0, pure Go), behind a port, imported by one
  adapter (depguard). Tried on the owner's file: 2 pages, 19.5 MB, 13 ms a page, pages unchanged. It parses an untrusted
  file, and a small one can take gigabytes, which ends a Go process whatever its deadline. So each file is parsed in a
  child process, the same binary run again: 768 MB (on Linux), 10 seconds, no environment and so no keys, one at a time.
  However the child ends, unless well, the file is unreadable and the API goes on.
- **What a new file keeps.** The library copies everything a kept page refers to, so before cutting, links, bookmarks,
  form definitions, metadata, attached files and unused shared resources are dropped and the other pages are emptied:
  a new file keeps what draws its pages, nothing of the others. A layer hidden in the original stays hidden. A file
  with a form whose filled values only the form's definition draws is refused rather than cut without them.

## Consequences

**Positive**
- Each document has its own file, card and confirmed sum; the same sum is not counted twice.

**Negative**
- A new dependency that parses uploaded files; the server needs up to 768 MB free for a moment.
- The card of the original, if a person had saved one, is deleted with it; the window says so.
- A wrong border is found only by a person who looks at the pages. The original can be restored from the trash for 30 days.

## Links

- PRD: [PRD.md](../PRD.md) US-16, AC-78–AC-82 · Task: [T47](../tasks/T47-gemini-reads-a-document.md)
- Data model: [data-model.md](../data-model.md) `document_reading_parts`

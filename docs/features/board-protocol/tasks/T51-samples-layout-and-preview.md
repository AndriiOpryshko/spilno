---
id: T51
title: "Samples of items and of the layout, and a preview of the whole protocol"
layer: "ports"
deps: ["T48", "T49"]
acs: ["AC-119", "AC-120", "AC-121", "AC-122", "AC-123", "AC-124", "AC-125", "AC-126", "AC-127", "AC-128", "AC-129", "AC-130", "AC-131", "AC-132", "AC-133", "AC-134", "AC-135", "AC-87", "AC-90", "AC-91", "AC-94"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/internal/governance/"
  - "apps/web/src/features/governance/settings/"
  - "apps/web/src/features/governance/protocols/"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
  - "docs/privacy.md"
owner: "Andrii Opryshko"
estimate: "L"
status: "todo"
---

# T51 — Samples of items and of the layout, and a preview of the whole protocol

**Code starts only after T49 (PR #109) is merged:** the preview and the layouts change its printer. The change history (PR #112) also touches
templates: whoever merges second merges `main` in and gives layouts their history records. One PR, product owner's choice of 2026-12-28.

## Why

A template that is a hint does not show what the protocol will look like
([ADR-0025](../adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md)).

**Satisfies:** [PRD §5](../PRD.md) US-20, AC-119–AC-135, and the changed AC-87, AC-90, AC-91, AC-94.

## Order of work

Each step is a commit that builds and passes.

1. **Preview.** `Print` takes marks; `previewProtocol` builds the content of a чернетка as `startPollRound` does, without its refusals and with the offered proposals when asked; the page shows it beside the text, a tab below `lg`.
2. **Layout.** The printer reads a layout text; the standard one gives the same pages as before (compare the drawn text and its places over the cases of `printer_test.go` before deleting the fixed code). Table, settings screen, choice on the protocol, the copy in `frozen`.
3. **Tables in a text.** `|` lines in the printer, the preview and `decision-text.tsx`, the button in the editor, the instruction of the model. One table of cases for Go and the web.
4. **Samples of items.** Three texts on the template, the request and instruction of the model, facts of a sample highlighted, `previewSample`.
5. **From an example.** `readExample` (no Google), `composeSamples`, `composeSamplesFromScan` behind its own warning, one dialog for samples and layout, `keepExampleFile`; several samples picked in `addAgendaItem`.
6. `docs/privacy.md` and the (i) texts are already worded here; check them against what the request really holds.

Mock-up seen by the owner: outside the repo, `15-mockup-protocol-sample.html` (invented data). It was made before tables in a text, scans and several questions.

## Not here

- Fonts, margins, the columns of the vote table and the widths of a table's columns as settings; merged cells.
- Examples from an old `.doc`.
- Text appearing word by word; unsaved typing in the preview.
- Filling a sample from a card without the model.

## Definition of Done

- [ ] Each AC above has a test that fails without the change
- [ ] **The old sum:** an example with a sum, number, date, company and name goes through read → compose → save → proposal → preview; with a fake model that puts the old sum back at each step, it is reported and marked at each step and never stands unmarked
- [ ] The text sent by `composeSamples` is exactly the text shown, and none of the replaced facts is in the request (captured by the fake)
- [ ] The preview and the PDF of the vote of one protocol have the same words at the same places on the same pages; the marks add no text
- [ ] The preview writes no row, takes no number, calls no Drive and changes no revision
- [ ] The standard layout gives the pages of T49; a round frozen without a layout still finishes, and a layout changed or deleted during a vote changes nothing of it
- [ ] A layout without any one of the required parts is refused; typed markup and braces in values stay plain text
- [ ] `.docx`: a zip bomb, too many entries, a file that is not a zip, a missing part, broken XML, an external relation and a macro are refused or ignored without a call or a stored byte
- [ ] A scan is sent only after its own press (the fake is not called before); its answer with an old sum left in is reported
- [ ] A table with card sums, an unconfirmed one and «|» in a value looks the same in the preview and the PDF; a used document in a cell cannot be removed; earlier texts with a single «|» read as before
- [ ] An example with two different and two alike questions gives three samples; the original opens from each, goes to the trash with the last one, and a failed upload leaves the samples saved
- [ ] Several samples picked at once give as many items or none
- [ ] Orders in an example, sample or layout change neither the schema nor the allowed references (fake writer)
- [ ] A second association sees no sample, layout or preview; the ревізор sees them and changes nothing; no text of any of them in logs, errors, traces or metrics
- [ ] The migrations run over a copy of a database with templates, чернетки and rounds; every template still works
- [ ] Tests, e2e and CI use only the fake and invented documents
- [ ] `TestProposeByHand` has invented cases with a sample, run by the owner
- [ ] Stories pass the a11y check; e2e: example → sample → protocol → proposal in the preview → save → own layout → vote PDF
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green

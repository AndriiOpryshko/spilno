---
id: T45
title: "Document library with versions and a card confirmed by hand"
layer: "ports"
deps: ["T13", "T21"]
acs: ["AC-45", "AC-46", "AC-47", "AC-48", "AC-49", "AC-50", "AC-51", "AC-52", "AC-53", "AC-54"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/internal/governance/domain/document_card.go"
  - "services/core/internal/governance/app/documents.go"
  - "services/core/internal/governance/app/cases.go"
  - "services/core/internal/governance/ports/documents.go"
  - "services/core/internal/governance/adapters/postgres/queries/documents.sql"
  - "services/core/internal/governance/adapters/postgres/documents.go"
  - "services/core/internal/governance/adapters/http/documents.go"
  - "apps/web/src/features/governance/documents/"
  - "apps/web/src/routes/o.$associationId.documents.index.tsx"
  - "apps/web/src/routes/o.$associationId.documents.$documentId.tsx"
  - "apps/web/src/components/app-shell.tsx"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
owner: "Andrii Opryshko"
estimate: "L"
status: "done"
---

# T45 — Document library with versions and a card confirmed by hand

Task A of the order in [_epic.md](./_epic.md).

## Why

[ADR-0019](../adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md): documents belong to
the association, and sums reach a decision only from a card a person confirmed.

**Satisfies:** [PRD §5](../PRD.md) US-14, AC-45–AC-54 · **Replaces:** the document screen of [T36](./T36-ui-cases-documents.md)

## What

- **Migrations** (staged 25–27 in [data-model.md](../data-model.md)): `case_documents.case_id` becomes nullable,
  `document_card_revisions` with RLS, the listing index built concurrently.
- **Contract**: `listDocuments`, `uploadDocument`, `getDocument`, `saveDocumentCard`, `confirmDocumentAmount` from the
  [delta](../contracts/openapi.yaml), then `mise run gen`. In the live
  spec the 403 is `MemberOrDisabled` and an upload also answers 409 `drive_not_connected` and 413, as `addCaseDocument` does.
- **Core**: card rules in `domain` (field limits, confirmation carried over or dropped, `amounts_state`); one rule in Go,
  its result stored on the revision so that the list can filter by it. Upload reuses the checks, the storage call outside
  the transaction and the orphan cleanup of `CaseService`. A version uploaded through a справа starts its card the same way.
  Deleting a справа deletes the card revisions of its documents.
- **Web**: «Документи» in the navigation, the library (search, type, «Лише непідтверджені», «Показати ще»), upload that
  opens the card, the card page with the document beside it. All copy in `uk.ts`; every hint behind `InfoHint`; a
  disabled button explains why the same way.
- **Sketch**: views «Картка документа» and «Документи» of `spilno-release/03-screens.html` (outside the repo).

## Not here

- Linking a document to an agenda item, the column «У протоколах» and «сума могла змінитися»: task B.
- «Справи» leaving the menu: task B.
- Reading the document by a model, «Заповнила модель»: task C.
- Deleting a library document (added later, AC-68, with [T46](./T46-protocol-page.md)); uploading several files at once; currencies other than UAH.

## Definition of Done

- [ ] Each AC-45–AC-54 has a test that fails without the change
- [ ] A test runs the migrations over a database that already holds a справа with two versions of a document, and the
      library shows them
- [ ] A second association sees none of it: list, open, file, save, confirm, new version
- [ ] Two concurrent saves of one card, and two concurrent new versions of one document: exactly one succeeds
- [ ] Stories pass the a11y check; e2e covers upload → card → confirm → library
- [ ] No name, number, counterparty, amount or file name in logs
- [ ] `mise run lint`, `mise run test`, `mise run e2e` green

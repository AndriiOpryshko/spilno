---
id: T46
title: "Protocol page: date, items, documents, text with sums from cards, «Перед PDF»"
layer: "ports"
deps: ["T45", "T20", "T22"]
acs: ["AC-55", "AC-56", "AC-57", "AC-58", "AC-59", "AC-60", "AC-61", "AC-62", "AC-63", "AC-64", "AC-65", "AC-66", "AC-67", "AC-03", "AC-04", "AC-29"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/internal/governance/domain/"
  - "services/core/internal/governance/app/drafts.go"
  - "services/core/internal/governance/app/documents.go"
  - "services/core/internal/governance/ports/"
  - "services/core/internal/governance/adapters/postgres/"
  - "services/core/internal/governance/adapters/http/"
  - "apps/web/src/features/governance/protocols/"
  - "apps/web/src/features/governance/documents/"
  - "apps/web/src/routes/"
  - "apps/web/src/components/app-shell.tsx"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
owner: "Andrii Opryshko"
estimate: "L"
status: "in_progress"
---

# T46 — Protocol page

Task B of the order in [_epic.md](./_epic.md). [T45](./T45-document-library-and-card.md) is merged (#95).

## Why

[ADR-0020](../adr/0020-bind-values-in-the-decision-text-to-document-cards.md): the protocol is where the work starts, and
a sum in its text is read from the card of a document.

**Satisfies:** [PRD §5](../PRD.md) US-15, AC-55–AC-67, AC-03, AC-04 (as «Перед PDF»), AC-29 ·
**Replaces:** [T17](./T17-text-fragments-proposal-rules.md), [T23](./T23-wording-slot-endpoints.md),
[T37](./T37-ui-protocol-on-hooks.md), [T38](./T38-ui-text-editor-slot-chips.md), the needs-review event of
[T21](./T21-cases-endpoints.md)

## Amended 2026-12-27 (product owner, after trying the page)

- The text shows the current card of the newest version, confirmed or not; an unconfirmed sum is marked «не
  підтверджено» and «Перед PDF» blocks with a link to the card. `text_card`, `text_document_id` and `outdated` leave the
  contract (AC-59–AC-61, ADR-0020).
- A library document can be deleted on its page and in «Документи»: `deleteDocument`, 409 `governance.document_in_use`
  (AC-68).
- The card and the sum window ask for one sum «Сума до сплати» with «У сумі є ПДВ 20%», «Ввести вручну» and one
  «Підтвердити» (`amount: all`); «Разом» is now «Сума до сплати» (AC-49, AC-62).

## What

- **Migrations** (staged 28–30 in [data-model.md](../data-model.md)): `agenda_item_documents` with RLS, the backfill for
  open protocols started from a справа, `agenda_item_versions.description`. `DeleteProtocolDraft` deletes the new rows too.
- **Contract**: `createProtocol`, `updateProtocolMeeting`, `addAgendaItem`, `deleteAgendaItem`, `linkAgendaItemDocuments`,
  `unlinkAgendaItemDocument` and the changed schemas of the [delta](../contracts/openapi.yaml); `saveAgendaItemWording`
  stops answering 501. Then `mise run gen`. The new code `governance.document_in_text` (409) gets its example in the
  delta together with its `ErrorRegistry` entry: `errors_test.go` ties the two.
- **Core**: every change goes through the revision guard of `DraftService`. Pure rules in `domain`: what changed since the wording was saved, «Перед PDF», a typed sum (digits followed by грн, гривень, гривні or ₴).
- **One line of versions**: `addCaseDocument` refuses a new version of a replaced one with `governance.document_superseded`,
  as the library does (AC-47, left open by T45), so a linked document has one newest version. Branches made earlier stay;
  a link to a version that has several newer ends shows the one uploaded last.
- **Web, «Протоколи»**: a new first item of the menu and the page after sign-in. `OpenProtocols` moves there from the
  registry, titled by the item names, with «Новий протокол». The layout checks access with `listProtocols` instead of `listCases`.
- **Web, the page**: replaces `DraftView`. Header with date, головуючий, «Змінити дату чи головуючого» and the board; items with
  documents, «Ваш опис» and the text; «Перед PDF» beside them, below on a narrow screen. Each item is one form with one
  save; leaving with unsaved text asks first.
- **Web, the text editor**: a `Textarea`, not a rich editor. An inserted value stands in it as a named token, for example
  `[Кошторис № 14: Сума до сплати]`, chosen from a list of what the cards hold; under it the same text is shown with real values,
  the mark of AC-60, the line of AC-61 and highlighted typed sums. A damaged token is plain text. Pressing a sum opens the window
  of AC-62, which uses `saveDocumentCard` and `confirmDocumentAmount` and the sum fields of the card form.
- **Web, the rest**: the library column «У протоколах» and «Використано в протоколі…» on the card; a card opened from a
  protocol leads back to it. The справа screens, their dialogs, the mock protocol screen and what only they use are
  deleted; `/o/…/cases…` and `/cases…` redirect to «Документи».
- **Sketch**: view `v-protocol` of `spilno-release/03-screens.html` (outside the repo).
- All copy in `uk.ts`, every hint behind `InfoHint`, a disabled button explains why the same way.

## Not here

- The number, the PDF and freezing the shown sums: task E. Reading a document by a model: task C. Proposing the text and
  the fact validator for text a model writes (the rest of T17): task D.
- Reordering items; a second protocol for one meeting; polls, withdrawal.
- Removing the справа operations from the API; adding or changing слоти рішення.

## Definition of Done

- [x] Each AC-55–AC-67 has a test that fails without the change
- [x] A test runs the migrations over a database with a draft started from a справа that holds two versions of one document
      and a слот рішення: the draft opens with its name, the newest version and the value; a signed protocol gets no rows
- [x] A second association can neither see nor change any of it, including linking its document by id
- [x] Two concurrent changes of one protocol: exactly one succeeds; the text the loser typed stays on the screen
- [x] A sum confirmed on the card appears in two drafts that use the document, with «було / стало» in each
- [x] A new version of a replaced document is refused through a справа too
- [x] Stories pass the a11y check; e2e covers new protocol → upload → confirm → text → new version → changed sum → «Перед PDF»
- [x] The e2e specs that went through «Справи» go through the new page, none is dropped
- [x] No name, number, counterparty, amount or text in logs
- [x] `mise run lint`, `mise run test`, `mise run e2e` green
- [ ] Amendments of 2026-12-27: AC-49, AC-59–AC-62 as amended and AC-68 each have a test that fails without the change

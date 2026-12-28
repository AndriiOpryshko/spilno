---
status: Draft
skill: ao-prd
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: M
stage: "03"
depth: easy
ticket: ""
retrospective: true
sources: ["PR #97"]
---

# PRD — protocol-page

> Written after the feature shipped, from PR #97, its code and [board-protocol](../board-protocol/PRD.md).
>
> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance` — the protocol, its revision guard, the roster, the library.
> **Other channels:** [T46](../board-protocol/tasks/T46-protocol-page.md),
> [ADR-0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md),
> [ADR-0020](../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md).

## 1. Context

A член правління makes the protocol of a board meeting; the головуючий signs it on paper. Before this feature the person
first had to make a справа and upload files into it, and the sums of a decision were copies that nothing kept in step with
the documents.

The owner asked for the protocol in the centre: a date opens a working page, items rest on documents of the
association's library, and everything still missing is named beside them.

The approach: a sum, number, date or counterparty in a text is read from the card of its document each time, never copied.
A person writes the wording and confirms the sums on the card. No model takes part here.

Running record: [board-protocol PRD](../board-protocol/PRD.md) US-15 (AC-55–AC-67) holds the full, amended text of the
criteria; this document is the feature's own view of them, on `main` of 2026-12-28. Later PRs changed the page: #100 (people who
only read), #105 and #108 (three texts and proposals), #109 (number, PDF, vote), #110 (the list).

## 2. Goals

- A protocol starts from a date and is made on one page.
- A sum in a text always agrees with the card of its document, and a changed document is visible in every draft.
- Everything missing before the PDF is named at once, without stopping the work.
- Drafts, справи and files made earlier stay.

## 3. Non-goals

- The card, versions, confirmation and deletion of a document — [document-library](../document-library/PRD.md). Deletion and one confirmation for all sums shipped in PR #97, so their operations are in this contract delta.
- Texts proposed by a model, templates, «Розгляд» and «Запропонував» — [decision-text](../decision-text/PRD.md).
- The number, the PDF, the vote — [protocol-pdf](../protocol-pdf/PRD.md).
- The list «Протоколи», its search and the registry — [protocols-page](../protocols-page/PRD.md); #97 shipped its first version.
- Deleting a чернетка — came earlier with #92 (board-protocol AC-44, migration 00052); #97 put its button on this page and made it delete the document links too.
- Reordering items; a second protocol of one meeting — left out by T46.
- Adding or changing слоти рішення on the page — values entered earlier are read-only (ADR-0020).

## 4. User stories

### US-01: Start a protocol from a date
**As a** член правління
**I want** to give a meeting date and get a чернетка at once
**So that** I never prepare a справа first

### US-02: Keep the meeting and the items in order
**As a** член правління
**I want** to change the date and the головуючий, and add or delete items
**So that** the protocol follows the meeting as it is planned

### US-03: Rest an item on documents
**As a** член правління
**I want** to upload a document into an item or pick it from «Документи»
**So that** one document serves every protocol that needs it

### US-04: Write a decision with sums from cards
**As a** член правління
**I want** to insert values of the documents into the text and see when they change
**So that** the text never disagrees with its document

### US-05: See what is missing before the PDF
**As a** головуючий
**I want** one list of everything missing
**So that** I do not find it out while signing

### US-06: Keep what was made before
**As a** член правління
**I want** earlier drafts to open on the new page with their documents
**So that** no work is lost

## 5. Acceptance criteria

### AC-01 (US-01) — happy path · parent AC-55
**Given** a член правління of an association with filled settings
**When** they press «Новий протокол» and give the meeting date and, if known, the головуючий
**Then** a чернетка with one empty item opens; the date is required; another open protocol of the same date is named with a link and does not stop them, and a failed check of the date says so

### AC-02 (US-01) — error · parent AC-55, AC-42
**Given** an association whose protocol settings are not filled
**When** a член правління creates a protocol
**Then** nothing is created and the window names the missing settings with a link to them

### AC-03 (US-02) — domain invariant · parent AC-55, AC-56
**Given** a person who is not on the board on the meeting date, or is its ревізор
**When** they are given as the головуючий of a new or changed protocol
**Then** the system refuses at that field and changes nothing

### AC-04 (US-02) — happy path · parent AC-56
**Given** a чернетка
**When** a член правління changes its date or головуючий
**Then** the page, the board in force and the date and name in the texts show the new ones; the hours of the meeting stay the same across a change of the clocks

### AC-05 (US-02) — happy path · parent AC-57
**Given** a чернетка
**When** a член правління adds an item, or deletes one and confirms
**Then** the items are numbered in order without gaps; the deleted item goes with its texts, description and earlier values, and its documents stay in «Документи»

### AC-06 (US-02) — error · parent none (AC-57 does not name this case)
**Given** a чернетка returned from a vote, with an item somebody voted on
**When** a член правління deletes that item
**Then** the system refuses, says that it was voted on, and keeps the votes

### AC-07 (US-03) — happy path · parent AC-58
**Given** an item of a чернетка
**When** a член правління uploads a document into it or picks several from «Документи»
**Then** the item shows each once, in its newest version, with its counterparty, «Сума до сплати» and state; the same document may serve other items and protocols, and «Документи» names them; when the upload succeeds and the link does not, the page says that the document stayed in «Документи» and offers to link it again

### AC-08 (US-04) — happy path · parent AC-59, AC-29
**Given** an item with a document
**When** a член правління writes the name, «Ваш опис» and the text, inserts values of the card or of the meeting, and saves
**Then** the text shows the values in place, keeps its author and time, and the earlier wording is kept; an edit that cuts into an inserted value removes it whole

### AC-09 (US-04) — error · parent AC-59
**Given** two people with the same чернетка open
**When** both change it
**Then** one change is kept, the other is refused as made from an old revision, and what was typed stays on the screen; the person is asked before writing over somebody else's wording

### AC-10 (US-04) — traceability · parent AC-60
**Given** a text with a sum of a document
**When** the card changes or the document gets a new version
**Then** the text shows the current card of the newest version in every чернетка; the sum is marked «не підтверджено» with a link to the card until it is confirmed, and a value the card does not have is shown as missing

### AC-11 (US-04) — traceability · parent AC-61
**Given** a saved text with a sum
**When** the sum of the card differs from the one at the time of the save
**Then** the item says «було X, стало Y», or «було X» while the value is missing, until the item is saved again

### AC-12 (US-04) — domain invariant · parent AC-62
**Given** a sum in the text of a чернетка
**When** a член правління presses it
**Then** a window warns to check the document, says what the sum is, links to the card and names the other protocols; saving writes the card, one «Підтвердити» confirms it, and closing changes nothing

### AC-13 (US-03) — error · parent AC-63
**Given** a document whose value is in the text of the item
**When** a член правління removes it from the item
**Then** the system refuses and asks to remove the value first; a document that is not in the text leaves the item only

### AC-14 (US-05) — domain invariant · parent AC-64, AC-04
**Given** a чернетка
**When** it is opened
**Then** «Перед PDF» names at once: no головуючий or one who is off the board on the date, no items, an item without a name or text, a document without a card or with unconfirmed sums, a value that is missing; lines about a document lead to its card; editing and saving are never stopped

### AC-15 (US-05) — domain invariant · parent AC-65
**Given** a text with a sum typed directly before «грн», «гривень», «гривні» or «₴»
**When** the page shows it
**Then** the sum is highlighted and «Перед PDF» advises to insert it from a card, without blocking

### AC-16 (US-06) — happy path · parent AC-66
**Given** protocols and справи made before this page
**When** a член правління opens them after the update
**Then** an open protocol keeps the names of its items and has the newest version of each document of its справа; earlier values are read-only; signed protocols are untouched; «Справи» are gone from the menu and their old addresses lead to «Документи»

### AC-17 (US-01) — authorization · parent AC-67, AC-19
**Given** a person who is not signed in, is not a current член правління, may only read, or belongs to another association, or an association that is вимкнене
**When** they open, create or change a protocol or link a document
**Then** the system refuses, and a protocol, item, link or document of another association is answered as a missing one

### AC-18 (US-02) — domain invariant · parent AC-56, AC-29
**Given** a protocol that is not a чернетка
**When** a член правління changes its meeting, items, documents or texts
**Then** the system refuses, says whether it is signed or only out of чернетка, and changes nothing

### AC-19 (US-03) — cross-context · parent AC-68
**Given** a document of the library that an item rests on
**When** a член правління deletes the document
**Then** the system refuses until it is removed from the item; a link and a deletion made at the same moment never leave a link to a deleted document

### AC-20 (US-03) — domain invariant · parent AC-47
**Given** a version of a document that was already replaced
**When** a new version of it is uploaded, through the library or through a справа
**Then** the system refuses, so a linked document has one newest version

Legal competence: N/A - this feature checks no rule of the charter; see [board-protocol PRD](../board-protocol/PRD.md) (Stage 2).

## 5.1 Error catalogue

Messages are the ones the page shows (`apps/web/src/i18n/uk.ts`), shortened. A missing or foreign protocol, item or link is
answered without a code; so is a broken field, which is named by its place.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.settings_missing` | invariant | names the settings to fill, with a link | AC-02 |
| `governance.draft_revision_conflict` | conflict | «Протокол щойно змінили. Введене лишилося на екрані. Спробуйте ще раз.» | AC-09 |
| `governance.protocol_locked` | invariant | «Протокол підписано, його вже не можна змінити.» | AC-18 |
| `governance.transition_not_allowed` | invariant | for an item: «Пункт не можна видалити: за нього вже голосували або протокол уже не у формуванні.» | AC-06, AC-18 |
| `governance.document_in_text` | invariant | «Значення з цього документа стоїть у тексті рішення. Спершу приберіть його з тексту і збережіть пункт.» | AC-13 |
| `governance.document_in_use` | invariant | names the protocols that hold the document, or says that it is used | AC-19 |
| `governance.document_superseded` | conflict | offers to load the current card | AC-20 |
| `identity.session_required` | authorization | leads to the sign-in page | AC-17 |
| `identity.not_current_member` | authorization | leads to the page «no access» | AC-17 |
| `identity.board_only` | authorization | says that only the board changes protocols (since #100) | AC-17 |
| `identity.association_disabled` | authorization | shows the reason of the вимкнене ОСББ | AC-17 |

## 6. Non-functional requirements

The first two rows are those of [board-protocol PRD §6](../board-protocol/PRD.md); no measurement of this page is recorded.

| Aspect | Target | Measurement |
|---|---|---|
| Latency p95, opening a draft | ≤ 200 ms | request-duration metric |
| Latency p95, a write without a file | ≤ 500 ms | request-duration metric |
| Documents linked in one request | 1 to 20 | `AgendaItemDocumentsInput`, contract |
| Name of an item | ≤ 500 characters | `CheckWording`, `domain/decision_text.go` |
| «Ваш опис» | ≤ 2 000 characters | `CheckWording`; column of migration 00058 |
| One text | ≤ 500 fragments, a typed one ≤ 10 000 characters | `AgendaItemWordingInput`, `TextFragment`, contract |

## 6.1 Security / privacy

- **Data classification:** confidential — drafts of decisions with counterparties and sums.
- **Personal data touched:** names of board members; a counterparty that may be a person; free text.
- **Authorization impact:** none new: the rights of board-protocol, checked on every operation.
- **Abuse cases:**
  - Another association's protocol, item, link or document is named → answered as missing, with the same body.
  - A value of another item's document is put into a text → refused at that fragment.
  - Personal data in logs → only ids are logged when an item is deleted; a test looks for the typed data in the log.
- **Security review:** `/security-review` and a tenant-isolation review are recorded in PR #97: no blockers.

## 7. Metrics / KPIs

N/A - not recorded at the time: no baseline or target was set for this feature. Those of the parent are in
[board-protocol PRD §7](../board-protocol/PRD.md).

## 8. Open questions

Behaviour on `main` that differs from a document or may surprise; nothing was changed. Dates: TBD, none was set.

- [ ] AC-06: after a vote and a return to чернетка a voted item can no longer be deleted, and the parent AC-57 does not say so. Intended? Default now: refused. — owner: Andrii Opryshko, due: TBD
- [ ] AC-03: when the new date puts the головуючий off the board, the window «Змінити дату чи головуючого» shows the error at the field but «Зберегти» stays active and saves the protocol without a головуючий (`meeting-dialog.tsx`, `chosen || null`). Default now: saved without one, named in «Перед PDF». — owner: Andrii Opryshko, due: TBD
- [ ] The parent data model says that another version of a linked document «is refused as a duplicate»; the code and the contract skip it silently. — owner: Andrii Opryshko, due: TBD
- [ ] The live contract says that a protocol out of чернетка is refused by `saveAgendaItemWording` «until voting and printing exist»; they exist since #109 and it is still refused. — owner: Andrii Opryshko, due: TBD
- [ ] Known leftovers named in PR #97: one end of an old branched version chain deletes the other; a wording saved from a page opened before a card change shows no «було / стало»; typing over a selected part of a value can lose the first letters typed; Ctrl+Z does not bring back a removed value. Whether each still holds on `main` was not checked. — owner: Andrii Opryshko, due: TBD

## 9. Migration plan

- New records: the links between items and documents, and «Ваш опис» of a wording.
- Existing records: every item of an open protocol started from a справа is linked to the newest version of each document of that справа. Signed and withdrawn protocols, справи, documents and files are untouched. No person confirms the backfill.
- Reversibility: going back drops the links and the descriptions; everything else stays.
- Rollout: one release; the справа screens leave the interface together with the new page.

## 10. RBAC and state machine

### Roles and actions
| Role | open | create, change, delete | link documents | correct a sum |
|---|---|---|---|---|
| член правління (on the current roster) | ✓ | ✓ | ✓ | ✓ |
| ревізор; адміністратор who is not on the board (since #100) | read only | ✗ | ✗ | ✗ |
| anyone else | ✗ | ✗ | ✗ | ✗ |

### States
- **Чернетка** — the only state where the page edits. The other states and every transition between them belong to
  [protocol-pdf](../protocol-pdf/PRD.md) and [board-protocol](../board-protocol/PRD.md).

### Allowed transitions
| From → To | Who | Condition | AC |
|---|---|---|---|
| (none) → Чернетка | член правління | settings filled, a date given | AC-01 |

### Refused transitions
| From → To | Why refused | AC |
|---|---|---|
| any other state → a changed text, item or meeting | the text is closed for the vote, the signature or the registry | AC-18 |

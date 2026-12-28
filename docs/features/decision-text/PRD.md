---
status: Draft
skill: ao-prd
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: "L"
stage: "03"
retrospective: true
sources: [PR #105, PR #108, PR #111, task-lead log]
---

# PRD — decision-text

> Written after the feature shipped, from PR #105, #108 and #111, their code, the task-lead log and [board-protocol](../board-protocol/PRD.md) (US-17, AC-26, AC-84–AC-97).
> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance` (drafts, documents, readings), `apps/web/src/features/governance/protocols`.
> **Other channels:** [ADR-0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md), [docs/privacy.md](../../privacy.md).

## 1. Context
An item of a protocol needs three texts: what was reported, what was proposed, what was decided. A член правління writes them from an estimate, an invoice, a contract or an act; who pays, from which money and why stands in no document. The signed protocol is read later by the ревізор and by co-owners, so a wrong sum has consequences outside the app.

The feature came right after the protocol page, the document cards and the reading of a document, which gave the values to refer to.

The помічник протоколу proposes the texts from the documents of the item, «Ваш опис» and a шаблон рішення. The AI boundary: the model writes the wording and names which value belongs where; spilno inserts and computes every sum, writes «Доповідач:» with the головуючий, and lists each fact the model typed as plain text. A person takes, changes or rejects the proposal; nothing enters the protocol without that.
Traceability:
- The full running record stays in the parent, [board-protocol PRD](../board-protocol/PRD.md) US-17 and [ADR-0023](../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md); this document describes the state on `main` and names the parent AC of each criterion.
- PR #105 built it. PR #108 and #111 closed what the reviews and two hand runs on the real model found.
- Later PRs: #109 let a reference ask for the sum in words and refuses to reject a proposal outside чернетка; #112 puts changes of templates into the history.
- Deviation from the owner's prompt: it recommended sending card fields without files; the owner chose to send the files (ADR-0023, 2026-12-27).
- Deviation from the parent's first plan: no conversation, no background job (parent US-12, ADR-0006).

## 2. Goals
- An item is written from its documents and one line of context, and its sums still come from the cards.
- A fact without a source is shown to the person before it can reach the protocol.
- What a document cannot say (who pays, from which money, the частка будинку) is written once, in a template.

## 3. Non-goals
- The number, the PDF, sums in words — [protocol-pdf](../protocol-pdf/PRD.md).
- Reading a file into a card, splitting a file — [document-reading](../document-reading/PRD.md).
- The protocol page, inserted values, «Перед PDF» — [protocol-page](../protocol-page/PRD.md).
- A chat or a list of earlier proposals — most questions are answered once by a template (ADR-0023).
- Building a computed sum by hand in the editor — left out in T48.
- Checking that a document is newer than the meeting or that sums of two documents agree — left out in T48.
- Checking the board's competence — charter checks are Stage 2 of board-protocol.

## 4. User stories

### US-01: Get the texts of an item proposed
**As a** член правління **I want** to press one button on an item with its documents and my line of context **So that** I check and correct the texts instead of assembling them

### US-02: See where every fact comes from
**As a** член правління **I want** sums and requisites as values of cards, and every other fact listed **So that** I know what to check before I take the text

### US-03: Divide unrelated documents into items
**As a** член правління **I want** unrelated documents proposed as separate питання and taken in one press **So that** each gets its own decision and vote

### US-04: Keep decision templates
**As a** член правління **I want** to save who pays, from which money and the areas of the частка будинку **So that** I do not type them for every item

### US-05: Correct a proposal without a chat
**As a** член правління **I want** to answer the model's questions or say what to change **So that** the next proposal is closer, and mine stays if it fails

### US-06: Write the three texts by hand
**As a** головуючий **I want** the same three texts and values without the model **So that** a protocol never waits for it

### US-07: Read without writing
**As a** ревізор **I want** to see the texts and the templates **So that** I can check decisions without changing them

## 5. Acceptance criteria
Legal competence: N/A, the feature decides nothing and checks no charter rule (§3).

### AC-01 (US-01) — happy path
**Given** an item of a чернетка with documents, or with none but with «Ваш опис»
**When** a член правління presses «Запропонувати текст»
**Then** the item shows a proposal with «Розгляд», «Запропонував» and «Вирішили», a name when the item has none, and every document of the item with its sum and whether the text uses it; without the press nothing is sent (parent: AC-26, AC-88)

### AC-02 (US-01) — domain invariant
**Given** a proposal nobody has taken
**When** the protocol is opened
**Then** its texts, cards and revision are unchanged and the proposal stands beside the person's text; «Взяти текст» or «Замінити мій текст» puts it into the form, «Зберегти» stores it as that person's wording, «Повернути мій текст» gives the earlier text back (parent: AC-84)

### AC-03 (US-02) — traceability
**Given** a proposed text that names a sum, number, date, counterparty or its ЄДРПОУ, the meeting date or the головуючий
**When** the model refers to it
**Then** it is a value of the card or the meeting; a reference to another document, or to a value the card does not hold, is «___» with a зауваження (parent: AC-85)

### AC-04 (US-02) — domain invariant
**Given** a proposed text with a sum of several card sums
**When** it is shown
**Then** spilno computes it from the current cards and shows how; a sum that counts one document's money twice is «___» with a зауваження; with an unconfirmed card the sum is «не підтверджено» and blocks the PDF (parent: AC-85)

### AC-05 (US-04) — domain invariant
**Given** a template with the area of the building and the area of all buildings
**When** a text holds the частка будинку of a cost
**Then** spilno computes base × area / total area, rounds once, half up, to a kopiyka and prints the percent with two decimals; a later change of the template changes no saved text (parent: AC-86)

### AC-06 (US-02) — domain invariant
**Given** a proposed text with a number, date, company name, multiplier, fraction, or «без ПДВ» beside a document with ПДВ, typed as plain text
**When** the proposal is shown
**Then** each found one is listed before the text can be taken, with whether it is in the person's words, in the template or nowhere; a number directly beside an inserted sum is always «nowhere»; the screen asks to read the text, since the search goes by form and does not find names of people (parent: AC-87)

### AC-07 (US-03) — happy path
**Given** a proposal with several питання
**When** the person presses «Створити N пунктів»
**Then** the first питання becomes this item and the others new items right after it, each with its documents; a document in no питання stays with the first (parent: AC-89)

### AC-08 (US-03) — error
**Given** a proposal with several питання and an edit, an unlinked or a deleted document meanwhile, or a protocol outside чернетка
**When** the person takes it
**Then** nothing changes and the screen says why (parent: AC-89, AC-93)

### AC-09 (US-04) — happy path
**Given** a current член правління in «Шаблони рішень»
**When** they add, change or delete a template: a name, the context and, for a shared cost, two areas with the документ-підстава
**Then** the list shows it; a new one can start from nothing or from one of three beginnings (parent: AC-90)

### AC-10 (US-04) — error
**Given** 20 templates, a template changed by somebody else, one area without the other, or a документ-підстава that a template names
**When** a член правління adds a template, saves over the change, saves the areas, or deletes the document
**Then** each is refused with its reason and what was typed stays (parent: AC-90)

### AC-11 (US-04) — happy path
**Given** saved templates
**When** a text is asked for with one picked or with «Підібрати автоматично»
**Then** only the picked one, or all of them, are given to the model, and the proposal names the one it used or says that none fitted (parent: AC-91)

### AC-12 (US-01) — error
**Given** neither a document nor a comment, more than 10 files or 40 MB, no model configured, or 100 readings and proposals in the last 24 hours
**When** a text is asked for
**Then** it is refused, nothing is sent and the reason is shown; the item is written by hand as before (parent: AC-92)

### AC-13 (US-01) — cross-context
**Given** the model or the document storage fails, refuses or does not answer in time
**When** a text was asked for
**Then** the screen says what happened and whether to press again, what was typed stays, and an earlier proposal is still offered (parent: AC-92, AC-74)

### AC-14 (US-01) — domain invariant
**Given** a proposal being made
**When** the page is closed, or a second one is asked for the same item
**Then** the first is finished and offered on the item without a new request, until a wording is saved or it is rejected; the second is refused (parent: AC-93)

### AC-15 (US-01) — error
**Given** a proposal and its document removed from the item meanwhile
**When** the protocol is opened
**Then** the proposal is not offered and the screen says why (parent: AC-93)

### AC-16 (US-07) — authorization
**Given** a ревізор, a former член правління, or a person of another ОСББ
**When** they ask for a text, reject or take one, or change a template
**Then** it is refused and nothing is sent; the ревізор still reads the texts and templates (parent: AC-94)

### AC-17 (US-02) — cross-context
**Given** an order to the model written in a file, a card, the comment or a template
**When** a text is asked for
**Then** the order is only data: the answer passes AC-03, AC-04 and AC-06 and changes nothing by itself (parent: AC-94)

### AC-18 (US-06) — happy path
**Given** any чернетка, also one made before the feature
**When** a член правління opens an item
**Then** it has three texts, editable by hand with the same values; an earlier text is in «Вирішили»; «Перед PDF», changed sums and the refusal to remove a used document look at all three, and only an empty «Вирішили» blocks (parent: AC-95)

### AC-19 (US-02) — domain invariant
**Given** a картка документа
**When** a person fills «ЄДРПОУ контрагента» or a reading offers it
**Then** exactly eight digits are kept and a text can show them; another length is refused, a ten-digit number with the words that a person's tax number is not entered; a reading's value of another form is dropped (parent: AC-96)

### AC-20 (US-05) — happy path
**Given** a proposal with up to three questions of the model, or one the person wants different
**When** the person answers or fills «Що змінити» and presses «Оновити пропозицію»
**Then** a new proposal replaces the earlier one, keeps its template unless another is picked, and an answer given rounds ago still counts as the person's words; when it fails, the earlier proposal and what was typed stay (parent: AC-97)

### AC-21 (US-05) — domain invariant
**Given** an earlier proposal that used no template, or whose template was deleted
**When** it is refined without picking a template
**Then** no template is given to the model and a частка будинку is «___» with a зауваження, never another building's (parent: AC-97)

### AC-22 (US-01) — happy path
**Given** an offered proposal of a чернетка
**When** the person presses «Відхилити»
**Then** it is no longer offered and the protocol is unchanged (parent: AC-84, AC-103)

### AC-23 (US-02) — domain invariant
**Given** a finished or failed proposal
**When** its trace in the service records is read
**Then** it holds ids, an outcome class, counts, duration and size only, never a text, a comment, a card value or the provider's message (parent: PRD §6.1)

## 5.1 Error catalogue
Statuses are in the [contract](./contracts/openapi.yaml). Messages are the web copy (`apps/web/src/i18n/uk.ts`), «…» marks a cut.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.proposal_in_progress` | conflict | Модель уже складає пропозицію для цього пункту. … | AC-14 |
| `governance.proposal_outdated` | conflict | Попередня пропозиція вже не діє. Попросіть нову. | AC-08 |
| `governance.proposal_input_invalid` | validation | Потрібен документ або «Ваш опис», і не більше 10 документів разом до 40 МБ. … | AC-12 |
| `governance.template_conflict` | conflict | Хтось щойно змінив або видалив цей шаблон. Ваш текст лишився на екрані. | AC-10 |
| `governance.template_limit_reached` | invariant | Вже є 20 шаблонів. Видаліть непотрібний, щоб додати новий. | AC-10 |

Owned by neighbouring features, raised or shown here:

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.reading_limit_reached` | invariant | За останні 24 години вже 100 читань документів і пропозицій разом. … | AC-12 |
| `governance.reading_unavailable` | conflict | Зараз скласти пропозицію не вдалося. … | AC-12, AC-13 |
| `governance.reading_timeout` | conflict | Модель не встигла відповісти, нічого не змінено. … | AC-13 |
| `governance.reading_refused` | conflict | Google не прийняв запит. Повторна спроба не допоможе, … | AC-13 |
| `governance.storage_unavailable` | conflict | Сховище файлів зараз не відповідає. … | AC-13 |
| `governance.drive_not_connected` | conflict | the notice of the storage connection | AC-13 |
| `governance.transition_not_allowed` | invariant | Протокол уже не у формуванні, … | AC-08 |
| `governance.draft_revision_conflict` | conflict | Протокол щойно змінили. … | AC-08 |
| `governance.document_in_text` | invariant | Значення з цього документа стоїть у тексті рішення. … | AC-18 |
| `governance.document_in_use` | invariant | Документ використовує … шаблон рішень у «Налаштуваннях» … | AC-10 |
| `identity.board_only` | authorization | the board-only words of the association | AC-16 |
| `identity.not_current_member` | authorization | the no-access screen | AC-16 |

A broken field, an unknown template or a ЄДРПОУ of another form is a validation refusal that names the field and carries no code.

## 6. Non-functional requirements
| Aspect | Target | Source |
|---|---|---|
| Time to an answer | ≤ 60 s: 55 s for the files and the model, 4 s to record | `readTimeout`, `recordTimeout` in `app/readings.go`; parent AC-26 |
| Requests to the model | 100 in 24 h per ОСББ, readings and proposals together | `readingsPerDay` in `app/readings.go` |
| Input | ≤ 10 files, ≤ 40 MB | `maxProposalFiles`, `maxProposalBytes` in `app/proposals.go` |
| Answer | ≤ 10 питань, ≤ 3 уточнення of 300 characters; a text ≤ 20 000 characters | `domain/proposal.go`; ADR-0023 |
| What the person wrote over the rounds | ≤ 8 000 characters, oldest dropped | `maxPersonInput` in `domain/proposal.go` |
| Templates | ≤ 20 per ОСББ, context ≤ 2 000 characters | `domain/decision_template.go` |
| A stopped process | an unfinished proposal blocks its item for 2 minutes | `queries/proposals.sql` |
| Latency p95, availability of the service itself | TBD | not set for this feature |

## 6.1 Security / privacy
- **Data classification:** personal — whole files may hold names, addresses and payment details.
- **Personal data touched:** files and card values of the item, «Ваш опис», templates; the ЄДРПОУ field refuses a person's tax number. The names of the board are not sent unless they stand in one of these.
- **What goes to Google:** listed in [docs/privacy.md](../../privacy.md) and on the (i) beside the button; nothing without a press, nothing with no key set.
- **Authorization impact:** a current член правління asks, takes, rejects and keeps templates; the ревізор reads.
- **Abuse cases:**
  - Orders in a file, card, comment or template → data apart from the instruction; the answer passes the same checks (AC-17).
  - Asking from another ОСББ → refused, the model is not called (AC-16).
  - A model's text hides a number with invisible or look-alike characters → they are removed or mended before the search (AC-06).
  - A file with data of co-owners linked to an item → the hint advises against it; nothing blocks it.
- **Security review:** done with the other reviews, no blocker (task-lead log, `decision-text/review.md`, after PR #105 was merged; `proposal-references/review.md` for #108 and #111). What they found is in [DT9](./tasks/DT9-review-and-first-hand-run.md) and [DT10](./tasks/DT10-references-in-one-string.md).

## 7. Metrics / KPIs
N/A - not recorded at the time: no KPI or baseline was set. Facts of the hand runs on ten invented cases (cases passed, cost, time of an answer) are in ADR-0023 «Facts of the hand run». Quality on real protocols: not measured.

## 8. Open questions
Deferred by the reviews (task-lead log) and not changed since, as far as the code on `main` shows; owner Andrii Opryshko, due TBD for every row:

- [ ] «___» left in a text is not named in «Перед PDF». Default now: the person has to see it. — owner: Andrii Opryshko, due: TBD
- [ ] A wording saved in the moment a proposal is being recorded hides that paid proposal: the finish is stamped with the start of its transaction (`queries/proposals.sql`, `FinishProposal`). Default now: accepted as minor. — owner: Andrii Opryshko, due: TBD
- [ ] Deleting an item or a draft frees its proposals from the limit of 100 a day. Default now: accepted, readings behave the same. — owner: Andrii Opryshko, due: TBD
- [ ] No cap on proposals of different items running at once, each holding up to 40 MB. Default now: only the daily limit. — owner: Andrii Opryshko, due: TBD
- [ ] The search misses ordinals, letters typed as digits, Latin «TOB» and a few blank characters, and gives false remarks for «одноразовий» and for a number after «сума:». Default now: accepted as minor (task-lead log, `proposal-references/review.md`; the last round is listed in PR #111). — owner: Andrii Opryshko, due: TBD

Differences between documents and code:

- [ ] The parent SAD still draws the conversation as Flow 1 and maps AC-26 to it (`board-protocol/sad.md` lines 34, 258, 683); only the amendment at line 25 says otherwise. Default now: [sad.md §6](./sad.md#6-runtime-view) here is the current flow. — owner: Andrii Opryshko, due: TBD
- [ ] T48 is `done`, but 11 of its 12 DoD boxes are unticked. Default now: evidence per criterion is in [test-plan.md](./test-plan.md). — owner: Andrii Opryshko, due: TBD
- [ ] The contract text of `saveAgendaItemWording` says «until voting and printing exist»; they exist since PR #109. Default now: left. — owner: Andrii Opryshko, due: TBD

Unanswered:

- [ ] Is the quality enough on the owner's real items? Default now: used as is. — owner: Andrii Opryshko, due: TBD

## 9. Migration plan
- **New records:** templates of an ОСББ; proposals of an item. The wording of an item gains two texts and the proposal it was started from; the card and the reading gain «ЄДРПОУ контрагента».
- **Existing records:** untouched. An earlier text reads as «Вирішили», the other two as empty; no backfill.
- **Reversibility:** a rollback loses templates, proposals, the two new texts and the ЄДРПОУ (task-lead log: take a dump first).
- **Rollout order:** one release (PR #105); the two follow-ups change no stored data.

## 10. RBAC and state machine

### Roles and actions
| Role | See texts, proposals, templates | Ask, refine, reject, take | Change templates |
|---|---|---|---|
| член правління (current term) | ✓ | ✓ | ✓ |
| ревізор | read only (no proposal shown) | ✗ | ✗ |
| адміністратор off the board | read only (no proposal shown) | ✗ | ✗ |
| former член правління, person of another ОСББ | ✗ | ✗ | ✗ |

### States of a пропозиція
- **Виконується** — recorded before the model is asked.
- **Запропонована** — checked and offered on the item.
- **Невдала** — the model or the storage failed; an earlier one stays offered.
- **Вичерпана** — a wording was saved after it, or it was rejected.
- **Неактуальна** — one of its documents left the item.

### Allowed transitions
| From → To | Who | Condition | AC |
|---|---|---|---|
| (none) → Виконується | член правління | чернетка, input and limits hold | AC-01 |
| Виконується → Запропонована | spilno | the answer passes the check | AC-01, AC-14 |
| Виконується → Невдала | spilno | failure, refusal, time-out, unusable answer | AC-13 |
| Запропонована → Вичерпана | член правління | a wording saved, several питання taken, or «Відхилити» | AC-02, AC-07, AC-22 |
| Запропонована → Неактуальна | член правління | a document of it left the item | AC-15 |

### Refused transitions
| From → To | Why refused | AC |
|---|---|---|
| Виконується → second Виконується of the item | one at a time | AC-14 |
| Неактуальна, Вичерпана → taken as several items or refined | no longer offered | AC-08 |
| any → taken outside чернетка | the text is closed | AC-08 |

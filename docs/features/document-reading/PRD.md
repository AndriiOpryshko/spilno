---
status: Draft
skill: ao-prd
retrospective: true
sources: ["PR #99", "PR #105", "PR #108", "PR #111", "PR #112", "task-lead log"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
depth: "easy"
ticket: ""
---

# PRD — document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance`: documents, cards, drafts.
> **Running record:** [board-protocol PRD](../board-protocol/PRD.md) US-16, AC-69–AC-82 stays the source of truth. This file
> restates it per feature; on a difference the parent and the code win.

## 1. Context

The card of a документ ОСББ (type, number, date, counterparty, subject, term, sums) feeds the text of a protocol. Typing it was
the slow part.

It came as task C of the parent's order, after cards and values bound to them had shipped.

Approach: on a person's press a model reads the file and its values fill the form; only «Зберегти» writes them, and the
sums still wait for «Підтвердити». **AI boundary:** the model proposes card values and page borders. It writes no card,
confirms no sum and computes nothing; deterministic code checks each value like a hand-typed one. Only that one file goes to
Google Gemini. A PDF that holds several documents is split by pages after a person checks the borders.

**Accuracy was not measured.** By ADR-0021 the comparison on 20–30 real documents was not run; the recorded requests to the real
service used invented files and prove the request and its format, not the accuracy.

Traceability: [ADR-0021](../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md),
[ADR-0022](../board-protocol/adr/0022-split-a-file-with-several-documents-by-pages.md),
[review of T47](../board-protocol/_review/review-2026-12-27-t47.md). Deviations from the first plan (task-lead log):
- splitting a file, deletion of the original and doing both in the same PR: the owner, after the first trial;
- one window for all new documents: the owner, after trying the split;
- a request Google refuses is not shown as an unreadable file: found on the stand.

Changed after PR #99:
- PR #105 added «ЄДРПОУ контрагента» to a reading and made proposals of texts share the daily limit;
- PR #108 made `gemini-3.8-flash` the default and says how long a reading may take;
- PR #111 tells a time-out apart from an outage;
- PR #112 keeps card values of a deleted original in the history, and the split says so.

## 2. Goals

- A член правління checks values against the document instead of typing them.
- Nothing a model wrote reaches a card, a чернетка or a PDF without a person.
- Each document of a mixed file gets its own file, card and confirmed sum.

## 3. Non-goals

- Reading after an upload or in the background — the file would leave without a person's act.
- Computing or correcting a printed sum, other currencies — a printed value is never replaced by a guess.
- Splitting a photo or a document with earlier versions — there is nothing to cut, or its history belongs to one document.
- Changing the number of found documents before a split — a person moves the borders only (task-lead log, plan.md).
- A screen of spending or of past readings — left out in T47, «Not here».

## 4. User stories

### US-01: Fill the card from the document
**As a** член правління
**I want** a model to read the document and fill in the form beside it
**So that** I check values instead of typing them

### US-02: Decide what the model may replace
**As a** член правління
**I want** to choose what happens to fields that are already filled
**So that** my own values never change silently

### US-03: Keep working when reading fails
**As a** член правління
**I want** to know what happened and go on by hand
**So that** the model is a help and never a condition

### US-04: Split a file with several documents
**As a** член правління
**I want** each document of one PDF to become a document of its own
**So that** each has its own card and sum

### US-05: Check all the new documents at once
**As a** член правління
**I want** one window with every new card and one press
**So that** I do not walk between documents by links

## 5. Acceptance criteria

Legal competence: N/A, the feature takes no decision of the board.

### AC-01 (US-01) — happy path; parent AC-69
**Given** reading is on and the latest version is a PDF or a photo
**When** a член правління presses «Заповнити з документа»
**Then** the file goes to the model and the form shows what the document says; a value it lacks leaves the field as it was; «Ваш опис» is never filled; before the press, also after an upload or a new version, nothing is sent

### AC-02 (US-01) — domain invariant; parent AC-70
**Given** a form filled by the model
**When** nobody has pressed «Зберегти»
**Then** the card and every protocol text are unchanged; after the save the sums still wait for «Підтвердити»

### AC-03 (US-02) — domain invariant; parent AC-71
**Given** a form with values
**When** a член правління asks for a reading
**Then** a window asks «Замінити всі» or «Лише порожні»; closing it sends nothing; the three sums are replaced together; an unchanged confirmed sum stays confirmed

### AC-04 (US-01) — traceability; parent AC-72
**Given** a value that came from the model
**When** it is shown on the form or later on the saved card
**Then** it is marked «Заповнила модель» until a person changes it; the proposal and the saved card are both kept, and the card names the reading it started from

### AC-05 (US-01) — domain invariant; parent AC-73
**Given** a document with several possible totals, another currency, or digits that cannot be read without guessing
**When** the model reads it
**Then** the sums on the form stay as they were and the reason is shown; other fields are filled; sums that are clear are taken as printed, even when they do not add up

### AC-06 (US-03) — error; parent AC-74
**Given** no key, a refusal, a limit, an outage or a time-out of the model, or a file nothing could be read from
**When** a член правління opens the card or asks for a reading
**Then** the button is off with its reason, or the screen says what happened and whether to try again; the file is not blamed when the request itself was refused; the form keeps everything

### AC-07 (US-03) — domain invariant; parent AC-75, AC-92
**Given** 100 readings and proposals of texts by the association in the last 24 hours, or a running reading of this version
**When** one more is asked for
**Then** it is refused with the reason and nothing is sent, also when two requests arrive together; a reading left by a stopped process stops blocking after two minutes

### AC-08 (US-03) — error; parent AC-76
**Given** a running reading
**When** the page is closed, or the document is edited, replaced or deleted
**Then** the finished reading is offered later without asking the model again; a card saved meanwhile stays; the result of a replaced version is not offered; nothing is kept of a deleted document

### AC-09 (US-01) — authorization; parent AC-77
**Given** a former member, a ревізор, or a document of another association
**When** a reading is asked for
**Then** it is refused and nothing is sent; a document of another association looks like a missing one; a card cannot name a reading of another document

### AC-10 (US-01) — domain invariant; parent AC-77
**Given** a document whose text gives orders to the model
**When** it is read
**Then** the answer passes the checks of a hand-typed card, a value that fails is dropped, and nothing else happens

### AC-11 (US-04) — happy path; parent AC-78
**Given** a file with two or more documents
**When** the model reads it
**Then** the form stays as it was, and every document found is listed with type, number, sum and pages; one found but not read is listed beside two that were; closing the list changes nothing

### AC-12 (US-04) — domain invariant; parent AC-79
**Given** the list of found documents of a PDF
**When** a член правління checks the page borders and presses «Розділити»
**Then** each part becomes a document with only its pages, and the original is gone, its file in the trash of the storage; a failure before that leaves the original whole and the new files are removed; every page belongs to some part and two parts may share one; a part with moved borders has no values

### AC-13 (US-04) — error; parent AC-80
**Given** a photo, a document with earlier versions, a value of the document in the text of a чернетка, a protocol outside чернетка that rests on it, a card changed meanwhile, or a damaged or locked PDF
**When** a split is asked for
**Then** it is refused with the reason and nothing changes

### AC-14 (US-04) — domain invariant; parent AC-80
**Given** пункти of several чернетки that rest on the original
**When** it is split
**Then** each of them rests on all the new documents, as one change per protocol

### AC-15 (US-03) — cross-context; parent AC-74, association-onboarding AC-28
**Given** an association whose storage is not connected or does not answer, or a stored file that is missing or changed
**When** a reading or a split is asked for
**Then** it is refused with that reason; the model gets no file and the card is unchanged

### AC-16 (US-04) — authorization; parent AC-81
**Given** a former member, a ревізор, a member of a вимкнене ОСББ, or a document of another association
**When** a split is asked for
**Then** it is refused and no file is created

### AC-17 (US-05) — happy path; parent AC-82
**Given** the window after a split
**When** a член правління presses «Зберегти картки й підтвердити суми»
**Then** each card is saved and the sums it shows are confirmed; a card without a total, or whose sums do not add up, is saved without a confirmation; an empty one is not saved; the window says so before the press

### AC-18 (US-05) — error; parent AC-82
**Given** a refusal, a broken field or a lost answer at one of the documents
**When** the press runs
**Then** a broken field stops it before anything is sent; a refusal is shown at its document and stops no other; typed text stays; the next press does only the rest

### AC-19 (US-03) — domain invariant; parent PRD §6.1
**Given** any reading or split, failed ones included
**When** it is written to the log
**Then** the log holds ids, a fixed error word, time, token counts and the model, and never a file name, a value or the provider's text

## 5.1 Error catalogue

Statuses are in [openapi.yaml](./contracts/openapi.yaml). Messages are those of `adapters/http/`; the web shows its own copy from `uk.ts`.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.reading_in_progress` | conflict | Модель уже читає цей документ | AC-07 |
| `governance.reading_limit_reached` | invariant | За добу вичерпано 100 запитів до моделі. Заповніть картку вручну або спробуйте пізніше | AC-07 |
| `governance.reading_unavailable` | conflict | Зараз документ не вдається прочитати. Заповніть картку вручну або спробуйте пізніше | AC-06 |
| `governance.reading_timeout` | conflict | Модель не встигла прочитати документ. Спробуйте ще раз або заповніть картку вручну | AC-06 |
| `governance.reading_refused` | conflict | Читання документів зараз не працює, повторна спроба не допоможе. Заповніть картку вручну | AC-06 |
| `governance.document_unreadable` | validation | У документі не вдалося нічого прочитати… (at a split: Файл не вдалося розділити…) | AC-06, AC-13 |
| `governance.document_not_splittable` | invariant | Цей файл не можна розділити. Завантажте документи окремо | AC-13 |
| `governance.document_superseded` | conflict | Цю версію документа вже замінено новішою. | AC-08, AC-13 |
| `governance.document_card_conflict` | conflict | Картку документа щойно змінили. Оновіть сторінку. | AC-08, AC-13 |
| `governance.document_in_text` | conflict | Спершу приберіть значення цього документа з тексту рішення. | AC-13 |
| `governance.document_in_use` | conflict | Документ використовується в протоколі, у шаблоні рішень або в даних фонду ОСББ, тому його не можна розділити. | AC-13 |
| `governance.drive_not_connected` | conflict | defined by association-onboarding | AC-15 |
| `governance.storage_unavailable` | conflict | Сховище файлів недоступне, спробуйте пізніше | AC-15 |
| `identity.not_current_member` | authorization | defined by identity | AC-09, AC-16 |
| `identity.board_only` | authorization | defined by identity | AC-09, AC-16 |
| `identity.association_disabled` | authorization | defined by identity | AC-16 |

A missing document, or one of another association, is a 404 without a code. A page range or `reading_id` that does not fit is
a 422 that names the field.

## 6. Non-functional requirements

| Aspect | Target | Measurement / source |
|---|---|---|
| A reading | ≤ 60 s, then an error | `readTimeout` 55 s + `recordTimeout` 4 s; `TestTimeBudgets` |
| A reading, p95 | ≤ 20 s (parent PRD §6) | `document_readings.duration_ms`; no measured value recorded |
| A split | ≤ 60 s | 43 s files + 5 s record + 10 s clean-up; `TestTimeBudgets`; not timed on real Drive |
| Requests to the model | 100 in 24 h per association, with proposals of texts | `readingsPerDay`; `TestReadingLimit`, `TestProposalAndReadingShareTheLimit` |
| Retry | one, after 429, 500 or 503 | `TestReadStatuses` |
| Documents in one file | ≤ 20 | `domain.MaxDocumentsInFile` |
| File size | ≤ 20 MB | `domain.MaxDocumentSize` |
| Parsing one PDF | ≤ 10 s, 768 MB (Linux), one at a time | `adapters/pdfpages`; `TestHostileFiles`, `TestMemoryBombs` |
| Accuracy | TBD (§8) | never measured |

## 6.1 Security / privacy

- **Data classification:** confidential; a file may hold personal data and leaves the server.
- **What goes outside:** on a press, the bytes and media type of the one file, to the Gemini API; not its name, the card or other
  documents. Google's terms as read in ADR-0021: on a paid project prompts do not improve its products and are kept 55 days.
  spilno cannot check that the key is paid. Public text: [privacy.md](../../privacy.md).
- **Personal data touched:** whatever the document prints; the counterparty may be a sole proprietor.
- **Authorization impact:** only a current член правління reads and splits; a ревізор does neither.
- **Abuse cases:**
  - Orders hidden in a document: the answer is parsed as card fields and starts nothing (AC-10).
  - A hostile PDF: parsed in a child process with limits and without keys (AC-13).
  - A document of another association: looks missing, nothing is sent (AC-09, AC-16).
  - Spending through repeated presses: the daily limit, and the monthly cap in the provider's console (AC-07).
  - A secret in an error text: no error of the SDK or the PDF library leaves its adapter (AC-19).
- **Security review:** part of the [review of T47](../board-protocol/_review/review-2026-12-27-t47.md); its last fixes were not reviewed again.

## 7. Metrics / KPIs

N/A - no KPI, baseline or target was recorded. The stored data allows: the share of saved cards that started from a reading, the
fields a person changed after one, and, with the comparison test, confidently wrong sums.

## 8. Open questions

- [ ] What is the accuracy on real Ukrainian documents, sums first? The default became `gemini-3.8-flash` without measuring reading. — owner: Andrii Opryshko, due: TBD
- [ ] Not tried on the real API: a photo close to 20 MB, a damaged or locked PDF, the two phrases that mark a bad file. — owner: Andrii Opryshko, due: before release (T47)
- [ ] A split of 20 parts on real Google Drive is not timed; above 43 s it is undone. — owner: Andrii Opryshko, due: TBD
- [ ] A file with more than 20 documents, or a blocked or cut answer, says «спробуйте пізніше», though a retry does not help (review, deferred). — owner: Andrii Opryshko, due: TBD
- [ ] Two splits of documents of one справа with crossed links may deadlock: one answers 500, nothing is lost (review, deferred). — owner: Andrii Opryshko, due: TBD
- [ ] Pages are counted after the model answers; if the counter is busy, the file shows as impossible to cut until read again (review, deferred). — owner: Andrii Opryshko, due: TBD
- [ ] Parent AC-75 still says «100 readings»; the code also counts proposals of texts, as parent AC-92 says. — owner: Andrii Opryshko, due: TBD
- [ ] `docs/self-hosting.md` does not say that parsing a PDF may need up to 768 MB for a moment (ADR-0022, consequences). — owner: Andrii Opryshko, due: TBD

## 9. Migration plan

- **New records:** readings and the parts found in a file, linked to a document version; a saved card may name a reading.
- **Existing records:** untouched, no backfill; `TestReadingMigrationsKeepCards` proves the cards.
- **Reversibility:** a rollback drops readings, parts and the link; cards stay. It does not undo a split: the original's file
  can be restored from the trash of Google Drive for 30 days.
- **Rollout:** one release. Without a key reading is off and cards are typed by hand.

## 10. RBAC and state machine

### Roles and actions

| Role | Ask for a reading | Split a file | Save and confirm a card | See a card and its marks |
|---|---|---|---|---|
| член правління | ✓ | ✓ | ✓ | ✓ |
| ревізор | ✗ | ✗ | ✗ | read only |
| former member, another association | ✗ | ✗ | ✗ | ✗ |

### States of a прочитання

- **started** — recorded before the file is sent; older than two minutes it no longer blocks.
- **succeeded** — holds the values, or the parts when several documents were found.
- **failed** — holds a fixed error word.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| — → started | член правління | press, no running reading, under the limit | AC-01 |
| started → succeeded | system | something was read | AC-01, AC-11 |
| started → failed | system | any failure | AC-06, AC-15 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| started → a second started | one reading of a version at a time | AC-07 |
| succeeded → a card revision without a person | a model never saves | AC-02 |
| failed → named by a card | a card starts only from a successful reading of this version | AC-09 |

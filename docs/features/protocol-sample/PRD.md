---
status: Draft
skill: ao-prd
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
stage: "03"
depth: "easy"
ticket: ""
retrospective: false
state: in progress
snapshot: "e3825cb, 2026-12-28"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# PRD — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance` (templates, proposals, the printer, the vote).
> **Builds on:** [protocol-pdf](../protocol-pdf/PRD.md) (the printed protocol, PR #109) · [decision-text](../decision-text/PRD.md) (proposals and шаблони рішення) · [change-history](../change-history/PRD.md).

## 1. Context

A шаблон рішення is a hint: it does not show what the protocol will look like, and the board sees the whole protocol only in its PDF.
The owner wants a text shaped like a real protocol, written by hand or made from an example, and the finished page beside the text being edited.

The feature turns templates into samples of items with named variables, makes the layout of the whole protocol a text the association can
change, makes both from an earlier protocol, allows tables in a text, and shows a preview that is the real PDF. The model writes wording only:
spilno puts in sums, dates, numbers and shares from cards, and a person saves every result.

**Running record.** The full specification and its changes live in board-protocol: US-20, AC-119–AC-135, ADR-0025 and T51 on the branch. This PRD
renumbers those criteria and says what the snapshot has. The owner answered «ок» to the parent documents on 2026-12-28; this PRD is a Draft.

**State.** Steps 1–6, the end-to-end scenario included, are committed and PR #113 is a draft awaiting the owner's review.

## 2. Goals

- The board sees the whole protocol, as it will be voted on, while its texts are written.
- A new protocol looks like the ones the board already signs, without a release of the program.
- No fact of an old protocol gets into a new one unnoticed.

## 3. Non-goals

- Fonts, margins, columns of the vote table, widths of a table's columns, merged cells — not settings (T51).
- Examples from an old `.doc` — neither spilno nor the model reads it (ADR-0025).
- Text that appears word by word — the owner wants a refresh after a ready answer.
- Unsaved typing in the preview — the screen says so instead.
- Filling a sample from a card without the model (T51).

## 4. User stories

Split from the one parent story US-20.

### US-01: See the whole protocol while writing
**As a** член правління **I want** the finished pages beside the texts **So that** I see what will be voted on before anybody votes.

### US-02: Write a sample of an item
**As a** член правління **I want** a text with named variables, tables included, instead of a hint **So that** a proposal keeps our wording.

### US-03: Make samples from an earlier protocol
**As a** член правління **I want** to give a file or a scan and get samples to edit **So that** I do not type them from nothing.

### US-04: Shape the protocol itself
**As a** член правління **I want** several layouts with one default **So that** protocols look like those the board signs.

### US-05: Keep it checked and private
**As a** ревізор **I want** to see samples, layouts and previews without changing them **So that** I can check how a protocol was made.

## 5. Acceptance criteria

«Snapshot» names what exists on the branch and its tests. Nothing here is released. The tests were found in the files, not run for this document.

### AC-01 (US-01) — happy path
**Given** a чернетка
**When** a член правління or the ревізор opens it
**Then** the whole protocol stands beside the texts as pages: header, attendance, agenda, items, vote tables, signatures; on a narrow screen it is the tab «Перегляд». It has the same words and breaks as the PDF of the vote, is made anew after each save, and the screen says that unsaved typing is not in it.
_parent AC-119_ · **Snapshot:** built: `TestPreviewIsThePDFOfTheVote`; screen and tab in `protocol-page.test.tsx` «the preview (AC-119–AC-121)».

### AC-02 (US-01) — domain invariant
**Given** a чернетка with an unconfirmed or missing value, «___», or an item without a name or «Вирішили»
**When** its preview is shown
**Then** it is shown all the same and each such place is marked by colour (an empty «Розгляд» or «Запропонував» is left out with its heading, as in the PDF of the vote); the preview takes no number, writes nothing to Drive or the protocol and starts no vote.
_parent AC-120_ · **Snapshot:** built: `TestPreviewShowsAndMarksWhatIsNotReady`, `TestPreviewMarks`, `TestMarksTheEmptyPlaces`.

### AC-03 (US-01) — happy path
**Given** an offered proposal
**When** the preview is shown with proposals
**Then** its texts stand in place of the saved ones, marked «пропозиція», several questions as several items; a switch shows the protocol without it, and the person's own text is unchanged.
_parent AC-121_ · **Snapshot:** built: `TestPreviewWithOfferedProposals`, `TestProposedNoteIsInTheMargin`; the switch: «shows the offered proposals unless switched off».

### AC-04 (US-02) — happy path
**Given** a current член правління
**When** they write a sample of an item in «Налаштування»
**Then** it holds «Розгляд», «Запропонував» and «Вирішили» with named variables such as {сума_рахунка} or {причина} and is shown inside a whole protocol; a proposal by it keeps its wording, and a variable becomes a value of a card, words from the documents or the comment, or «___».
_parent AC-122_ · **Snapshot:** built: `TestSampleTexts`, `TestWriterSendsASampleAsData`, `TestAVariableLeftInAnAnswerIsReported`, `TestPreviewSample`, `decision-templates.test.tsx`.

### AC-05 (US-02) — domain invariant
**Given** a sample or a layout that holds a number, sum, date, company or name typed as text
**When** it is saved, used for a proposal or shown in a protocol
**Then** saving lists them and needs a second press; a proposal highlights each one that came from the sample; the preview marks them.
_parent AC-123_ · **Snapshot:** built: `TestSampleTexts`, `TestProtocolLayoutTypedFacts`, `TestAnOldFactOfASampleStaysMarked`, `TestAnOldFactOfAnExampleStaysMarked`.

### AC-06 (US-03) — happy path
**Given** a `.docx`, a PDF with text or pasted text of an earlier protocol
**When** a член правління chooses it as an example
**Then** spilno itself takes out the text with its tables, splits it into the layout and its questions, and replaces sums, dates, numbers, companies and names by named variables, each listed and changeable back; nothing has gone to Google and nothing is stored.
_parent AC-124_ · **Snapshot:** built: `domain/example_test.go`, `adapters/docx/docx_test.go`, `TestReadExampleStoresAndSendsNothing`, `from-example.test.tsx`.

### AC-07 (US-03) — domain invariant
**Given** the text of an example with its facts replaced
**When** the person presses «Скласти зразки із цього тексту»
**Then** exactly the text they see goes to Google and the answer stands in editable fields; a fact that was not in the sent text is reported; nothing is saved before «Зберегти»; without Gemini the text can be edited and saved as it is.
_parent AC-125_ · **Snapshot:** built: `TestComposeSendsExactlyTheTexts`, `TestComposeWithoutTheModel`, `from-example.test.tsx` «sends exactly what stands in the fields».

### AC-08 (US-03) — error
**Given** a file of another kind (an old `.doc` too), one that is too large or unpacks to too much, or a text whose parts are not recognised
**When** it is chosen as an example
**Then** the file is refused with the reason, a `.doc` with the advice to save it as `.docx` or PDF; an unrecognised text is shown whole to be divided by hand; no request goes to Google, and links, macros and embedded files are never opened.
_parent AC-126_ · **Snapshot:** built: `TestTextRefuses`, `TestTextBomb`, `TestReadExampleStoresAndSendsNothing`, `from-example.test.tsx` «refuses a PDF of too many pages».

### AC-09 (US-04) — happy path
**Given** a current член правління
**When** they open «Вигляд протоколу» in «Налаштування»
**Then** they can add, change and delete layouts, at most 10, and choose the default, each with its result beside it; the standard layout is always there and cannot be changed or deleted; a change over somebody else's is refused.
_parent AC-127_ · **Snapshot:** built: `TestProtocolLayouts`, `TestProtocolLayoutLimitAndDefaultUnderConcurrency`, `protocol-layouts.test.tsx`.

### AC-10 (US-04) — legal competence
**Given** the text of a layout
**When** it is saved without a part every protocol needs (name of the association, number, date, attendance, agenda, the item's name, «Запропонував», vote table, «Вирішили», signatures), or with an unknown or misplaced variable
**Then** it is refused, every reason is named at once, and what was typed stays.
_parent AC-128_ · **Snapshot:** built: `TestParseLayoutRefuses`, `TestProtocolLayoutInvalid`, `protocol-layouts.test.tsx`.

### AC-11 (US-04) — happy path
**Given** several layouts
**When** a protocol is being formed
**Then** it uses the default until a член правління picks another; when the picked one is deleted it uses the default again, and the deletion says how many protocols that concerns.
_parent AC-129_ · **Snapshot:** built: `TestProtocolLayouts`, `protocol-layouts.test.tsx` «tells how many protocols being formed follow a deleted layout».

### AC-12 (US-04) — domain invariant
**Given** a protocol whose vote has started
**When** its layout is changed or deleted, or another default is chosen
**Then** the PDF voted on and the final one keep the layout the vote started with; after a return to чернетка the current one is used.
_parent AC-130_ · **Snapshot:** built: `TestVoteKeepsItsLayout`, `TestDeletingALayoutLeavesVotedAndSignedProtocols`, `TestStartPollRoundWhileTheLayoutChanges`.

### AC-13 (US-02) — domain invariant
**Given** templates saved before samples
**When** «Зразки» are opened
**Then** each is there with its name, note, areas and document, without texts, and proposes as before.
_parent AC-131_ · **Snapshot:** built: `TestSampleMigrationKeepsTemplates`, `TestWriterSendsASampleAsData`.

### AC-14 (US-05) — authorization
**Given** a person who is not a current член правління, or a sample, layout or protocol of another association
**When** a preview, sample or layout is opened or changed
**Then** it is refused as in parent AC-67; the ревізор sees them, changes nothing and sends nothing to Google.
_parent AC-132_ · **Snapshot:** built: `TestPreviewAccess`, `TestProtocolLayoutRoles`, `TestExampleOperationsAreOfTheBoard`, `TestAddItemsFromSamplesIsScoped`; logs: `TestPreviewLogsNoText`, `TestSamplesLogNoText`, `TestProtocolLayoutsLogNoText`.

### AC-15 (US-03) — domain invariant
**Given** a scan or a photo of an earlier protocol
**When** a член правління chooses it as an example
**Then** the screen says that the whole file, with names, signatures and sums, will go to Google, and nothing is sent without a separate press each time; every fact left in the answer is reported before saving.
_parent AC-133_ · **Snapshot:** built: `TestComposeFromScan`, `from-example.test.tsx` «goes to Google only by its own press, each time anew».

### AC-16 (US-03) — traceability
**Given** an example with several questions
**When** the samples are made from it
**Then** each question of a different structure is a sample of its own and alike ones are one; the original is kept beside them and can be opened, unless the person unticks it; in a protocol several samples can be picked at once, each becoming an item with that sample chosen and with empty texts.
_parent AC-134_ · **Snapshot:** built: `TestKeepExampleFile`, `TestKeepExampleFileFails`, `TestAddItemsFromSamples`, `add-from-samples.stories.tsx`.

### AC-17 (US-02) — cross-context
**Given** a text of an item, a sample or a layout
**When** a person inserts a table, or a proposal follows a sample that has one
**Then** it is a table with a heading and borders on the screen, in the preview and in the PDF, its heading repeated on a new page; its sums are values of document cards, marked and checked before the PDF as elsewhere, and «|» in a value makes no cell.
_parent AC-135_ · **Snapshot:** built: `adapters/pdf/table_test.go`, `TestValueInATableCell`, `TestSplitTables` and `tables.test.ts` over one table of cases.

### AC-18 (US-02) — domain invariant
**Given** a proposal that holds a fact from the sample as plain text
**When** it is shown
**Then** the fact is highlighted like one found nowhere, not only listed.
_parent AC-87, changed_ · **Snapshot:** built: `proposal.test.tsx` «highlights a fact taken from the sample and says «зі зразка»».

### AC-19 (US-02) — happy path
**Given** a current член правління
**When** they open «Зразки» or ask for a text
**Then** a new sample can start empty, from an example or from one of the three beginnings and needs a note or a text of «Вирішили»; the proposal names the sample it used.
_parent AC-90 and AC-91, changed_ · **Snapshot:** built: `decision-templates.test.tsx`, `from-example.test.tsx` «opens from the beginnings of a new sample».

### AC-20 (US-02) — error
**Given** an example, sample or layout that holds orders to the model
**When** it is used
**Then** the orders are only data: they change neither the form of the answer nor which values may stand in it.
_parent AC-94_ · **Snapshot:** built: `TestComposeSendsTheTextsAsData`, `TestWriterSendsASampleAsData`, `TestAVariableLeftInAnAnswerIsReported`.

### AC-21 (US-05) — traceability
**Given** a sample or a layout
**When** it is added, changed, made the default or deleted
**Then** «Історія» shows who did it, with the old and new text; a save that changes nothing writes nothing.
_T51, no parent AC_ · **Snapshot:** built: `TestHistorySampleTexts`, `TestHistoryProtocolLayouts`, `TestKeepExampleFile`.

## 5.1 Error catalogue

All codes exist in the snapshot's `errors.go` files. The first five are new. Messages of the new ones are from the parent delta.

| Code | Kind | Message or meaning | AC |
|---|---|---|---|
| `governance.example_invalid` | validation | «Файл не вдалося прочитати. Потрібен .docx до 10 МБ.» | AC-08 |
| `governance.layout_conflict` | conflict | «Вигляд щойно змінили. Оновіть сторінку.» | AC-09 |
| `governance.layout_invalid` | validation | «У тексті бракує обов’язкових частин.» | AC-10 |
| `governance.layout_limit_reached` | invariant | «Вже є 10 виглядів. Видаліть непотрібний, щоб додати новий.» | AC-09 |
| `governance.sample_facts_unconfirmed` | invariant | «У тексті є числа, дати або назви. Перевірте, чи мають вони бути в кожному протоколі.» | AC-05 |
| `governance.transition_not_allowed` | invariant | «Перегляд є лише для чернетки.» | AC-01 |
| `governance.settings_missing` | invariant | the settings of the association are incomplete | AC-01 |
| `governance.draft_revision_conflict` | conflict | the протокол changed since it was shown | AC-11, AC-16 |
| `governance.template_conflict` | conflict | somebody else changed the sample | AC-19 |
| `governance.template_limit_reached` | invariant | 20 samples already | AC-19 |
| `governance.file_invalid` | validation | the scan or the original is too large or of another kind | AC-15, AC-16 |
| `governance.reading_limit_reached` | invariant | the shared limit of 24 hours is reached | AC-07, AC-15 |
| `governance.reading_unavailable` | conflict | Gemini is off or does not answer | AC-07, AC-15 |
| `governance.reading_timeout` | conflict | no answer in time | AC-07, AC-15 |
| `governance.reading_refused` | conflict | Gemini refused the text or file | AC-07, AC-15 |
| `governance.drive_not_connected` | invariant | there is no Drive to keep the original in | AC-16 |
| `governance.storage_unavailable` | conflict | Drive does not answer; the samples stay saved | AC-16 |
| `identity.not_current_member` | authorization | the person is not on the current roster | AC-14 |
| `identity.board_only` | authorization | the ревізор tries to change something | AC-14 |
| `identity.association_disabled` | authorization | the ОСББ is вимкнене | AC-14 |

## 6. Non-functional requirements

Specified limits (ADR-0025 and the parent contract delta). They are in the code; the latency and bundle rows are not measured.

| Aspect | Target | Measurement |
|---|---|---|
| `.docx` example | ≤ 10 MB; ≤ 5 MB unpacked text part; ≤ 1,000 entries; ≤ 100,000 characters | `TestTextRefuses`, `TestTextBomb` |
| Scan or photo | ≤ 20 MB | `TestComposeFromScan` |
| Composition | the model is given 55 s | `readTimeout`; no test of the deadline for compositions |
| Requests to the model | ≤ 100 in 24 hours, shared with readings and proposals | `TestCompositionsShareTheLimit` |
| Samples / layouts | ≤ 20 / ≤ 10 per association | `TestDecisionTemplateLimit`, `TestProtocolLayoutLimitAndDefaultUnderConcurrency` |
| Table in a text | ≤ 8 columns, more are printed as plain lines | `TestNineColumnsAreLines` |
| Latency of a preview | TBD; ADR-0025 expects «well under a second for two pages», not measured here | — |
| Web bundle | the PDF library about 400 KB compressed (ADR-0025 estimate), loaded only with the preview | TBD |

## 6.1 Security / privacy

- **Data classification:** confidential; old protocols hold names, signatures, sums, sometimes apartment numbers.
- **Personal data touched:** texts and files of examples. A text example is cleaned by spilno first; a scan is not.
- **Authorization impact:** the ревізор may ask for the preview of an unsaved sample, which is a write-shaped request: one exception in `identity` (`previewSample`, `identity/domain/access.go`).
- **Abuse cases:**
  - An archive that unpacks to gigabytes, or a file with macros or outside links: refused or ignored, never opened.
  - Orders to the model inside an example: data only, the answer passes the same checks.
  - A sample or preview of another association: answers as a missing one.
  - Text of a protocol in logs, errors, traces or metrics: only ids, codes, durations and tokens are allowed.
- `docs/privacy.md` on the branch already describes the feature and merges with it.
- **Security review:** Required before the PR is ready; not done.

## 7. Metrics / KPIs

N/A - no baseline or target was recorded. The one stated measure is a test condition: an old sum put back by a fake model at every step never stands unmarked.

## 8. Open questions

Differences between the documents and the code. Owner of all: Andrii Opryshko; due: before PR #113 is ready.

- [ ] **AC-94.** T51 and ADR-0025 call it changed, but AC-94 and AC-97 still say «template».
- [ ] **«One press saves the rest»** (AC-16) is one request per sample, so part may stay unsaved with its reason. The AC does not say so.
- [ ] **Admin off the roster.** AC-14 refuses everybody who is not a current член правління, but the access rules let the admin of an installation read without being on the roster (`identity/domain/access.go`, `Decide`), so also the preview. Older than this feature; no test covers the preview for the admin.
- [ ] **Latency target of a preview** is not set.

## 9. Migration plan

- New records: layouts of an association, and one record per request to compose samples (no text in it).
- Existing шаблони рішення become samples without texts and propose as before (AC-13); nothing is backfilled.
- Votes started earlier hold no layout text and are printed with the standard layout as it was then.
- Rollback drops the layouts, the texts of samples and the links to originals; protocols and PDFs already made stay. Files on Drive are not undone by a database rollback.
- One PR for everything, the owner's choice; a dump of the server's database before the merge (the owner's prompt).

## 10. RBAC and state machine

### Roles and actions

| Role | Preview of a protocol | Samples and layouts | Example, composition, original | Pick a layout or samples in a чернетка |
|---|---|---|---|---|
| член правління | ✓ | ✓ | ✓ | ✓ |
| ревізор | ✓ | read only, unsaved preview allowed | ✗ | ✗ |
| not on the current roster | ✗ | ✗ | ✗ | ✗ |

### States

The states of a protocol are the parent's; the feature adds none.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| чернетка → vote | член правління | as in [protocol-pdf](../protocol-pdf/PRD.md); the layout text is copied into the vote | AC-12 |
| vote → чернетка | член правління | as before; the current layout applies again | AC-12 |

### Refused

| What | Why refused | AC |
|---|---|---|
| Preview of a protocol that is not a чернетка | it already has its PDF | AC-01 |
| Another layout for a started vote | what was voted on never changes its look | AC-12 |

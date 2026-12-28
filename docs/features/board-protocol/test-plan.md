---
status: Draft
owner: "Andrii Opryshko"
reviewers: ["Andrii Opryshko"]
updated_at: "2026-10-29"
feature_size: "L"
---

# Test plan — board-protocol

> **Inputs:** [PRD](./PRD.md) §5 (37 Stage 1 acceptance criteria + 24 deferred to Stage 2), §6 NFRs ·
> [sad.md](./sad.md) §6 flows 1-13 and the coverage table · [data-model.md](./data-model.md) entities ·
> `target_surfaces: [backend-service, web-frontend, worker]`, so the UI tiers apply.

Stage 1 of board-protocol turns a conversation and case documents into a protocol draft whose proposed
numbers wait for a person's confirmation, runs an informal poll, prints with a reserved number, and locks
the protocol when the signed scan and the meeting facts are uploaded; a draft can be withdrawn. Every
Stage 1 criterion below has at least one test that `implement-tasks` writes red first.

## Levels

| Level | Scope | Strategy (generic — no tool names) |
|---|---|---|
| Unit | Pure governance domain logic: the lifecycle state machine, readiness rules, the final-amount choice rule, the fact validator, poll rounds and tallies, field validators. | In-memory, no I/O; table-driven cases per rule. |
| Integration | A use case through its module against the real database it owns, plus the worker jobs. | A fresh migrated ephemeral database per test (the repo's existing per-test database helper); external services (text generation, file storage, document rendering, sign-in provider) replaced by in-process fakes behind their ports. |
| Contract | The HTTP surface against the feature's OpenAPI delta (shapes, problem bodies, the same body for a missing and a forbidden id) and the worker job payloads against `contracts/events.md`. | Validate real responses and enqueued payloads against the agreed documents; no hand-rolled stubs. |
| E2E | A full lifecycle through the public API with a signed-in member. | Real core service and ephemeral database; fakes for the external services. |
| Load | Only the numeric NFRs of PRD §6. | The load tool already in the repo, or a load-testing tool appropriate for the stack. |
| Component | A UI piece in isolation: poll label and tally, slot origin/status, readiness card, registry entry. | Render in the repo's component harness with its accessibility checks; assert output + interaction. |
| Visual-regression | <!-- N/A: the repo has no approved visual baseline yet; the component tier covers states --> | — |
| E2E-through-UI | The user-story flows driven through the rendered web app. | Real web app + core service + ephemeral database; external services faked. |

## AC coverage

Expected outcomes are in plain words. «Fake generator» = the in-process fake of the text-generation service.

### US-01 — roster and settings

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-42 domain invariant | missing settings are named all at once | unit | the meeting form, signers and register start that are missing are listed together |
| AC-42 | first draft is refused until settings are saved, then the print copy carries the meeting form | integration | refused with a link to the settings; after saving, the print copy shows it and nothing is compared against them |
| AC-42 | settings gap sends the member to the settings page | e2e-through-UI | the refusal lists the gaps and its link opens the settings |
| AC-83 authorization | the admin off the board saves the settings (`cmd/api/installation_test.go` `TestInstallationAdminOffTheBoardSavesTheSettings`; `platform/postgres/settings_author_migration_test.go`) | integration | saved with no author; a protocol and a document are refused `identity.board_only`; the migration keeps the revisions |
| AC-98 happy path | the date and the file are marked, the головуючий is not, a blocked upload marks nothing (`features/governance/documents/document-upload.test.tsx`; `protocols/meeting-dialog.test.tsx`; `protocols/protocols.test.tsx`; the split: `documents/documents.test.tsx`; the template form: `settings/decision-templates.test.tsx`) | component | a «*», `aria-required` and the note on the required field only |
| AC-02 error | roster entry without a term start or with the end before the start names every broken field | unit + contract | rejected; each broken field is named in one answer |

### US-12 / US-09 — conversational drafting and pre-fill

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-21 domain invariant | amount and counterparty are pre-filled as «from document, unconfirmed» with the quoted fragment | integration (fake generator) | both slots carry origin «document», status unconfirmed, fragment and link |
| AC-21 | ready-to-sign is refused while any proposed slot is unconfirmed | unit | readiness lists every unconfirmed slot |
| AC-21 | slot origin and status are shown on the slot | component | «from document, unconfirmed» badge with a link; confirming flips it to confirmed |
| AC-22 happy path | final-amount choice rule picks the full billed amount | unit (table: with/without VAT, superseded estimate, advance vs full, non-VAT contractor, no invoice yet) | the latest-dated full-cost document wins; the other values are listed with their documents |

### US-14 — document library and card

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-45 happy path | a PDF, JPEG or PNG uploaded to the library belongs to no справа and opens with an empty card | integration + component | listed first; another kind, an empty or an oversized file is refused and nothing is stored |
| AC-46 happy path | documents of a справа from before the library are listed after the migrations | integration (migrate over existing rows) | the latest version is listed once with its earlier versions; the справа still shows it |
| AC-47 domain invariant | a new version starts its card without date, amounts and confirmations | unit + integration | the earlier card is unchanged and read-only; replacing or changing a replaced version is refused |
| AC-47 | two concurrent new versions of one document | integration | one succeeds, the other is refused and its stored file is removed |
| AC-48 happy path | a card is saved with its author and time, every broken field is named at once | unit + contract | empty fields are allowed |
| AC-49 domain invariant | one sum with and without VAT | unit web (table: ticked, unticked, a half kopiyka, a sum not divisible by 6) + component | VAT = total / 6 half up, net = total − VAT, integers only; both shown; unticked stores the total only |
| AC-49 | manual mode and one «Підтвердити» | unit web + component | a card that fits neither case opens with three fields, opening it saves nothing; the button is inactive with its reason while the sums do not add up |
| AC-49 | `all` confirms every amount at once, a changed amount loses only its own confirmation | unit (table) + integration | the other amounts keep who and when; all or nothing; a card without amounts is refused |
| AC-50 domain invariant | the state of the amounts | unit (table: equal, one kopiyka off, one missing, none, no card) | «Підтверджено» only with every present amount confirmed and no difference |
| AC-51 error | a save and a confirmation from a stale revision | integration (concurrent) + component | one wins; what the second person typed stays on the screen |
| AC-52 authorization | another association lists, opens, saves, confirms and uploads a version | integration | nothing is listed; the answer is the same as for a missing id |
| AC-53 happy path | search, type and «Лише непідтверджені» across pages | integration + component | newest first, no document lost or repeated between pages; `%` and `_` are plain characters |
| AC-54 happy path | the document is shown beside the card | component | PDF and image shown; a storage failure leaves the card usable with a download link |
| AC-45, AC-48–AC-50 | upload, fill the card with one sum, confirm, find it in the library | e2e-through-UI | the library shows «Підтверджено» and the sum |
| AC-68 domain invariant | a document with two versions is deleted | integration + component | versions and cards are gone, files are moved to the trash (fake storage, its failure ignored); the dialog asks first, cancel deletes nothing |
| AC-68 | deletion is refused while something rests on the document | integration (table: linked item, earlier value, assistant turn, справа of a protocol outside чернетка) + component | `governance.document_in_use`, nothing removed; the protocols are named |
| AC-68 | another association deletes it | integration | the answer is the same as for a missing id |
| AC-68 | a link and a deletion at the same moment | integration (concurrent) | exactly one succeeds; no link to a removed document |
| AC-68 | upload, delete on the page, delete in the list | e2e-through-UI | after the confirmation the document is not listed |

### US-16 — a model fills the card

No test, e2e or CI run reaches Gemini: a fake reader behind the port, and recorded answers of invented documents for the adapter.

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-69 happy path | a recorded answer becomes a proposal | unit (PDF, scan, photo; empty fields; a malformed answer) | values as printed; a malformed answer is an error |
| AC-69 | an upload and a new version send nothing | integration | the fake reader was not called |
| AC-70 domain invariant | a reading leaves the card and a draft unchanged until a save | integration + component | same card revision and text; after the save the sum is «не підтверджено» |
| AC-71 domain invariant | replace all or only empty | unit web (table) + component | amounts move as one group; closing the window sends nothing; an equal confirmed sum stays confirmed |
| AC-72 happy path | the mark follows the value | unit web + integration | gone after an edit; `reading_id` kept by a confirmation, absent on a new version |
| AC-73 domain invariant | printed sums | unit (table: separators, 7 %, ПДВ off by a kopiyka, several totals, a foreign currency, `1.234`) + component | nothing guessed or recomputed; the reason is shown |
| AC-74 error | each failure of the provider | unit (table: 400, 401, 402, 403, 429, 500, 503, 504, timeout) + component | only 429, 500 and 503 are retried, once; the form keeps what was typed |
| AC-75 domain invariant | the daily limit and a second reading at once | integration (concurrent) | nothing sent; a row left by a stopped process does not block for ever |
| AC-76 error | closed, edited, replaced and deleted while reading | integration + component | offered again without a call; nothing overwritten; no row of a deleted document |
| AC-77 authorization | another association, a former member, a document with orders | integration | the reader is not called for the first two; the third passes the ordinary checks |
| AC-74, §6.1 | the provider's error text and the answer stay out of the log | integration (captured log) | only ids, class, duration, tokens |
| AC-78 happy path | an answer with two documents | unit (recorded answer; overlapping, missing and impossible pages) + component | the form is untouched; both are offered with their pages |
| AC-79 domain invariant | a split makes one document per part and removes the original | integration + component | own files, copied values unsaved; a moved border has no values; a page without a document is refused |
| AC-79 | a failure at each step, and two splits at once | integration (fault injection, concurrent) | the original is whole and no file is left, or the split is complete |
| AC-80 error | photo, earlier versions, drafts and later protocols | integration (table) + component | items of a чернетка rest on all new documents; a value in the text or a protocol outside чернетка refuses |
| AC-80, §6.1 | a damaged, encrypted or endless PDF | unit | refused in bounded time |
| AC-81 authorization | another association, a former member | integration | the same answer as for a missing id; nothing is stored |
| AC-82 happy path | one press for every document of a split | component | each card saved, its shown sums confirmed at the saved revision; no total, sums that differ, and an empty card are named and not confirmed |
| AC-82 | a refusal, a broken field or a lost answer at one of three documents | component | shown at that document, the others are done, typed text stays, the next press sends only the rest |
| AC-78, AC-79, AC-82 | upload one file with two documents in an item, read, split, confirm both in one window, go back | e2e-through-UI | two documents with confirmed sums in the item, the original gone |
| AC-69–AC-72 | upload, read, save, confirm | e2e-through-UI | the library shows «Підтверджено» |

Accuracy is measured apart, by hand, on the product owner's documents outside the repository (ADR-0021).

### US-17 — the texts of an item are proposed

No test, e2e or CI run reaches Gemini: a fake writer behind the port, and recorded answers of invented documents for the adapter.

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-26 happy path | documents, a comment and a template become three texts | unit (recorded answers) + integration + component | the request holds what the (i) names and nothing else; nothing is sent without a press |
| AC-84 domain invariant | a proposal changes nothing until taken | integration + component | same wording, cards and revision; after «Зберегти» the wording names the proposal; a name typed before stays |
| AC-85 domain invariant | references, computed sums, invented references | unit (table: foreign document, field the card lacks, minus, one term missing, result zero or less, a document's money counted twice, the opening, the joints, a reference that cannot be read) + unit of the notation (parse, write and read back, braces in the data) + integration | only allowed references survive, others are «___» and reported; one unconfirmed term marks the sum and blocks the PDF |
| AC-86 domain invariant | the share | unit in Go and in the web over one table (percent that differs by a kopiyka, an exact half, the largest sum) | equal results; a later change of the template changes no text |
| AC-87 domain invariant | facts typed as text | unit (table: `3 354,90`, `№ 7`, «п'ять тисяч», «5 травня», «ТОВ «Приклад»», «без ПДВ», a date from the comment, the address from the template, plain prose, multipliers, fractions, number symbols, a number beside a sum, a quote never closed, another case form of a number) + component | each found once with its origin; plain prose is not |
| AC-88 happy path | other documents' sums | component | every document with its sum and whether it is used |
| AC-89 happy path | two questions applied | integration (fault injection, concurrent edit, unlink, delete) + component | items after this one with their documents, or nothing changed |
| AC-90 happy path | templates are added, changed, deleted | integration + component | the 21st, a stale change, one area without the other and a part over the whole are refused; the basis document cannot be deleted |
| AC-91 happy path | picked and automatic | integration + component | one or all templates are sent; an unknown name in the answer counts as none |
| AC-92 error | each failure, too many files, the shared limit | unit (table) + integration (concurrent with a reading) + component | nothing sent over a limit; typed text stays; reasons on (i) |
| AC-93 error | closed, edited, unlinked and deleted meanwhile | integration + component | offered again without a call, or not offered with the reason; nothing overwritten; no row of a deleted item |
| AC-94 authorization | another association, a former member, the ревізор, orders in every input | integration | the writer is not called for the first three; the fourth passes the ordinary checks |
| AC-94, §6.1 | texts, the comment and the provider's error stay out of the log | integration (captured log) | ids, class, counts, duration, tokens only |
| AC-95 domain invariant | three texts of new and earlier drafts | integration (migrate over existing rows) + unit («Перед PDF», changed sums) + component | the earlier text is in «Вирішили»; all rules look at all three |
| AC-96 happy path | ЄДРПОУ on the card | unit (8, 7, 10 digits, letters) + integration + component | kept by a confirmation, copied to a new version with the counterparty name; the refused number is not in the log |
| AC-97 happy path | questions, answers, a wish, several rounds | integration (a failed round, an outdated or foreign proposal, a fourth question, an order in an answer, the 8,000 limit, the template kept, picked anew or deleted) + component | the earlier proposal stays on failure; an answer given two rounds ago still counts as the person's; what was typed is not in the log |
| AC-26, AC-84–AC-91, AC-97 | template, documents, comment, proposal, one refinement, save | e2e-through-UI | the item holds the three texts with confirmed sums and «Перед PDF» has no line left |
| AC-100 domain invariant | no number before the vote ends; the next number; concurrent finishes; the start number locked while one is held | integration (concurrent) | one sequence without duplicates; void copies hold nothing |
| AC-101 domain invariant | a free and a taken number in готовий до підпису; refused in other states | integration + component | a new final PDF, the old void; «номер зайнятий» |
| AC-102 happy path | the preview holds every part of the layout, no number and the mark on every page; long texts and tables run over pages; Ukrainian letters and typed markup | unit on the text of the file | nothing is missing, cut or read as markup; no result of a vote |
| AC-102 | a card, requisite, setting or board changed afterwards | integration | the file and `poll_rounds.frozen` are the same |
| AC-103 domain invariant | return from both states, then a second preview | integration + component | no number; old votes kept and not counted; every earlier PDF «недійсний» |
| AC-104 error | storage down, a failed transaction, two presses, a card or a number changed between the layout and the write, for every action that makes a PDF | integration (fake storage) | all saved, or nothing and no file |
| AC-105 domain invariant | sums in words | unit, one shared table in Go and the web | the same words; the model sets only the flag |
| AC-106 authorization | the ревізор, the admin off the board, a stranger, a second association, for every action | integration | refused; nothing of another association is seen |
| AC-115 happy path | finish with and without missing votes; who closed the round; the signature block | integration + unit on the file + component | number and final PDF, preview void, готовий до підпису; the warning counts members |
| AC-116 domain invariant | a new date; the board differs on it; a text inserts the date; a date typed by hand | integration + unit on the file + component | a new PDF with the new date in the heading and the inserted places; board, head, typed text and `frozen` unchanged; warnings only where they apply |
| AC-117 happy path | numbers out of date order, ties, a signed protocol among them | integration + component | numbers follow the dates from the start value and skip the signed one; all PDFs renewed |
| AC-118 error | something changes between the list and the accept; a failure in the middle | integration | `renumbering_changed` with nothing changed |
| AC-100–AC-103, AC-115–AC-117, AC-31 | preview, vote, finish, number changed, date changed with its warnings, return, second preview, finish; two protocols numbered against their dates are renumbered | e2e-through-UI (`apps/web/e2e/protocol-draft.spec.ts`) | the second vote is empty; the released number is given again; the renumbered PDFs are new and the old ones void |
| AC-119, AC-120 | the preview against the PDF of the vote; blanks, unconfirmed and missing values, empty texts; no write | unit (words and places in both files) + integration (row counts, fake Drive not called, revision) + component | the same words at the same places; every such place marked; nothing changed |
| AC-121 happy path | one and several questions of a proposal, the switch | integration + component | the proposal's items stand marked in place; without the switch the saved texts |
| AC-122 happy path | a sample in the request; known, free and left-over variables | unit (recorded answers) + integration + component | values are references; a variable left in the answer is «___» and reported |
| AC-123 domain invariant | **an old sum, number, date, company and name** in a sample and a layout, and a model that puts them back | unit (table, names of people included) + integration through read → compose → save → proposal → preview | listed on saving, highlighted in the proposal, marked in the preview; never unmarked |
| AC-124 happy path | invented `.docx`: one question, three questions, the headings «Слухали» and «Розгляд» | unit | layout, questions and facts as expected; nothing stored; the model is not called |
| AC-125 domain invariant | the sent text, an answer with a new fact, Gemini off, a failure, the shared limit | integration (fake) + component | sent = shown; the fact is reported; the text can be saved without the model |
| AC-133 domain invariant | a scan before and after its own press; an answer that keeps an old sum and a name | integration (fake) + component | not called before the press; each fact left is reported |
| AC-134 happy path | different and alike questions, one left out, the original kept, unticked, failing, deleted with the last sample; several samples picked | integration (fake Drive) + component | samples as expected; no stray file; items all or none |
| AC-135 happy path | tables: borders, page break, eight and nine columns, a lone «&#124;», «&#124;» in a value, a card sum and an unconfirmed one in a cell | unit, one shared table in Go and the web + component | the same cells in both; rules of AC-61–AC-65 hold in a cell |
| AC-126 error | a `.doc`, not a zip, over 10 MB, a zip bomb, 1,001 entries, broken XML, no text, an external relation, a macro, unknown headings | unit + integration | refused with a reason or ignored; memory stays bounded |
| AC-127, AC-129 | layouts added, changed, made default, picked, deleted; the 11th; a stale change; two defaults at once | integration (concurrent) + component | one default; чернетки of a deleted layout follow it |
| AC-128 domain invariant | each required part missing, an unknown, doubled and misplaced variable, unpaired marks, markup in a value | unit (table) + component | every reason at once; typed markup stays text |
| AC-127 | the standard layout read by the printer | unit, against the pages of T49 | the same words at the same places |
| AC-130 domain invariant | a layout changed and deleted during and after a vote; a round frozen without one; a return | integration | the PDFs keep the layout of the vote; after a return the current one |
| AC-131 domain invariant | templates made before | integration (migrate over existing rows) | the same request as before, without texts |
| AC-132 authorization | another association, a former member, the ревізор, for every operation; the captured log | integration | refused or read-only; ids, classes and counts only |
| AC-119–AC-130 | example → sample → protocol → proposal in the preview → save → own layout → PDF of the vote | e2e-through-UI | the PDF has the layout's heading and the new sum, not the old one |

Quality is checked apart, by hand, on invented cases with the owner's permission (ADR-0023).

`adapters/gemini/propose_eval_test.go`, first run by hand on 2026-12-27 on both models (ADR-0023). CI runs only its stub tests (recorded good answers pass, spoiled ones are caught). The hand run, from `services/core`, with `GEMINI_API_KEY` in the environment and an existing folder outside the repository:

```
SPILNO_PROPOSE_EVAL_DIR=$HOME/spilno-propose-eval go test -count=1 -timeout 20m -v -run TestProposeByHand ./internal/governance/adapters/gemini
```

- **Sent:** only the ten invented cases of the file, their 11 pages drawn as PNG by the test. `GEMINI_MODEL` picks the model; one case: `-run 'TestProposeByHand/05'`.
- **Again for 02, 05 and 08**, three times each, after a change to what they failed on: `SPILNO_PROPOSE_EVAL_DIR=$HOME/spilno-propose-eval go test -count=3 -timeout 20m -v -run 'TestProposeByHand/(02|05|08)$' ./internal/governance/adapters/gemini`. Each of the three writes its own results file with its own total of 3 cases.
- **Requests:** 10, at most 20 when each is retried once.
- **Estimate:** measured on 2026-12-28, about 26,000 tokens in and 2,700 out on `gemini-3.8-flash` (the default): $0.03 until 2026-12-31, about $0.06 from 2027-01-01 (prices of ADR-0021). `gemini-3.5-flash-lite` cost $0.025 on 2026-12-27, in the older format. With every answer at the output limit: $0.83 on flash-lite, $2.51 on 3.8-flash (2027).
- **Results:** `propose-<model>-<time>.md` in that folder, the texts with the card values for a person to read. The console has pass or fail per check, tokens and times only; a failed check fails the test after all cases have run.

### US-15 — the protocol page

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-55 happy path | a date opens a чернетка with one empty item | integration + component | the meeting and the draft are created together or not at all; missing settings are named; an open protocol of the same date is shown with a link; the server is asked for the chosen date, a failed check is said, and nothing is refused |
| AC-56 domain invariant | the date and the головуючий of a draft change | integration + component | roster and text follow; a головуючий not on the board that day is refused at the field; summer and winter time keep the calendar date |
| AC-57 happy path | an item is added and deleted | integration + component | numbered without gaps; its documents stay in the library |
| AC-58 happy path | several documents on one item, one document on several items | integration + component | newest version shown; an earlier version of a linked document is not added again; the library names the protocols; a failed link after an upload is explained |
| AC-59 happy path | a text with inserted values is saved and read back | unit (tokens to fragments and back, a damaged token) + integration + component | author and time kept; a value of another item or association is refused; typed text survives a conflict |
| AC-60, AC-61 domain invariant | what the text shows and what changed | unit (table: never confirmed, amount changed, confirmed again, amount emptied, new version, wording saved after the change) + component | the current card's value at once, «не підтверджено» while unconfirmed and «Перед PDF» blocks; missing for a new version; «було / стало» until the next save |
| AC-60, AC-61 | a sum changed on the card reaches two drafts | integration | both show it, no protocol revision changes |
| AC-62 domain invariant | a sum is corrected from the protocol | component + integration | the warning and the earlier sum are shown, other protocols are named, the change is saved, then one «Підтвердити» confirms it, closing changes nothing |
| AC-63 error | a document whose value is in the text is removed | integration | refused; removed after its values leave the text |
| AC-64 domain invariant | «Перед PDF» names everything at once | unit (table, one row per kind) + component | the draft stays editable; «Підготувати PDF» is inactive with its reason |
| AC-65 domain invariant | a sum typed by hand | unit (table: `15 000 грн`, `15000,50 грн.`, `№ 208`, a year) + component | only sums in гривні are found; advised, not blocking |
| AC-66 domain invariant | a draft from a справа after the migrations | integration (migrate over existing rows) + e2e-through-UI | name, newest documents and earlier values are there; old addresses lead to «Документи» |
| AC-67 authorization | another association opens, changes and links | integration | the answer is the same as for a missing id |
| AC-55–AC-64 | new protocol, upload, confirm, text, new version, changed sum | e2e-through-UI | the text ends with the new sum, confirmed, and «Перед PDF» has no line left |

### US-02 — the draft

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-03 traceability | opened draft shows the meeting date, the roster in force on that date, the case documents and an item per case | integration + component | all four parts present; a member whose term does not cover the date is not in the roster |
| AC-03c happy path | a second case for the same meeting becomes a new agenda item of the existing draft | integration | one draft for the meeting, one more item; no lifecycle rule blocks it |
| AC-29 happy path | another member rewords the draft of a meeting chaired by someone else | integration | the wording is kept with its author and time; every slot keeps its value and source |
| AC-04 error | ready-to-sign is refused for a draft without items or with an item without a subject | unit + integration | every missing part named at once; the draft stays in чернетка |

### US-03 — informal poll

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-30 happy path | starting the poll freezes the wording as round 1, and as the next round after a return | unit + integration | state готовий до голосування; round numbers 1 then 3; unconfirmed slots shown as such and do not block |
| AC-31 happy path | round-1 tally of 3 for, 1 against, 1 abstain shows each member and time | unit + component | tally per member with time, labelled informal; no quorum, majority or adoption wording |
| AC-41 legal competence | poll label is shown on the poll, the tally and the registry history | component | exact label «Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його» |
| AC-41 | poll tallies never reach the print copy or the meeting facts | integration | the print copy has no poll result; meeting-facts entry starts blank; registry shows the poll only as draft history |
| AC-05d domain invariant | an edit or a return during round 2 closes the round and the next start opens round 3 empty | unit + integration | round 2 votes kept for history and not counted; round 3 has no votes |
| AC-05e authorization | a member cannot cast or change another member's vote | integration + contract | refused; the other member's vote is unchanged |
| AC-32 domain invariant | a vote is refused outside готовий до голосування | unit (each of чернетка, готовий до підпису, підписаний, знятий з розгляду) | refused with «poll is open only while the draft is готовий до голосування» |

### US-04 — numbers linked to documents

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-09 domain invariant | a newer version of a cited document marks the citing slots as needing review | integration | confirmed value shown beside the current document's value; slot no longer confirmed; a ready draft returns to чернетка |
| AC-09 | a document changed in file storage is caught by the nightly check | integration (worker, fake file storage returning a different hash) | the citing slots are marked as needing review |

### US-06 — print and lock

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-14 happy path | signed scan with the meeting facts locks the protocol | integration | підписаний; registry entry with scan, facts, uploader and time; text no longer editable |
| AC-14 | full lifecycle: draft → poll → print → upload signed scan → registry | e2e + e2e-through-UI | the protocol appears in the registry locked with its facts |
| AC-34 error | upload without members present or a vote count per item names every missing fact | unit + integration | not locked; every missing fact named at once; stays готовий до підпису |
| AC-15 domain invariant | reported handwritten corrections require a note that is shown beside the frozen text | unit + integration + component | refused without a note; with it, locked, frozen text unchanged, note shown in the registry |
| AC-40 domain invariant | a signed copy is refused before готовий до підпису | unit | refused in чернетка and готовий до голосування with «mark готовий до підпису and print first» |
| AC-16 authorization | a former member cannot upload the signed copy of a draft they worked on | integration + contract | refused; nothing locked; the attempt changes no state; actions of current members are recorded with author |
| AC-17 domain invariant | text, meeting facts and signed copy of a locked protocol cannot change | integration | every change refused with «changes only through a new board decision» |
| AC-17 | stored locked rows reject update and delete at the database | integration | the database itself refuses (append-only rule of ADR-0007) |

### US-07 — registry

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-18 happy path | registry search by counterparty, exact amount, amount range, subject and period over 30 locked protocols | integration | exactly the matching decisions, each opening with signed copy, facts, cited documents and poll history labelled informal |
| AC-18 | member finds and opens a past decision | e2e-through-UI | search → result → decision page with its basis |
| AC-19 authorization | a former or never member is denied the registry and cases without revealing existence | integration + contract | denied; the same answer for an existing and a missing id |

### US-19 — one page of protocols

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-107 happy path | one menu entry and two tabs | component | no «Реєстр протоколів» in the menu or ⌘K; «Усі» and «Підписані рішення», the second at `?tab=signed` |
| AC-108 happy path | old addresses | component | the реєстр address leads to the tab; the signed protocol's breadcrumb and «До реєстру» lead there |
| AC-109, AC-110 domain invariant | drafts are found by the current cards, signed protocols by the signed values, the date by Kyiv (`governance/protocol_search_test.go`) | integration | one item meets all conditions; a card changed after signing moves nothing; pages keep the order |
| AC-109 | the form survives a switch of tabs; «Новий протокол» warns with a filter on | component | typed and applied values stay; the server is asked for the chosen date (no limit of the 100 newest); a failed check is said; creating is never refused |
| AC-109, AC-110 | the conditions meet on one decision of a signed protocol (`protocol_search_test.go`) | integration | a subject of one decision with the counterparty of another finds nothing |
| AC-109 | composed and decomposed text find each other (`protocol_search_test.go`) | integration | NFC on both sides, on cards and on signed values, in both searches |
| AC-111 error | a reversed range or period, a text too long (`protocol_search_test.go`) | integration + component | a reversed range: `governance.search_invalid` names every broken filter; a long text: the request validator, without a code; neither echoes the typed text |
| AC-111 error | a NUL byte in counterparty or subject (`protocol_search_test.go`) | integration | `governance.search_invalid` names the field, not the text |
| AC-112 isolation | one association's search never reads another's (`protocol_search_test.go`) | integration | a link to a foreign document matches nothing; a search in another association is 403 |
| AC-112 authorization | another association, a вимкнене ОСББ, typed text in logs | integration + component | nothing of another association; only «Підписані рішення» readable when disabled; no typed text in the log or the browser address; the proxy's error log keeps no query string (checked by hand on the Dockerfile's caddy image) |
| AC-113 happy path | the status filter on «Усі» | component + integration | only the chosen state, together with the search filters; the choice survives a switch of tabs; «Підписані рішення» and the warning of «Новий протокол» do not depend on it; готовий до підпису is offered too (amended 2026-12-28, AC-115) |
| AC-114 domain invariant | a withdrawn protocol shows no number | integration + component | `number` null in `listProtocols` and `getProtocol`; no number on «Усі», in ⌘K or on its page; no row in «Підписані рішення»; the stored number unchanged |

### US-13 — withdrawal

| AC (PRD §5) | Test name (intent-based) | Level | Expected outcome |
|---|---|---|---|
| AC-35 happy path | a чернетка is withdrawn with a reason and takes no number | unit + integration | знятий з розгляду; cases and versions kept; no number |
| AC-36 happy path | a draft готовий до голосування is withdrawn with its poll rounds | integration | знятий з розгляду; rounds kept; never printed; no number |
| AC-37 happy path | a printed unsigned No 14 is withdrawn and releases its number | integration | знятий з розгляду; frozen text and copy kept as never signed; No 14 free for the next protocol (amended 2026-12-28), the withdrawn one shown without a number (AC-114) |
| AC-38 domain invariant | a locked protocol cannot be withdrawn | unit | refused; a new revoking or correcting decision is offered |
| AC-39 domain invariant | a withdrawn draft cannot be edited or polled | unit | refused; a new draft copied from it is offered |

### Deferred to Stage 2

The 24 deferred criteria (AC-01, AC-02b, AC-02c, AC-05, AC-05b, AC-05c, AC-06, AC-07, AC-08, AC-10, AC-11,
AC-12, AC-12b, AC-13, AC-14d, AC-17b, AC-17c, AC-20, AC-23, AC-23b, AC-24, AC-25, AC-25b, AC-27) get their
rows when Stage 2 is specified and re-validated (PRD §5 «Deferred to Stage 2»). AC-03b is dropped
(replaced by AC-29) and needs no test.

## Edge cases / error paths

- No session → refused as not signed in; nothing read.
- A stale draft revision on any change → refused as a conflict; the newer state is kept (ADR-0009).
- Text-generation service or document renderer fails or exceeds the job timeout → the job is retried with backoff and, after the attempt limit, marked failed; the member sees the failure with a retry, can fill the slots by hand, and the committed state is never undone (SAD §6, background jobs) — integration on the worker with failing fakes.
- Text-generation service answers with an unusable structure → nothing it proposed is stored; the job is marked failed with a retry offered.
- A case document instructing the assistant (text meant to steer it) → every proposed number still arrives unconfirmed; the stored text holds no fact outside the slots (PRD §6.1).
- Upload over 20 MB, or not PDF / JPEG / PNG → rejected and counted; nothing stored.
- Any uploaded file is served for download only, never rendered as active content.
- File storage unavailable at a case-document or signed-scan upload → nothing is committed, the state does not change, the member is told storage is unavailable and to try again; a file stored before a failed transaction is removed by the orphan-file job.
- Settings or roster with several broken fields → every field named in one answer.
- Integrity check finds a changed or trashed file of a locked protocol → a mismatch is recorded and alerted; a trashed file is restored.

## Test data

- Seed strategy: factories per entity of [data-model.md](./data-model.md) — association with settings and register, board members with terms (current, ended, future), meetings, cases with versioned documents, protocols in each lifecycle state, poll rounds with votes, print copies, meeting facts. Placeholder data only (`<name>@example.test`, «Тестовий Член Правління»).
- Integration dependency: a fresh migrated ephemeral database per test, never a mocked store. External services are in-process fakes behind their ports, with one smoke test per service against a test account before release.
- Cleanup boundary: per test for integration (its own database); per suite for e2e and e2e-through-UI (one seeded association, torn down after the run).

## NFR validation (load)

The load tool already in the repo, or a load-testing tool appropriate for the stack. Scale: one association, a board of 5-9 members, so rates are small; the thresholds are what matters.

- Read p95 ≤ 200 ms (open a draft or a registry decision, registry search) → 10 requests/s for 5 min over a registry seeded with 300 locked protocols; assert p95 ≤ 200 ms and no errors.
- Write p95 ≤ 500 ms (without a file) → 5 requests/s of slot confirmations and rewordings for 5 min; assert p95 ≤ 500 ms; revision conflicts are expected and not counted as errors.
- Upload p95 ≤ 3 s for 20 MB → 20 sequential 20 MB uploads; assert p95 ≤ 3 s.
- Protocol PDF p95 ≤ 5 s → 20 presses against the real Drive of the test account (pre-release only); assert p95 ≤ 5 s.
- Proposal p95 ≤ 30 s → 10 conversational drafts against the real text-generation service of the test account (pre-release only); assert p95 ≤ 30 s from request to filled draft.
- Not load tests, verified elsewhere: integrity (the nightly check, integration above + production alert), RPO/RTO (quarterly restore drill, ADR-0016), availability (uptime check), retention (storage policy).

## CI placement

- On every PR: unit, integration, contract, component, e2e and e2e-through-UI (all with fakes; the repo already runs its browser suite on PRs).
- Pre-release / on schedule: load scenarios and the smoke tests against the real external services.

---
status: Draft
skill: ao-prd
retrospective: true
sources: ["PR #109", "board-protocol PRD US-18", "board-protocol ADR-0024", "board-protocol T49", "task-lead log, user-review.md, review.md", "PR #114 (open, read 2026-12-28)"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
stage: "03"
depth: "easy"
ticket: "https://github.com/AndriiOpryshko/spilno/pull/109"
---

# PRD — protocol-pdf
> Written after the feature shipped, from PR #109, its code and the parent [PRD](../board-protocol/PRD.md) (US-18), [ADR-0024](../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md) and [T49](../board-protocol/tasks/T49-protocol-number-pdf-and-vote.md).

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance` (`app/poll.go`, `app/final_pdf.go`, `app/numbers.go`, `domain/protocol.go`).
> **Neighbours:** [protocol-page](../protocol-page/PRD.md) (forming the чернетка), [protocols-page](../protocols-page/PRD.md) (list, search, registry), [drive-account-move](../drive-account-move/PRD.md) (moving the files).

## 1. Context
The protocol page ended with an inactive «Підготувати PDF». A член правління could prepare the texts and sums, but the board
could not vote on them in spilno, and the protocol had neither a number nor a paper to sign.

It was task E of the first release. The owner first asked for an editable Google Doc, then chose a PDF because it does not
drift from what spilno holds.

The approach: the vote opens on a проєкт протоколу whose content is kept as it was at that moment. Finishing the vote gives
the number and makes the PDF для підпису from the same content. The number and the date can be corrected afterwards. The file
is rendered from data; the model writes no sums and may only ask that a sum also be printed in words.

Deviations from the first plan: the first build gave a number at creation and had one PDF; after trying it the owner asked
for two PDFs and a number after the vote. Refusing a new date after the vote was proposed; the owner chose a warning. They
accepted the second build with «все ок» (task-lead log, user-review.md).
The full running record stays in the parent: the rules in its [PRD](../board-protocol/PRD.md) (AC-100–AC-106, AC-115–AC-118),
the decisions in ADR-0024, the work in T49. This document describes `main` at `85c4fe3`; if they differ, the code and the
parent win.

## 2. Goals
- The board votes on and signs exactly the texts and sums a person confirmed.
- Numbers go to protocols whose vote is finished, and a number never disagrees with the PDF that carries it.
- A mistake in the number, the date or the text can be corrected without losing the history.

## 3. Non-goals
- The signed scan and locking — separate task T29.
- Withdrawal — separate task T30.
- A result «прийнято / не прийнято», a deadline or notices about the vote — the vote is an internal poll (parent AC-41).
- An editable document or a layout people can change — a PDF was chosen so that nothing drifts. Samples and a preview before the vote are a follow-up: [protocol-sample](../protocol-sample/PRD.md) (PR #113, open).

## 4. User stories
### US-01: Open the vote with a PDF
**As a** член правління **I want** to turn a finished чернетка into a PDF and open the vote on it **So that** everybody votes on the same text and sums
### US-02: Vote for myself
**As a** член правління **I want** to give and change my own answer on each item **So that** the board sees before the meeting what passes
### US-03: Finish the vote and get the number
**As a** член правління **I want** the finished vote to give the protocol its number and a PDF for signing **So that** numbers go to finished protocols in one sequence
### US-04: Correct the number or the date
**As a** член правління **I want** to change the number or the meeting date after the vote **So that** a mistake does not cost a second vote
### US-05: Put the numbers in the order of dates
**As a** член правління **I want** to renumber the protocols by meeting date after seeing the list **So that** the register reads in the order of the meetings
### US-06: Return to forming
**As a** член правління **I want** to take a protocol back to чернетка **So that** the text can be corrected and voted on again
### US-07: Look without changing
**As a** ревізор or the адміністратор who is not on the board **I want** to see the PDFs, the rounds and the votes **So that** I can follow what was voted on

## 5. Acceptance criteria
### AC-01 (US-01) — happy path · parent AC-102, AC-30
**Given** a чернетка with no blocking line in «Перед PDF»
**When** a член правління presses «Сформувати PDF і почати голосування»
**Then** the protocol is готовий до голосування with an empty round, and the page shows the проєкт протоколу: requisites, date, form, agenda, the texts of every item, blank places for the present, votes and signatures, no number, and «ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ, НЕ ДЛЯ ПІДПИСУ» on every page. It is stored as «Проєкт протоколу від DD.MM.YYYY.pdf» in the protocol's own folder

### AC-02 (US-01) — domain invariant · parent AC-64, AC-102
**Given** a чернетка with a missing головуючий, an item without a name or text, an unconfirmed sum or another blocking line
**When** a член правління looks at the button, or the request comes anyway
**Then** the button is inactive with the reason behind (i), the request is refused with every blocking line named, and nothing is stored. Unsaved text on the page also keeps the button inactive

### AC-03 (US-01) — domain invariant · parent AC-102
**Given** an open vote
**When** a document card, the requisites, the settings or the board change
**Then** neither the PDF nor the зафіксований зміст changes

### AC-04 (US-01) — cross-context · parent AC-104
**Given** a проєкт протоколу being made
**When** a card, a document version, the association's requisites or the board change before it is recorded
**Then** the system refuses, asks to check and press again, and keeps neither a round nor a file

### AC-05 (US-02) — happy path · parent AC-31
**Given** an open round
**When** a член правління chooses «За», «Проти» or «Утримуюсь» on an item, or changes the answer
**Then** the latest answer counts, and the page shows the counts and who answered when. The page reads the votes of others again while the round is open

### AC-06 (US-02) — legal competence · parent AC-41
**Given** any round
**When** somebody looks at it or at a PDF
**Then** the round is labelled «Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його», no verdict is shown, and the PDF has blank places instead of results

### AC-07 (US-02) — authorization · parent AC-05e
**Given** an open round
**When** a член правління votes in the name of another
**Then** the system refuses

### AC-08 (US-02) — error · parent AC-32
**Given** a closed round, or a protocol that is not готовий до голосування
**When** a член правління votes
**Then** the system refuses and no vote is added. A vote that meets a finish or a return at the same moment is either counted before the round closes or refused

### AC-09 (US-03) — happy path · parent AC-115
**Given** a protocol готовий до голосування
**When** any current член правління presses «Завершити голосування» and confirms
**Then** the protocol is готовий до підпису with the next number and a PDF для підпису from the voted content, the проєкт is недійсний, and the round is closed by that person with its votes still counted. Before that the page says how many members have not voted on every item; missing votes do not block

### AC-10 (US-03) — domain invariant · parent AC-100
**Given** the перший номер of the settings and the numbers held by protocols
**When** a vote is finished
**Then** the number is the larger of the перший номер and the largest held number plus one. Two votes finished at the same moment take different numbers; one protocol finished twice at once is finished once

### AC-11 (US-03) — domain invariant · parent AC-100
**Given** a protocol that holds a number
**When** a член правління changes the перший номер
**Then** the system refuses; once no protocol holds a number it can change. It is from 1 to 999 999

### AC-12 (US-04) — happy path · parent AC-101
**Given** a protocol готовий до підпису
**When** a член правління enters another free number after the warning that printed copies become void
**Then** the protocol holds it, a new PDF carries it, the old PDF is недійсний and the vote stays. Its own number again changes nothing

### AC-13 (US-04) — error · parent AC-101
**Given** a number another protocol holds
**When** a член правління enters it, or two protocols ask for one number at once
**Then** the system says the number is taken and keeps what was typed; only one protocol gets it. A number that stands only on a недійсний PDF is free

### AC-14 (US-04) — happy path · parent AC-116
**Given** a protocol готовий до підпису
**When** a член правління changes the meeting date
**Then** the meeting moves with its time of day kept, and a new PDF has the new date in the heading and wherever a text inserts it. The board, the головуючий, the signature lines, typed text, the votes and the зафіксований зміст stay

### AC-15 (US-04) — cross-context · parent AC-116
**Given** the window «Змінити дату засідання»
**When** a date is chosen
**Then** the page warns, only where it applies, that the board on that date differs, that an inserted date will change and that a typed one will not. After a second move it still warns about a date typed for the vote. The change is never refused for these reasons

### AC-16 (US-05) — happy path · parent AC-117
**Given** protocols готовий до підпису whose numbers do not follow their meeting dates
**When** a член правління opens «Перенумерувати за датами», sees old and new numbers and accepts
**Then** numbers start at the перший номер and follow the date, then the time the number was given; only the protocols whose number changes get a new PDF. A signed protocol keeps its number and the numbering skips it. The protocol page advises it only when a later meeting has a smaller number, not for a gap

### AC-17 (US-05) — error · parent AC-118
**Given** the list on the screen
**When** a protocol, its revision or a number changed before it is accepted
**Then** nothing changes and the new list is shown

### AC-18 (US-06) — happy path · parent AC-103, AC-05d
**Given** a protocol готовий до голосування or готовий до підпису
**When** a член правління confirms «Повернути до формування»
**Then** it is a чернетка without a number, every PDF is недійсний, the round is closed with its votes kept and not counted, and the number is free. The next vote is a new round without votes

### AC-19 (US-06) — domain invariant · parent AC-103, AC-101, AC-116
**Given** a protocol outside the state an action needs
**When** somebody edits a text, an item, a document or the meeting outside чернетка, or changes the number or the date outside готовий до підпису
**Then** the system refuses and nothing changes. A signed protocol answers that it is locked

### AC-20 (US-06) — domain invariant · parent AC-44
**Given** a чернетка that once had a PDF or a round
**When** a член правління deletes it
**Then** the system refuses. An item somebody voted on in an earlier round cannot be deleted either

### AC-21 (US-01) — error · parent AC-104
**Given** any action that makes a PDF
**When** the storage is not connected or does not answer, the recording fails, or the button is pressed twice
**Then** either everything of the action is saved or nothing is, the uploaded file is removed, the screen says what happened, and pressing again works

### AC-22 (US-01) — error · parent AC-104
**Given** a PDF being uploaded
**When** the person closes the page
**Then** the action finishes, and the protocol is found in its new state later

### AC-23 (US-07) — authorization · parent AC-106
**Given** the ревізор, or the адміністратор who is not on the board
**When** they open a protocol, or try to make a PDF, vote, finish, return, renumber or change a number or a date
**Then** they see the PDFs, the rounds and who voted; every change is refused

### AC-24 (US-07) — authorization · parent AC-106
**Given** a protocol of another association
**When** anybody asks for it, its files or its numbers
**Then** it does not exist for them, also in the renumbering list, and both associations may hold the same number

### AC-25 (US-07) — traceability · parent AC-102, AC-103
**Given** a protocol with several PDFs and rounds
**When** somebody opens it
**Then** the page lists the earlier PDFs as «недійсний» with their number and time, still downloadable, and the closed rounds. The зафіксований зміст keeps the revision of every card its values came from

### AC-26 (US-01) — domain invariant · parent AC-105
**Given** a sum of a card or a computed sum in a text
**When** a person picks «словами», or the model asks for it
**Then** the PDF prints the words in brackets after the digits, written by spilno; the page and the PDF use the same words

## 5.1 Error catalogue
Messages are what the web shows; `(server)` marks a text that comes with the refusal.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.draft_incomplete` | invariant | Для PDF ще не все готово. Перевірте список вище. | AC-02 |
| `governance.settings_missing` | invariant | Заповніть налаштування протоколу, тоді сформуйте PDF ще раз. | AC-02 |
| `governance.draft_revision_conflict` | conflict | Хтось змінив протокол, картку документа чи реквізити. Перевірте й натисніть ще раз. | AC-04, AC-21 |
| `governance.transition_not_allowed` | invariant | Протокол уже не у формуванні, змінити його не можна. | AC-19 |
| `governance.protocol_locked` | invariant | Протокол підписано, його вже не можна змінити. | AC-19 |
| `governance.poll_not_open` | invariant | Голосування вже закрите. Ваш голос не враховано. | AC-08 |
| `governance.vote_on_behalf` | authorization | Голосувати можна лише за себе. | AC-07 |
| `governance.protocol_number_taken` | conflict | Номер N уже зайнятий | AC-13 |
| `governance.renumbering_changed` | conflict | Список змінився. Перевірте новий. | AC-17 |
| `governance.register_start_locked` | invariant | Перший номер не можна змінити, поки є протоколи з номерами. | AC-11 |
| `governance.protocol_not_deletable` | invariant | Видалити можна лише чернетку, для якої ще не було PDF і голосування. | AC-20 |
| `governance.drive_not_connected` | invariant | Спершу підключіть сховище документів ОСББ: це може зробити будь-який член правління. (server) | AC-21 |
| `governance.storage_unavailable` | conflict | Сховище файлів зараз не відповідає. Спробуйте трохи згодом. | AC-21 |
| `identity.board_only` | authorization | the shared text for a person who is not on the board | AC-23 |
| `identity.not_current_member` | authorization | the shared «no access» page | AC-24 |

## 6. Non-functional requirements
| Aspect | Target | Where stated |
|---|---|---|
| PDF, from the press to the open vote | p95 ≤ 5 s; no measurement in the sources | parent PRD §6 |
| Uploads of one action | ≤ 3 min, at most 4 at once | `pdfUploadsTimeout`, `parallelUploads` in `app/final_pdf.go` |
| Recording transaction | ≤ 30 s | `pdfRecordTimeout` in `app/final_pdf.go` |
| Removal of the files of a failed action | ≤ 30 s | `storageCleanupTimeout` in `app/cases.go` |
| Tries of a finish when the number moved | 3 | `finishAttempts` in `app/final_pdf.go` |
| Reading others' votes | every 15 s while the vote is open | `refetchInterval` in `protocol-page.tsx` |
| Number typed by a person | 1–999 999 | contract; `maxRegisterStartNumber` in `domain/settings.go` |
| Throughput, availability | TBD - nothing specific to this feature was set | - |

## 6.1 Security / privacy
- **Data classification:** confidential: a legal record with names.
- **Personal data touched:** names of the board, who voted how and when, the association's phone, mail and bank account. They stand in the PDF and in the зафіксований зміст ([privacy.md](../../privacy.md)).
- **Authorization impact:** new actions for членів правління only; reading for everybody on the roster and the адміністратор.
- **Abuse cases:**
  - Voting for another member: refused (AC-07).
  - Reading or numbering another association's protocol: not found (AC-24).
  - Signing an outdated copy: the проєкт says on every page that it is not for signing; every action that voids a PDF warns.
  - Markup typed into a text: printed literally (`TestTypedTextPrintsLiterally`).
- Logs and traces carry ids only (`TestPollLogsNoPersonalData`).
- **Security review:** done before the merge, passed (task-lead log, review.md; PR #109, Checks).

## 7. Metrics / KPIs
N/A - not recorded at the time: no baseline or target was set for this feature.

## 8. Open questions
Being closed by PR #114, open on branch `fix/protocol-review-leftovers` ([PD11](./tasks/PD11-close-review-leftovers.md)). It will extend AC-11 (the form names the limit) and AC-21 (a refusal can be dismissed); no other AC changes.

- [ ] `Protocol.MarkReadyForSigning` and `EnsureReadyForSigning` are called only by tests, and `TestProtocol_NumberIsReservedOnceAndSurvives` still proves the replaced rule «a number survives a return». The PR removes all three. — owner: Andrii Opryshko, due: PR #114
- [ ] A refusal that outlived its button cannot be closed. The PR adds «Прибрати». — owner: Andrii Opryshko, due: PR #114
- [ ] The settings form does not say that the перший номер is at most 999 999. The PR adds it. — owner: Andrii Opryshko, due: PR #114
- [ ] No test for a finish that starts over after the client left; web tests that fail on a loaded machine. The PR adds the test and one longer wait for all web tests. — owner: Andrii Opryshko, due: PR #114

Still open:

- [ ] May a signed protocol be renumbered? Default now: no, it is skipped. The owner's answer «ні, відмови не буде» is an open design point of [T29](../board-protocol/tasks/T29-lock-with-signed-copy.md). — owner: Andrii Opryshko, due: T29
- [ ] ADR-0024 still marks some rules as assumptions of 2026-12-28 (who finishes, missing votes, a return frees the number, the board after a new date, start and order of renumbering). The owner tried the build and said «все ок», but no source confirms them one by one. — owner: Andrii Opryshko, due: TBD
- [ ] The number a finish gives has no upper limit: after 999 999 set by hand the next is 1 000 000, which cannot be typed. Default now: ignored. — owner: Andrii Opryshko, due: TBD
- [ ] The contract says `typed_date_in_texts` is about the current meeting date; the code (`DateChange` in `app/final_pdf.go`) also looks for the voted date. Default now: the code is right (AC-15). — owner: Andrii Opryshko, due: TBD
- [ ] The contract lists a чернетка under `governance.poll_not_open` for a vote; a чернетка that never had a round answers "not found" (`TestCastPollVote`). — owner: Andrii Opryshko, due: TBD
- [ ] Deferred in review: no limit on the length of an item's text; "not found" when the protocol is deleted right after a successful action; the words after a lost connection when reading again fails too (task-lead log, review.md). — owner: Andrii Opryshko, due: TBD
- [ ] The real Gemini with sums in words was not tried (PR #109, Checks). One PDF on the real Drive is open in T49 on `main`; PR #114 ticks it with the date 2026-12-28. — owner: Andrii Opryshko, due: before the release

## 9. Migration plan
- No new kind of record: rounds, votes and copies had their place already. The number of a copy became optional, because a проєкт has none.
- Existing records are untouched. The migration was rehearsed on two copies of a real installation's database with unchanged data (PR #109, Checks).
- Going back keeps every проєкт as a недійсний copy with number 0, which no protocol can hold.

## 10. RBAC and state machine
### Roles and actions

| Role | Make a PDF, finish, return | Vote | Number, date, renumbering | See PDFs and votes |
|---|---|---|---|---|
| член правління | ✓ | own only | ✓ | ✓ |
| ревізор | ✗ | ✗ | ✗ | read only |
| адміністратор not on the board | ✗ | ✗ | ✗ | read only |
| member of another association | ✗ | ✗ | ✗ | ✗ |

### States
- **чернетка** («Формування») — the only state where texts change; no number.
- **готовий до голосування** («Голосування») — a round is open on the проєкт протоколу; no number.
- **готовий до підпису** — number and PDF для підпису; the number and the date may change.
- **підписаний**, **знятий з розгляду** — defined, but no action on `main` sets them: `lockProtocolWithSignedCopy` and `withdrawProtocol` answer "not implemented" (T29, T30).

### Allowed transitions
| From → To | Who | Condition | AC |
|---|---|---|---|
| чернетка → готовий до голосування | член правління | no blocking line in «Перед PDF», storage connected | AC-01 |
| готовий до голосування → готовий до підпису | член правління | the round is open | AC-09 |
| готовий до підпису → готовий до підпису | член правління | another free number, another date, or an accepted list | AC-12, AC-14, AC-16 |
| готовий до голосування → чернетка | член правління | confirmed warning | AC-18 |
| готовий до підпису → чернетка | член правління | confirmed warning | AC-18 |

### Refused transitions
| From → To | Why refused | AC |
|---|---|---|
| чернетка → готовий до підпису | the number comes only from a finished vote | AC-19 |
| чернетка → чернетка by a return | there is nothing to return from | AC-19 |
| an edit in готовий до голосування or готовий до підпису | the text is being or was voted on; return first | AC-19 |
| підписаний or знятий з розгляду → anything here | the protocol is closed | AC-19 |

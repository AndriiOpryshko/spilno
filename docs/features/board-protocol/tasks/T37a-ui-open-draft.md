---
id: T37a
title: "Create a protocol draft from the browser: settings, справа, meeting, draft page"
layer: "ui"
deps: ["T10", "T22", "T23a", "T36"]
acs: ["AC-42", "AC-03", "AC-03c", "AC-21"]
files_hint:
  - "apps/web/src/features/governance/settings/"
  - "apps/web/src/features/governance/drafts/"
  - "apps/web/src/features/governance/cases-screen.tsx"
  - "apps/web/src/components/app-shell.tsx"
  - "apps/web/src/routes/o.$associationId.settings.tsx"
  - "apps/web/src/routes/o.$associationId.protocols.$protocolId.tsx"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/protocol-draft.spec.ts"
owner: "Andrii Opryshko"
estimate: "L"
status: "todo"
---

# T37a — Create a protocol draft from the browser

## Why

T22 opens a draft over the API, but no screen calls it. The case screen links to a mock protocol screen that knows
only the ids of `mock-data.ts`, so a real справа ends in «not found» (since `8501407`). The steps before it have no
screen either: association settings (T35's remainder), a new справа, a meeting.

First slice of [T37](./T37-ui-protocol-on-hooks.md); satisfies the web side of [PRD §5](../PRD.md) AC-42 (refusal and
link), AC-03 and AC-03c, and puts the slot components of [T23a](./T23a-decision-slots.md) on a page (AC-21). Wording stays in
T38: `saveAgendaItemWording` still answers 501 (T23).

## Behaviour

- **B1 settings.** `/o/$associationId/settings` shows the meeting form, the signers and the register start number.
  `409 governance.settings_missing` on the read is an empty form, not an error. Every `422` field is named next to
  its input at once. `409 governance.register_start_locked` is explained and makes the number read-only.
  It is read-only from the start when `next_number` is above `register_start_number`: a number was already issued.
  The navigation gets «Налаштування».
- **B2 справа.** The cases list has «Нова справа»: one title field, then the new case opens.
- **B3 open a draft.** The case screen has «Створити протокол». The dialog offers the meetings of the first page,
  newest first, or a new meeting: title, date and time, and an optional головуючий from the board in force on that date. A meeting
  cannot be edited later, so the головуючий is asked here. The time is Kyiv time whatever the browser's zone is, typed
  into `Input type="datetime-local"`. Success opens the protocol page. A справа added to a meeting
  that already has a draft lands on that draft (AC-03c).
- **B4 no double meeting.** When the new meeting is created but opening the draft is refused, a retry uses the meeting
  already created. A closed dialog remembers nothing: the meeting is then in the list.
- **B5 refusals.** Each has its own sentence: `settings_missing` (names every missing setting, links to B1),
  `protocol_locked`, `transition_not_allowed`, `draft_revision_conflict`, `identity.association_disabled` with its
  reason. Server `title` / `detail` are not shown otherwise.
- **B6 draft page.** `/o/$associationId/protocols/$protocolId` shows: state, number or «номер ще не присвоєно»,
  meeting date, головуючий or «не вказано», roster in force, agenda items by position, documents as download links.
  An item without wording says so.
- **B8 slots.** Each agenda item lists its слоти рішення with `SlotCard` and, while the protocol is a чернетка, opens
  `SlotForm` to add one or to correct one. The components are used as they are; nothing in `slots/` changes.
- **B7 no dead end.** The case screen no longer links to the mock screen. The mock screen and its components stay for
  T37-T42.

## Task plan (file-disjoint)

| # | Task | Who | Files, nobody else touches them | After |
|---|---|---|---|---|
| 1 | Shared base: all copy, two routes with placeholder pages, `routeTree.gen.ts` | lead | `i18n/uk.ts`, `routes/o.$associationId.settings.tsx`, `routes/o.$associationId.protocols.$protocolId.tsx` | - |
| 2 | Settings form and new-case form (B1, B2) | builder A | `settings/settings-form{,.test,.stories}.tsx`, `drafts/new-case-form{,.test,.stories}.tsx` | 1 |
| 3 | Open-draft dialog (B3, B4, B5) | builder B | `drafts/open-draft-dialog{,.test,.stories}.tsx` | 1 |
| 4 | Draft view with the slot components (B6, B8) | builder C | `drafts/draft-view{,.test,.stories}.tsx` | 1 |
| 5 | Wire it: pages, buttons, navigation, B7, `cases.test.tsx`, `e2e/protocol-draft.spec.ts` | lead | the rest | 2, 3, 4 |

Component contracts, fixed here so that nobody has to ask:

- `SettingsForm({ associationId })`
- `NewCaseForm({ associationId, onCreated(caseId), onClose })`
- `OpenDraftDialog({ associationId, caseId, onOpened(protocolId), onClose })`
- `DraftView({ associationId, protocolId })`

## Working rules

- Builders do not commit, do not run `mise run gen`, and do not touch `uk.ts`: a missing key goes to the lead. Each
  runs only its own unit tests: `pnpm --filter @spilno/web exec vitest run --project unit <file>`.
- The lead is the only one who commits, one commit per task, after `web-contract-reviewer` answers `VERDICT: PASS`.
- Follow `features/governance/roster/roster-form.tsx` (form, field errors, refusals) and `cases.test.tsx` (fake API).
- Story tests bind a fixed port: only the lead runs `test:stories`.

## Definition of Done

- [ ] Component tests cover B1-B6 and B8, with one test per refusal of B5 and one for the retry of B4
- [ ] e2e on the real API: settings, справа, new meeting, draft page, an amount slot added and shown as confirmed; a second справа joins the same draft
- [ ] stories (empty, filled, error) pass the a11y check
- [ ] `mise run lint`, `mise run test` and `mise run e2e` green
- [ ] tracker: T37a done, T35 done

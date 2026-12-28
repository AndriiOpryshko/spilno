---
status: Draft
skill: ao-prd
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "S"
stage: "03"
depth: "easy"
ticket: ""
retrospective: true
sources: ["PR #90", "PR #98", "PR #102"]
---

# PRD — web-navigation

> Written after the feature shipped, from PR #90, #98, #102, their code and [association-onboarding](../association-onboarding/PRD.md).

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `apps/web/src/components/app-shell.tsx`, `apps/web/src/features/identity/shell/`
> **Other channels:** [association-onboarding test plan](../association-onboarding/test-plan.md), [Stage 1 screens](../../design/stage1-screens-spec.md)

## 1. Context

A person who signed in could not always get further without typing an address: no menu outside an association, none on a
phone, no way back from a заявка and no way to sign out. When the menu grew, it mixed daily work with settings, заявки and
the оператор's section.

The feature came in three steps: a header, a phone menu and sign-out (PR #90); one розділ налаштувань (PR #98); «Пошук і
команди» (PR #102). No AI takes part and nothing new is stored.

This PRD describes the state on main on 2026-12-28. Later PRs changed: PR #93 the return to the entry page while the next
one loads; PR #100 an installation for one association shows no заявки, no оператор and no tabs of the розділ налаштувань,
and marks a person who may only read; PR #103 and #106 gave «Налаштування» tabs of its own there; PR #110 removed
«Реєстр протоколів» from the menu and from the search, it is a tab of «Протоколи».

The parent criteria (AC-01, AC-04d, AC-05, AC-16 and others) and their full test record stay in
[association-onboarding](../association-onboarding/test-plan.md); this file holds only what navigation adds.

## 2. Goals

- A signed-in person gets from any page to any other they may open, on a computer and on a phone, and can leave.
- The menu holds daily work; everything else is behind one entry.
- A page, a protocol or a document is found by typing.

## 3. Non-goals

- A search of protocols on the server — the 100 newest are searched in the browser.
- New rights — links follow existing roles, the server decides as before.
- A page for meetings — «Збори» was removed because nothing stood behind it.
- Data kept by the browser after a session ends by itself — left for a separate change (PR #90).

## 4. User stories

### US-01: Move between pages outside an association
**As a** person with a заявка
**I want** a header with the way home, to my заявки and back from a record
**So that** I do not type addresses

### US-02: Use the menu on a phone
**As a** член правління
**I want** the same links on a small screen
**So that** I can work from a phone

### US-03: Sign out
**As a** член правління
**I want** to end my session
**So that** the next person at this computer sees nothing of the association

### US-04: Find everything else in one place
**As a** член правління or the оператор
**I want** settings, заявки and the оператор's section behind one entry
**So that** the menu holds only daily work

### US-05: Find by typing
**As a** член правління or the ревізор
**I want** to open a page, a protocol or a document by its words
**So that** I do not look through lists

## 5. Acceptance criteria

### AC-01 (US-01) — happy path and authorization (parent AC-05, AC-16)
**Given** a signed-in person on a page with no frame of its own: «Немає доступу» or an unknown address
**When** the page opens
**Then** the header leads to «Головна» and «Мої заявки», and to «Оператор» only for the оператор; the entry page shows the sign-out alone, because it is itself the list of these links

### AC-02 (US-01) — authorization
**Given** nobody is signed in
**When** the sign-in page or the form of a заявка opens
**Then** no header, no tabs and no sign-out are shown

### AC-03 (US-01) — happy path (parent AC-05)
**Given** a person on one заявка, or the оператор on the review of one
**When** they press «Назад»
**Then** the list this record belongs to opens, whatever page they came from

### AC-04 (US-02) — happy path
**Given** a член правління inside an association on a small screen
**When** they press «Меню»
**Then** the same links as on a large screen open after «Головна»; a chosen link closes the menu

### AC-05 (US-03) — happy path
**Given** a signed-in person
**When** they press «Вийти», or do it when the session has already ended
**Then** the sign-in page is loaded anew and nothing of the session stays on the screen, also when the button disappeared before the answer

### AC-06 (US-03) — error
**Given** the sign-out request fails
**When** the answer comes
**Then** the person stays where they were and sees «Не вдалося виконати запит», also when the phone menu is closed

### AC-07 (US-01) — cross-context (parent AC-09)
**Given** a person whose заявка was approved after the page had read an empty list of associations
**When** they press «Головна», or the link from the approved заявка
**Then** the fresh list is awaited and their association opens, not the заявки and not «Немає доступу»

### AC-08 (US-04) — happy path
**Given** a член правління inside an association
**When** they look at the menu
**Then** it holds «Протоколи», «Документи», «ОСББ», «Правління», and apart from them «Налаштування» next to «Вийти»; nothing in it leads nowhere

### AC-09 (US-04) — authorization (parent AC-01, AC-05, AC-16)
**Given** a person in the розділ налаштувань
**When** the tabs are shown
**Then** «Мої заявки» and «Заявка на підключення» are there for everyone, «Налаштування протоколу» when it is clear which association is meant, «Оператор» for the оператор only; exactly one tab is marked as open; a failed read of the associations removes links, never the page

### AC-10 (US-04) — domain invariant (parent AC-04d)
**Given** a person on the rosters of two associations who opened the розділ налаштувань from one of them
**When** they go through its tabs, into a record and back
**Then** «До протоколів» always leads to that association and names it; when the address names none, one they are not in, or nonsense, the way back is «Головна» and no association is named

### AC-11 (US-04) — domain invariant (parent AC-01, AC-17)
**Given** a person who filled in the form of a заявка
**When** they switch to the other kind of заявка
**Then** the typed text stays, while the chosen file, the refusal and «подано» of the previous kind are gone, a late answer included

### AC-12 (US-05) — happy path
**Given** a person inside an association, outside its settings
**When** they press «Пошук і команди», or ⌘K / Ctrl+K on any keyboard layout
**Then** the window opens, and the shortcut closes it; it never opens over another window

### AC-13 (US-05) — happy path
**Given** the open window
**When** a person types a part of a page's name, of a protocol's subject, number or date, or of a document
**Then** up to five protocols and five documents and the matching pages are shown; arrows move between them, Enter opens the first

### AC-14 (US-05) — error
**Given** a typed text
**When** one of the reads fails
**Then** the window says «Не вдалося знайти все. Спробуйте ще раз.» and offers to try again; «Нічого не знайдено» is said only when everything was read

### AC-15 (US-05) — authorization
**Given** the open window
**When** the person is a член правління, or a ревізор
**Then** the first is offered «Новий протокол», the second is not

Traceability: N/A - navigation shows no value of its own. Legal competence: N/A - it decides nothing.

### Test coverage (inline test plan, size S)

`shell/` is `apps/web/src/features/identity/shell/`.

| AC | Test |
|---|---|
| AC-01 | `shell/site-header.test.tsx` «leads home and to the заявки, and hides the operator entry from others», «gives the оператор the way to the section», «stays on an unknown address, so a signed-in person has a way out» |
| AC-02 | `shell/site-header.test.tsx` «is absent on the sign-in page», «shows a signed-out person the form with no header and no tabs» |
| AC-03 | `shell/settings-shell.test.tsx` «keeps `from` across the tabs, into a record and back» (a заявка only) |
| AC-04 | `shell/shell.test.tsx` «gives the open mobile menu the same links after «Головна»»; story `Mobile` in `apps/web/src/components/app-shell-layout.stories.tsx` |
| AC-05 | `shell/site-header.test.tsx` «signs out on a %i and loads the sign-in page anew, so no page or cache is left», «still leaves when the button is gone before the answer» |
| AC-06 | `shell/site-header.test.tsx` «stays and says so when the sign-out failed»; story `Mobile` |
| AC-07 | `shell/entry-page.test.tsx` «leads a newly accepted person into their association, not back to the заявки»; `shell/settings-shell.test.tsx` «lands in the association» |
| AC-08 | `shell/shell.test.tsx` «holds the daily sections and «Налаштування», nothing else, after the link home» |
| AC-09 | `shell/settings-shell.test.tsx` «the tabs per person», «the active tab» |
| AC-10 | `shell/settings-shell.test.tsx` «the way back and `from`»; `apps/web/e2e/access.spec.ts` «AC-04d: two windows of one person hold two associations and keep them after reloads» |
| AC-11 | `shell/settings-shell.test.tsx` «a change of `kind` on /applications/new» |
| AC-12 | `apps/web/src/features/governance/command-search.test.tsx` «opens from the menu and by the shortcut on any layout, and closes by it»; «starts a new protocol for the board, and offers it to no ревізор» (not over another window) |
| AC-13 | same file: «finds a protocol by its subject and Enter opens it», «asks the server for documents once the text settles, and the arrows reach the answer» |
| AC-14 | same file: «says when nothing matches, and when the search failed instead of «nothing»» |
| AC-15 | same file: «starts a new protocol for the board, and offers it to no ревізор» |

Gaps: «Назад» of the оператор's review (AC-03), closing the phone menu by a chosen link (AC-04), the limit of five and the
search by number and date (AC-13), and «try again» (AC-14) have no test. No e2e test presses «Вийти» or opens the search.
PR #98 also names two: that the old file is not sent with the new заявка, and the single read of the session by the frame.

## 5.1 Error catalogue

No new code; the screens act on existing ones.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.session_required` | authorization | the sign-in page opens | AC-05 |
| `identity.not_current_member` | authorization | Немає доступу | AC-07 |
| `identity.not_operator` | authorization | Немає доступу | AC-01, AC-09 |

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Delay before documents are searched | 300 ms after the last key | `useDebounced` in `apps/web/src/features/governance/documents/shared.tsx` |
| Protocols that are searched | the 100 newest | `command-search.tsx` |
| Results per kind | ≤ 5 | `most` in `command-search.tsx` |
| Length of the typed text | ≤ 200 characters | `maxLength` in `command-search.tsx` |
| Small screens | menu button below 1024 px (`lg`) | `app-shell.tsx`, [design system](../../design/design-system.md) |
| Latency | TBD: no number was set | - |

## 6.1 Security / privacy

- **Data classification:** internal; names of associations and titles of protocols and documents.
- **Personal data touched:** none new. The typed text goes to the document search as a request parameter.
- **Authorization impact:** none; a hidden link is a convenience, the server refuses on its own.
- **Abuse cases:**
  - the next person at the computer presses «back» after a sign-out: PR #90 reports a manual check of a production build in Chromium, which led to sign-in and showed nothing;
  - an address with a foreign association: it is not named and not linked (AC-10);
  - a person who is not the оператор types the address of the section: «Немає доступу» (parent AC-16).
- **Security review:** PR #90 and #98 report `/security-review`, with nothing left open from #98. PR #102 says it was **not run**, and neither was `/code-review`.

## 7. Metrics / KPIs

N/A - not recorded at the time.

## 8. Open questions

Owner of every row: Andrii Opryshko, due: TBD. The first six are deferred findings of PR #90 and #98, checked against main.

- [ ] If the read of the associations fails right after an approval, the person sees «Немає доступу» instead of «try again» (`routes/o.$associationId.tsx`); a test pins it. Default now: unchanged, a second try helps.
- [ ] What the browser remembers is not cleared when a session ends by itself or in another tab. Default now: only sign-out clears it.
- [ ] «Мої заявки» shows only the first page, 20 rows (`routes/applications.index.tsx`). Default now: unchanged.
- [ ] An ended session on the form of a заявка gives a general error, not the sign-in page (`applications/filing-form.tsx`). Default now: unchanged.
- [ ] Filing again a заявка that is no longer відхилена gives a general error. Default now: unchanged.
- [ ] Small debts: a branch in `shell/entry.ts` that is never reached; the frame overrides the forms' own styles.
- [ ] Read from the code, not tried: in a вимкнене ОСББ the reads of protocols and documents are refused, so «Пошук і команди» answers every text with «Не вдалося знайти все. Спробуйте ще раз.», where trying again cannot help, and still offers «Новий протокол». Is that intended?
- [ ] Read from the code, not tried: with nothing typed, Enter takes the first row, which for the board is «Новий протокол». Is that intended?
- [ ] BR-20 of [Stage 1 screens](../../design/stage1-screens-spec.md) (Proposed) still lists «Справи» and «Збори», drops «Документи» and puts the current member's name at the bottom; the app has none of that. Which one is right?

## 9. Migration plan

N/A - nothing is stored. Addresses of pages did not change (PR #98).

## 10. RBAC and state machine

### Roles and actions

| Role | Меню ОСББ | «Мої заявки», «Заявка на підключення» | «Оператор» | «Новий протокол» in the search |
|---|---|---|---|---|
| член правління | ✓ | ✓ | ✗ | ✓ |
| ревізор on the roster | ✓ | ✓ | ✗ | ✗ |
| person on no roster | ✗ | ✓ | ✗ | ✗ |
| оператор on no roster | ✗ | ✓ | ✓ | ✗ |

In an installation for one association (PR #100) the third and the fourth columns are empty for everyone.

### States

N/A - navigation has no document with states.

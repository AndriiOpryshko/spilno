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
sources: ["PR #110", "task-lead log protocols-page", "docs/features/board-protocol/PRD.md US-19", "docs/features/board-protocol/tasks/T50-one-protocols-page.md"]
---

# PRD — protocols-page

> Written after the feature shipped, from PR #110, its code, the task-lead log and [board-protocol](../board-protocol/PRD.md).

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance`, `apps/web/src/features/governance/{protocols,registry}`.
> **Other channels:** [board-protocol PRD](../board-protocol/PRD.md) US-19, [T50](../board-protocol/tasks/T50-one-protocols-page.md), [screens spec](../../design/stage1-screens-spec.md), [privacy](../../privacy.md).

## 1. Context

The menu had two entries for protocols: «Протоколи», a list without a search, and «Реєстр протоколів», the search of signed decisions. Finding a protocol meant knowing which entry held it.

The product owner asked for one page with the search of the реєстр on the list of all protocols (T50). PR #110 merged on 2026-12-28.

The page has two tabs, «Усі» and «Підписані рішення», and one search for both. Everything is read from stored records; no AI takes part.

Deviations from the first plan (task-lead log, user-review.md): the plan kept the rows «знято з розгляду» in the реєстр and had no status filter. After trying the page the owner asked for the filter and said that a withdrawn protocol reserves no number, so the rows and the number left the screens.

The full running record stays in [board-protocol](../board-protocol/PRD.md) (US-19, AC-107 to AC-114). This document describes the feature alone, as it is on `main`. Later the same day [protocol-pdf](../protocol-pdf/PRD.md) (PR #109) added «Готовий до підпису» to the status filter and «Перенумерувати за датами» to «Усі».

## 2. Goals

- A person finds a protocol in any state on one page.
- A signed protocol is found by what was signed, whatever changed in the cards since.
- Addresses kept from before still work.

## 3. Non-goals

- The page of one protocol — [protocol-page](../protocol-page/PRD.md).
- How a number is given, the PDF, the vote, renumbering — [protocol-pdf](../protocol-pdf/PRD.md).
- Writing the entries of the реєстр — signing, [T29](../board-protocol/tasks/T29-lock-with-signed-copy.md).
- Searching computed sums and shares — T50 leaves them out; the sums of their cards are searched.
- An exact sum in the form — from–to covers it; the registry search still accepts one in the contract.

## 4. User stories

US-01 follows parent US-19; US-02 to US-04 split it by role and are worded here.

### US-01: Find any protocol on one page

**As a** член правління
**I want** one page that lists every protocol and the signed decisions, with the same search
**So that** I find a protocol without knowing which of two menu entries holds it

### US-02: Check signed decisions

**As a** ревізор
**I want** to search the signed decisions by what was signed
**So that** a later change of a card does not hide a decision

### US-03: Not start a second protocol by mistake

**As a** член правління
**I want** to be told that the date already has an open protocol, whatever the list shows
**So that** I continue it instead of starting another

### US-04: See unfinished and withdrawn protocols clearly

**As a** член правління
**I want** to list protocols of one state, and to see no number on a withdrawn one
**So that** I do not take a withdrawn protocol for a valid one

## 5. Acceptance criteria

### AC-01 (US-01) — happy path
Parent: AC-107.
**Given** a current член правління
**When** they open «Протоколи»
**Then** they see the tab «Усі» with every protocol, newest first, and the tab «Підписані рішення» with the decisions of signed protocols; the menu and ⌘K have no «Реєстр протоколів»

### AC-02 (US-01) — happy path (old addresses)
Parent: AC-108.
**Given** an address of the реєстр or of a signed protocol kept from before
**When** somebody opens it
**Then** the реєстр address leads to «Підписані рішення»; the signed protocol opens as before, the menu marks «Протоколи», and its breadcrumb leads to that tab

### AC-03 (US-01) — happy path (one search)
Parent: AC-109.
**Given** the search form with контрагент, предмет, сума and дата
**When** a person presses «Знайти» and then switches the tab
**Then** the typed and the applied values stay and apply to the other tab; another association starts with an empty form; a search that finds nothing says «Нічого не знайдено» and keeps «Новий протокол»

### AC-04 (US-01) — domain invariant (not signed)
Parent: AC-109, AC-110.
**Given** protocols that are not signed, withdrawn ones included
**When** a search runs on «Усі»
**Then** a protocol is listed when one item meets every condition: its latest name, and the counterparty and sum on the latest card of the newest version of one linked document, confirmed or not; the date is the Kyiv date of the meeting; a card without a sum meets no sum bound; a draft without items is found by the date alone

### AC-05 (US-02) — traceability (signed)
Parent: AC-110.
**Given** a signed protocol whose document card was changed after signing
**When** a search runs on either tab
**Then** it is found by the signed name, counterparty, sum and date, all on one decision, and not by the changed card

### AC-06 (US-03) — domain invariant (same date)
Parent: AC-55, AC-109, AC-113.
**Given** an open protocol on a date, hidden by the filters or older than the rows shown
**When** a член правління picks that date in «Новий протокол»
**Then** the window says «На цю дату вже є незавершений протокол.» with a link and does not refuse; the create button waits for the check; a failed check says so and offers a retry

### AC-07 (US-01) — error
Parent: AC-111.
**Given** a search whose "from" is above its "to", or whose text holds a NUL character or invalid UTF-8
**When** it is sent from either tab
**Then** it is refused, every broken filter is named, the typed values stay and the refusal does not repeat the typed name or counterparty

### AC-08 (US-02) — authorization
Parent: AC-112.
**Given** two associations with matching protocols
**When** a person of one searches
**Then** they see nothing of the other, even when an item links a foreign document; the ревізор has both tabs and the search, without «Новий протокол»

### AC-09 (US-02) — cross-context (вимкнене ОСББ)
Parent: AC-112, association-onboarding AC-26.
**Given** a вимкнене ОСББ
**When** its member opens «Протоколи»
**Then** «Усі» shows only the notice «Доступ призупинено», and «Підписані рішення» works as before

### AC-10 (US-01) — domain invariant (privacy)
Parent: AC-112.
**Given** a search with a counterparty or a name typed
**When** it runs, is refused or fails
**Then** the text is not in the page address, the program's log, a span, or the error log of the web server

### AC-11 (US-04) — happy path (status)
Parent: AC-113.
**Given** «Усі» with «Статус» on «Усі статуси»
**When** a член правління picks a status and presses «Знайти»
**Then** only protocols in that state that meet the other conditions are listed; the choice survives a switch of tabs and does not affect «Підписані рішення»

### AC-12 (US-04) — legal competence (withdrawn)
Parent: AC-114.
**Given** a знятий з розгляду protocol, which is not a valid record of the board
**When** it is shown on «Усі», in ⌘K or on its page
**Then** it has no number, and «Підписані рішення» has no row for it; showing it changes nothing stored

## 5.1 Error catalogue

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.search_invalid` | validation | «Пошук не виконано» and a hint at each broken field | AC-07 |
| `identity.session_required` | authorization | leads to sign-in | AC-08 |
| `identity.not_current_member` | authorization | «Немає доступу» | AC-08 |
| `identity.association_disabled` | authorization | «Доступ призупинено» and the reason | AC-09 |

A text over 500 characters and a foreign cursor are refused as validation errors without a code. The form stops typing at 500.

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Latency p95, registry search | ≤ 200 ms ([parent §6](../board-protocol/PRD.md)) | request-duration metric; not measured for this feature |
| Latency, list search | TBD, see §8 | measured once in PR #110 on two associations of 3000 protocols each: 2 ms without a filter, roughly 30–450 ms with one |
| Page size | 100 rows on «Усі», 20 by default on «Підписані рішення», at most 100 | `protocols-screen.tsx`; `DefaultPageSize`, `MaxPageSize` in `app/meetings.go` |
| Text of a filter | 1–500 characters | contract, form |

## 6.1 Security / privacy

- **Data classification:** confidential: names of counterparties, sums and decisions of the board.
- **Personal data touched:** search text may name a person (a ФОП).
- **Authorization impact:** none new; both tabs read what the person could read before.
- **Abuse cases:**
  - Searching another association: refused, and foreign rows never match.
  - Reading search text from the web server's error log: the query string and the referring address are cut ([privacy](../../privacy.md)).
  - Broken text sent to cause a failure: refused as a validation error.
- **Security review:** done before merge (PR #110 Checks): no leak between associations and no blocker (task-lead log, review.md).

## 7. Metrics / KPIs

N/A - no KPI or baseline was recorded for this feature.

### 7.1 Test plan (inline, size S)

Go tests are in `services/core/internal/governance/` unless a path is given; web tests in `apps/web/src/features/governance/`.

| AC | Tests | Gap |
|---|---|---|
| AC-01 | `protocols/protocols.test.tsx` «keeps the tab in the address, «Усі» without it, and reads only the open one»; `registry/registry.test.tsx` «has no menu item of its own…»; `command-search.test.tsx` «opens from the menu and by the shortcut…»; `registry_endpoints_test.go` `TestSearchRegistryListsSignedDecisionsNewestFirst` | none |
| AC-02 | `registry/registry.test.tsx` «leads the old address of the реєстр to the tab», «keeps «Протоколи» marked on a signed protocol…» | none |
| AC-03 | `protocols/protocols.test.tsx` «keeps the applied search and the typed text across a switch of tabs…», «forgets the search for another association», «sends the filled filters…»; e2e `apps/web/e2e/protocol-draft.spec.ts` | none |
| AC-04 | `protocol_search_test.go` `TestSearchProtocolsByCardsOfDrafts`, `TestSearchProtocolsByKyivDate`, `TestSearchProtocolsPagesAndRefusals` | the withdrawn state is set by SQL |
| AC-05 | `protocol_search_test.go` `TestSearchProtocolsBySignedValues`; `registry_endpoints_test.go` `TestSearchRegistryFilters` | signed rows come from a fixture (§8) |
| AC-06 | `protocols/protocols.test.tsx` «asks for the protocols of the chosen date…», «says that the date could not be checked…», «holds the submit button…», «still warns about the date…» | a date picked and then cleared is not tested (review.md) |
| AC-07 | `protocol_search_test.go` `TestSearchProtocolsPagesAndRefusals`; `registry_endpoints_test.go` `TestSearchRegistryRejectsBrokenFilters`; `protocols/protocols.test.tsx` «marks a refused range…» | none |
| AC-08 | `protocol_search_test.go` `TestSearchProtocolsIsolatesAssociations`; `registry_endpoints_test.go` `TestRegistryIsScopedToOneAssociation`, `TestRegistryRefusesAPersonOffTheRoster`; `protocols/protocols.test.tsx` «gives a ревізор both tabs…» | no Go test found that lists protocols as the admin off the board |
| AC-09 | `services/core/internal/identity/middleware_readonly_test.go` `TestGuardMakesADisabledAssociationReadOnly`; `registry_endpoints_test.go` `TestRegistryStaysReadableWhileTheAssociationIsDisabled`; `protocols/protocols.test.tsx` «keeps both tabs in a вимкнене ОСББ…»; e2e `apps/web/e2e/us07-read-only-association.spec.ts` | none |
| AC-10 | `protocol_search_test.go` `TestSearchTextStaysOutOfSpans`, `TestSearchProtocolsPagesAndRefusals` (log); `protocols/protocols.test.tsx` «keeps the applied search…» (address) | the web server's log was checked by hand (PR #110), no automated test |
| AC-11 | `protocols/protocols.test.tsx` «offers every status…», «sends the status on «Знайти»…», «keeps the status across a switch of tabs…»; e2e `apps/web/e2e/protocol-draft.spec.ts` | none |
| AC-12 | `protocol_search_test.go` `TestWithdrawnProtocolIsAnsweredWithoutItsNumber`; `protocols/protocols.test.tsx` «shows a withdrawn protocol with its meeting alone…»; `command-search.test.tsx` «finds a withdrawn protocol…»; `protocols/protocol-page.test.tsx` «says nothing about a number of a withdrawn protocol» | the state is set by SQL |

## 8. Open questions

Found while writing this document:

- [ ] «Підписані рішення» has no way to fill on `main`: signing and withdrawing still answer "not implemented" (`services/core/internal/governance/adapters/http/stubs.go`, T29 and T30 `todo`). The filter offers «Підписаний» and «Знятий з розгляду» all the same. Default now: the tab says it is empty. — owner: Andrii Opryshko, due: T29
- [ ] The live contract does not say that the text comparison ignores the Unicode form, nor that a NUL character or invalid UTF-8 is refused; the parent's contract does. Default now: the code follows the parent. — owner: Andrii Opryshko, due: TBD
- [ ] The parent task T50 is `done`, but its line «Each of AC-107–AC-114 has a test that fails without the change» is unticked. — owner: Andrii Opryshko, due: TBD

Deferred by the review of PR #110 (task-lead log, review.md); owner Andrii Opryshko, due TBD for each:

- [ ] Which latency target holds for the list search? It reaches 450 ms on 3000 protocols, the parent asks ≤ 200 ms of the registry search. Default now: accepted, an association makes some 15–20 protocols a year.
- [ ] Picking the same date again within a few minutes briefly shows the cached answer, so the create button is active before the warning (`isLoading` in `new-protocol-dialog.tsx`; the review names `isFetching` as the fix).
- [ ] Answers have no `Cache-Control: no-store`, so search addresses stay in the browser's disk cache; older than this feature.
- [ ] A refusal by the shared validator repeats a typed sum or date to the person who typed it; older than this feature.
- [ ] ⌘K shows a general text for a lost session or access, a missing signed protocol reads as a connection error, and «Усі» goes blank when the association is disabled while the page is open; older than this feature.

## 9. Migration plan

- No new records and no change of stored ones; a withdrawn protocol only stops showing its number.
- The answer of the registry search lost the list of withdrawn numbers. The web app of this repo is the only client; a tab left open across the update needs a reload (PR #110).
- A rollback loses nothing.

## 10. RBAC and state machine

### Roles and actions

| Role | Read «Усі» | Read «Підписані рішення» | «Новий протокол» |
|---|---|---|---|
| член правління | ✓ | ✓ | ✓ |
| ревізор | read only | read only | ✗ |
| admin off the board | read only | read only | ✗ |
| person of another association | ✗ | ✗ | ✗ |
| член правління of a вимкнене ОСББ | ✗ | read only | ✗ |

### States

The feature sets no state; it lists and filters чернетка, готовий до голосування, готовий до підпису, підписаний and знятий з розгляду. Transitions: [board-protocol PRD](../board-protocol/PRD.md) and [protocol-pdf](../protocol-pdf/PRD.md).

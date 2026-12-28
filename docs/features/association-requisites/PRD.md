---
status: Draft
skill: ao-prd
retrospective: true
sources: ["PR #106", "PR #107", "docs/adr/0009", "association-onboarding AC-34..AC-49", "contract-uah-equivalent AC-12", "task-lead logs association-requisites, required-marks"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
depth: "easy"
ticket: "association-onboarding T137, T139"
---

# PRD — association-requisites

> Written after the feature shipped, from PR #106 and #107, their code, the task-lead logs and [association-onboarding](../association-onboarding/PRD.md) (US-11, AC-34..AC-49), [contract-uah-equivalent](../contract-uah-equivalent/PRD.md) (AC-12).

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md) · [repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)

## 1. Context

An association that installs spilno for itself had nowhere to keep its phone, mail and bank account, nor its fund, the company that manages the building and the agreement with it. Board decisions cite these values.

It followed the first run in the browser ([self-hosted-setup](../self-hosted-setup/PRD.md)) and came before the printed protocol, which was to use them.

The committed approach: the association's requisites and its fund are two records; two saved flags state whether there is a managing company and whether it manages the fund; the monthly service fee is stored once, as a contract; the files stay in the document library and are linked. Nothing is written by AI.

**Running record.** [association-onboarding](../association-onboarding/PRD.md) (AC-34..AC-49, tasks T137 and T139) holds the full running record; the period of a contract's amount is kept in [contract-uah-equivalent](../contract-uah-equivalent/PRD.md). A later change is made there first. This document gathers the feature in one place.

**Deviations from the first plan** (task-lead log, plan.md, «Change 2»): the settings were one page and every association was taken to have a managing company; after the owner's trial they became tabs with two flags and marks of required fields. The other forms got the marks in PR #107, together with the review of that change.

Later PRs on main: #112 added the [history of changes](../change-history/PRD.md) and the tab «Історія»; #109 prints the requisites in the [PDF of a protocol](../protocol-pdf/PRD.md).

## 2. Goals

- What the association's decisions cite is in one place, entered by the board or the адміністратор.
- The record says plainly whether the ОСББ works with a company and who manages the fund.
- An agreement the fund rests on cannot disappear from the library.

## 3. Non-goals

- Opening the association, its name, ЄДРПОУ and address — [self-hosted-setup](../self-hosted-setup/PRD.md).
- Installations that serve many associations — the values exist only where one association is served (ADR 0009).
- Printing the values — board-protocol T27–T29; the fund's wording in decisions — a later board-protocol task.
- A screen for the contracts of finance — T137 left it out.
- Several funds — the owner has one; one association has one fund.
- The price of the main contract — it was not known, so that contract is only a file (task-lead log, plan.md).
- Marks in the document card, its sums, an agenda item and a decision text — nothing is refused as empty there (parent AC-48).

## 4. User stories

### US-01: Keep the association's requisites
**As a** член правління or the адміністратор
**I want** to keep the phone, mail, IBAN and bank of the ОСББ
**So that** they are in one place for decisions and protocols

### US-02: Keep the fund and the company
**As a** член правління or the адміністратор
**I want** to keep the fund, the управляюча компанія, their agreement and the monthly fee
**So that** a decision can rest on them

### US-03: Rely on the linked agreement
**As a** член правління
**I want** a linked contract or addendum to stay in the library
**So that** the fund never points to a missing file

### US-04: Read without changing
**As a** ревізор
**I want** to see all these values
**So that** I can check what decisions cite

### US-05: Find a setting and see what is required
**As a** person who fills in a form
**I want** the settings split into tabs and the required fields marked
**So that** I know what to fill in before I save

## 5. Acceptance criteria

### AC-01 (US-01) — happy path (parent AC-34)
**Given** the association of an installation that serves one
**When** a член правління or the адміністратор saves «Контакти і рахунок ОСББ»
**Then** the phone is kept as +380 and 9 digits, the IBAN in capitals without spaces, the rest without spaces around; every value is optional, and one left blank is cleared

### AC-02 (US-01) — error (parent AC-35)
**Given** the same form
**When** it is saved with a phone that is not Ukrainian, a broken mail, an IBAN that is not UA and 27 digits with a correct check number, or a bank name over 200 characters
**Then** every broken field is named at once, no typed value is repeated, and nothing changes

### AC-03 (US-01, US-02) — cross-context, nothing filled in (parent AC-42)
**Given** a new or upgraded installation where nothing was saved
**When** a member opens the settings or the contracts
**Then** the requisites and the fund are empty, both flags are off, and earlier contracts read as one-off

### AC-04 (US-02) — happy path and traceability (parent AC-36)
**Given** both flags on
**When** the fund is saved with its name, account, contribution per m² a month, the company, the two documents, the date of the addendum and the fee a month
**Then** the fund is kept, and one contract in hryvnias holds the fee: the company as counterparty, the period «на місяць», signed on the date of the addendum, without an end; the fund names that contract

### AC-05 (US-02) — domain invariant, one record of the fee (parent AC-37)
**Given** a saved fund with a fee
**When** it is saved with another fee, date or company name, or with the fee and date cleared, or twice at once
**Then** the same contract is updated, or deleted; two saves at once leave one contract; other contracts stay as they were

### AC-06 (US-02) — error (parent AC-38)
**Given** the fund form
**When** the fee comes without the date or the date without the fee, the company has no name, a name or bank is over 200 characters, the IBAN is wrong, the ЄДРПОУ is not 8 digits, an amount is not above zero or is over 999 999 999 999,99 грн, or a document is not in this association's library
**Then** every broken field is named at once, no typed value is repeated, and nothing changes

### AC-07 (US-02) — domain invariant, the two flags (parent AC-45)
**Given** the tab «Компанія і фонд»
**When** a person sets «ОСББ працює з управляючою компанією» and, only with it, «Фондом керує управляюча компанія»
**Then** the form shows the company's fields with the first flag and the addendum, its date and the fee with the second; the fund's name, account and contribution are always there and optional

### AC-08 (US-02) — error, a value a flag rules out (parent AC-46)
**Given** a save with a value its flags rule out, or with the second flag on without the first
**When** it reaches the system
**Then** every such field is refused once, a ruled-out document is not looked up, and nothing changes

### AC-09 (US-02) — domain invariant, switching a flag off (parent AC-47)
**Given** saved or typed values under a flag
**When** a person switches the flag off
**Then** the app names what will be cleared and asks; «Скасувати» keeps everything; after «Вимкнути» and a save the values and the record of the fee are gone, and the files stay in «Документи», no longer linked. With nothing under the flag it asks nothing

### AC-10 (US-03) — domain invariant, linked documents (parent AC-39)
**Given** a document the fund links
**When** a член правління deletes it by any of its versions, splits it, or its справа is deleted
**Then** the system refuses and nothing is removed; a deletion that meets a link being saved waits and is then refused; after the link is taken off the document can be deleted

### AC-11 (US-04) — authorization (parent AC-40)
**Given** the association of an installation that serves one
**When** a ревізор opens the values, or somebody saves them
**Then** the ревізор sees them with every control off; a член правління and the адміністратор off the board save them; a ревізор, a person off the roster and anybody of a вимкнене ОСББ are refused

### AC-12 (US-01, US-02) — authorization, many associations (parent AC-41)
**Given** an installation that serves many associations
**When** anybody reads or saves the requisites or the fund
**Then** the system answers that there is no such thing here, and the settings show neither

### AC-13 (US-01, US-02) — cross-context, isolation (parent AC-43)
**Given** two associations in one database
**When** the values, the fee's contract or a document of one are asked for in the scope of the other
**Then** nothing is seen, changed or linked

### AC-14 (US-02) — domain invariant, the period of an amount (contract-uah-equivalent AC-12)
**Given** a contract
**When** it is registered with no period, with «на місяць», or with an unknown period
**Then** it reads as one-off, as monthly, or is refused; the гривневий еквівалент of a monthly amount in euro or dollars is that of one month

### AC-15 (US-05) — happy path, tabs (parent AC-44)
**Given** the settings of an installation that serves one association
**When** a person moves between «ОСББ», «Компанія і фонд», «Протоколи» and «Сховище»
**Then** the open tab is in the address, the browser's Back returns to the previous one, typed values survive a switch, the arrow keys only move the focus, and a Google consent started in the settings returns to «Сховище»

### AC-16 (US-05) — happy path, marks in the settings (parent AC-48)
**Given** the first-run form or a form of the settings
**When** a person who may save fills it in
**Then** a field that is refused when empty has «*» and is announced as required, with the note «* обов’язкове поле»; the company's name is marked while its flag is on, the date once a fee is typed, the fee once a date is; spaces are no fee; a form that is only read, and the requisites, have no marks

### AC-17 (US-05) — happy path, marks in the other forms (parent AC-49, board-protocol AC-98)
**Given** the filing form, the оператор's check, decision and disabling forms, the roster form, the new protocol and meeting dialogs, or the document upload
**When** a person fills it in
**Then** the fields refused when empty are marked and optional ones are not; the document of a decision is marked only while the names differ; an upload that is blocked marks nothing

### AC-18 (US-05) — error, a partly typed date (parent AC-49)
**Given** a term end in the filing or the roster form, or the date of the addendum
**When** the form is sent with the date typed in part
**Then** the field says «Введіть дату повністю» and nothing is sent

### AC-19 (US-02) — domain invariant, somebody else's save (T139; no parent AC)
**Given** an open settings form where an edit was undone, or a flag was switched off
**When** another person saves meanwhile and the form reads again
**Then** the form shows the other person's values and the next save does not erase them unseen

Legal competence: N/A - no rule that limits who records these values was recorded at the time.

## 5.1 Error catalogue

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.application_invalid` | validation | a text at each broken field, e.g. «Перевірте IBAN: UA і 27 цифр» | AC-02 |
| `identity.session_required` | authorization | (existing) | AC-11 |
| `identity.not_current_member` | authorization | (existing) | AC-11, AC-13 |
| `identity.board_only` | authorization | Змінювати може лише правління | AC-11 |
| `identity.association_disabled` | authorization | (existing; with the reason) | AC-11 |
| `identity.self_hosted_only` | not_found | (the web app does not ask, so it has no text) | AC-12 |
| `governance.document_in_use` | conflict | Документ використовує протокол, … або договір з управляючою компанією, тому видалити його не можна. | AC-10 |
| `governance.case_in_use` | conflict | (no text in the web app: no screen deletes a справа) | AC-10 |

A broken fund (AC-06, AC-08) and an unknown period (AC-14) are refused with the list of fields and no code (§8). The texts of the fund's fields are in `apps/web/src/i18n/uk.ts`, `fund.fieldErrors`.

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Latency, throughput, availability | TBD: no target was stated for this feature; the defaults are in [association-onboarding §6](../association-onboarding/PRD.md) | not measured |
| Money bound | внесок and винагорода 1..99 999 999 999 999 kopiyky | `maxAmountKopiyky`, `finance/domain/fund.go`; `TestFundNormalize` |
| Text bound | names and banks ≤ 200 characters, mail ≤ 320 | `finance/domain/fund.go`, `identity/domain/requisites.go` |
| Records | 1 fund and ≤ 1 contract of the fee per association | primary key; `TestConcurrentFundSavesMakeOneContract` |
| Upgrade | 0 manual steps, 0 changed contracts | `TestFundMigrationsKeepContracts` |

## 6.1 Security / privacy

- **Data classification:** Confidential — account numbers and contacts.
- **Personal data touched:** phone and mail of the association; a typed ЄДРПОУ, where a person may enter a personal number by mistake.
- **Authorization impact:** no new role. The адміністратор off the board may save both records and link documents, not upload them.
- **Abuse cases:**
  - Reading another association's accounts: refused as an unknown association; row-level policies stand behind it (AC-13).
  - Learning a value from an error: texts are fixed and never repeat it (AC-02, AC-06).
  - Linking a document of another association: it is «not in the library» (AC-06, AC-13).
  - Quietly changing an account number: raised by the security review and dismissed then, as the owner kept «no history»; since #112 the [history of changes](../change-history/PRD.md) records it.
- **Privacy page:** [docs/privacy.md](../../privacy.md) names these entries.
- **Security review:** passed for the first part of #106, for its tabs and flags (after the merge) and for #107 (task-lead logs, review.md). No report file is in the repo.

## 7. Metrics / KPIs

N/A - not recorded at the time: no baseline or target was set for this feature.

## 8. Open questions

- [ ] A broken fund is refused without a `code`, while [the API rules](../../../.claude/rules/openapi.md) ask a refusal made by a context to carry one (`validationProblem`, `finance/adapters/http/handler.go`). Default now: no code, the web app reads the fields. — owner: Andrii Opryshko, due: TBD
- [ ] A sum over the upper bound is refused with a text about zero («Впишіть суму, більшу за нуль…», `uk.fund.fieldErrors`), and the parent AC-38 does not name the bound. Default now: as is. — owner: Andrii Opryshko, due: TBD
- [ ] Unsaved values on another tab are not shown in any way. Default now: as is; the owner chose a mark on the tab as a separate small PR (task-lead log, required-marks/user-review.md), not found on main. — owner: Andrii Opryshko, due: TBD
- [ ] The question before switching off says «Після збереження буде очищено», though unsaved text is forgotten at once. Deferred in review as wording. — owner: Andrii Opryshko, due: TBD
- [ ] The shared request validator repeats a malformed date, id or number to its sender. Deferred in review: older than this feature, not logged, no phone, mail, IBAN or code among them (task-lead log, association-requisites/review.md). — owner: Andrii Opryshko, due: TBD
- [ ] The IBAN rule is written twice, in identity and finance (ADR 0009, accepted). Default now: change both. — owner: Andrii Opryshko, due: when the rule changes
- [ ] The acceptance boxes of T137 and T139 are not ticked although both are `done`. Default now: left as they are. — owner: Andrii Opryshko, due: TBD
- [x] Who keeps these values and where? Closed 2026-12-27 by the product owner: the board and the адміністратор, in «Налаштування» (parent §8).
- [x] Is everything on one page, and does every association have a company that manages its fund? Closed 2026-12-27 by the product owner: tabs, and two flags off until set (parent §8).
- [x] What of a term end typed in part? Closed 2026-12-27 by the product owner: an error at the field, in PR #107 (task-lead log, required-marks/user-review.md).

## 9. Migration plan

- **New records:** the requisites and the fund, one of each per association, empty until the first save.
- **Existing records:** contracts get an empty period, which reads as one-off; no backfill. PR #106 reports an upgrade of a database made by `main` with existing rows unchanged.
- **Reversibility:** tried before the flags were added: the previous version runs on the new schema and keeps the new data unseen, reads the monthly fee without its period, and lets a linked document be deleted; the new version then asks for another document (task-lead log, association-requisites/review.md). Undoing the migrations drops both records and the periods; contracts stay.
- **Rollout:** one step, applied by the API at start. #107 changed no contract, migration or setting.

## 10. RBAC and state machine

### Roles and actions

| Role | See the values | Save requisites and fund | Link a library document | Upload a document |
|---|---|---|---|---|
| член правління | ✓ | ✓ | ✓ | ✓ |
| адміністратор off the board | ✓ | ✓ | ✓ | ✗ |
| ревізор | read only | ✗ | ✗ | ✗ |
| anybody of a вимкнене ОСББ | ✗ | ✗ | ✗ | ✗ |
| a person off the roster | ✗ | ✗ | ✗ | ✗ |

### States

The records have no lifecycle; the two flags give the fund three allowed shapes:

- **Без компанії** — both flags off; only the fund's own values.
- **Компанія без фонду** — the first flag on; the company and the main contract too.
- **Компанія керує фондом** — both on; the addendum, its date and the fee too.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| any shape → any shape | член правління, адміністратор | what the new shape rules out is empty; with a company its name is given | AC-04, AC-07, AC-09 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| any → the second flag without the first | a company that is not there cannot manage the fund | AC-08 |
| any → a shape with a value it rules out | the value would be stored unseen | AC-08 |

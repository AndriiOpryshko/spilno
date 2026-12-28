---
status: Approved
skill: ao-prd
owner: "Andrii Opryshko"
reviewers: ["Andrii Opryshko (голова правління, document owner)", "Tech Lead"]
approved_by: "Andrii Opryshko"
approved_at: "2026-11-05"
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
depth: "easy"
ticket: ""
---

# PRD — association-onboarding

> **Inputs:** [idea brief](./idea-brief.md) (ao-discovery, Confirmed 2026-11-05) · [CONTEXT](./CONTEXT.md) · shared terms in [board-protocol CONTEXT](../board-protocol/CONTEXT.md)
> **Reference context:** `services/core/internal/identity` — module, stub handler (sign-in, session, sign-out), the association, account, session and Google-connection records (`migrations/00004`, `00009`–`00011`; an account carries exactly one association today); `services/core/internal/governance` — roster entry with a term and no position (`migrations/00012`, `domain/board_member.go`: `Term.CoversDate` counts the end date as covered, `BoardMemberEntry.Validate`), the `governance.*` error registry (`domain/errors.go`).
> **Other channels:** board-protocol `PRD.md` §3, AC-19; board-protocol ADR-0003, ADR-0005, ADR-0014, ADR-0015; board-protocol tasks T08 (`bootstrap-member`), T12 (`cmd/google-connect`); `docs/design/stage1-screens-spec.md` BR-21, §14.

## 1. Context

> **Amended 2026-12-27** (product owner, [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)): connecting an association through an application and the оператор exist only with `SPILNO_HOSTED=true`; by default one installation serves one association.

Спільно serves one association today, and that association was set up by hand by the developer: a record for the association, a command that adds the first член правління, another that connects the association's document storage. A second association, or a new голова правління whom the outgoing board never added to the roster, needs the developer again. Nothing records who checked that the person really heads the association: no document shows the register's керівник, nobody's signature proves the applicant is that person, and the ревізійна комісія or a співвласник cannot trace who runs the association in Спільно back to the state register (brief §2, §3).

Why now: the approved board-protocol tasks T08 and T12 would make this setup a developer command; this feature replaces both before they are built, so the first association connected after Stage 1 needs no developer at all. Growing to many associations is not the goal (brief §4).

Committed approach (brief §13, Approach C): anyone signs in with their own sign-in account and, as голова правління, files a заявка на підключення with the ЄДРПОУ, name, address, their position and term, and a витяг з ЄДР signed with their КЕП. The оператор checks the КЕП signature and the extract outside Спільно, records the signer, the керівник, the extract's ЄДРПОУ and date, and approves or rejects with a reason. A newly elected голова files a запит на передачу into the same queue; its approval adds them to the roster and ends the previous голова's term. The оператор can disable an association (its members keep read and download access to the signed protocols only) and enable it again. The board connects the association's document storage itself, with the association's own account. AI boundary: no AI anywhere in this feature. The applicant types the association data; the оператор enters the signer, the керівник, the extract's ЄДРПОУ and date after checking the signed extract outside Спільно; Спільно checks nothing in the file automatically; its only checks are deterministic comparisons of what the people entered (розбіжність імен, the extract's age, the ЄДРПОУ match); the оператор decides.

Traceability and deviations:
- Read: the reference contexts in the Inputs block; board-protocol ADR-0003 (sign-in refuses a person whose address matches no roster entry — this feature reverses that rule for the application flow, ADR needed), ADR-0005 (storage on the association's account), ADR-0015 (association isolation by explicit filter, the cross-association guard deferred until a second association — this feature is that moment, ADR needed).
- Amends board-protocol PRD §3 (the non-goal «onboarding other associations») and AC-19 (a signed-in person off the roster now sees their own заявка, still nothing of any association). Replaces tasks T08 and T12.
- Brief §15 «who checks the КЕП signature» closed 2026-11-05 and amended the same day at the SAD pass (product owner: «вся перевірка — ручна і за кадром»): the оператор checks the signature and the extract outside Спільно (a public verification service) and records the result; approval is refused until it is recorded (AC-03). Deviation from brief §16, where the signer and the керівник were «data»: they are entered by the оператор from the checked extract.
- Brief §15 «what the applicant sees while the оператор is away more than a week» closed: the filing date and the оператор's contact address (AC-05); the risk «single operator unavailable» (brief §10) is measured by the decision-time KPI (§7).
- Deviation: an extract whose ЄДРПОУ, as recorded by the оператор, differs from the one typed blocks approval (brief §16 names only the advisory name check) — reason: an extract of another association is never a proof of office.
- Deviation: an extract older than 30 days raises an advisory warning to the оператор (AC-11b) — reason: brief §9 «ЄДР lags after an election» works the other way too; a stale extract may name a голова already replaced. It never blocks and needs no named document.
- Deviation: approving over an open розбіжність імен requires the оператор to name the document relied on (brief §9 «nothing is decided without a document»).
- Deviation: a second заявка на підключення for a code that already has one pending is accepted and shown to the оператор as competing (brief §9 refused it) — reason: otherwise an impostor who files first locks the real голова out, the top risk of brief §10.
- Brief §9 «the document storage is connected only with the association's own account» is enforced as far as Спільно can see: an account whose address is a член правління's sign-in address is refused (AC-28b); a personal account with another address cannot be told apart (§6.1).
- Clarified 2026-11-10 (clarify-prd, product owner): the оператор role and a roster membership may sit on one sign-in account, and the оператор decides nothing they filed themselves (AC-16b, AC-16c); anyone may file a запит на передачу, on the roster or not (AC-17); a transfer ends only the previous голова's entry (AC-19); a competing запит stays decidable after another was approved (AC-19b); a term start later than the filing date is refused (AC-02); names are compared after levelling their spelling (AC-11); the signature is never checked at filing (§10 States).
- Product owner 2026-11-05: a person may be голова or член правління of several associations at once («можеш бути головою хоч всіх ОСББ Києва, якщо за тебе проголосують»); membership comes from each association's roster, not from the account.

## 2. Goals

- A голова правління connects their association, or takes it over after an election, without the developer, and the оператор decides on a signed proof of office.
- Every connected association and every change of голова carries a checkable chain: the КЕП-signed витяг з ЄДР, the signer, the оператор's decision and its reason.
- Data of one association is never visible to a person who is not on its roster, guarded by a check that blocks a release.

## 3. Non-goals

- The оператор disabling one person's account — the board manages its own roster (brief §5, interview 2026-11-05).
- Periodic re-checks of ЄДР and alerts on a change of керівник — parked Approach B, effort L and a paid, lagging register source (brief §14).
- Filling the association's data from ЄДР by code — no free per-code source of the current керівник (brief §6, §14).
- Payment, tariffs, a trial period — not a goal at this scale (brief §5).
- Several operators and operator roles — one product owner runs Спільно (brief §5).
- Co-owners' accounts and the ревізійна комісія's own access — a separate feature (brief §5, board-protocol §3). **Amended 2026-12-27:** the ревізор now has read access ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)); co-owners still have none.
- Notifications about a decision by mail or messenger — Спільно has no delivery channel (board-protocol ADR-0003); the applicant sees the decision after signing in.
- Automatic checking of the КЕП signature or reading of the extract inside Спільно — product owner 2026-11-05 at the SAD pass: the оператор checks manually outside Спільно; revisit if manual checks become the bottleneck of the decision-time KPI (§7).
- Filing without a КЕП, or with only an election protocol — proof of office is the КЕП-signed extract; the form explains how to get a КЕП (brief §9).

## 4. User stories

### US-01: File an application to connect the association
**As a** голова правління
**I want** to sign in and file a заявка на підключення with the association's data and the КЕП-signed витяг з ЄДР
**So that** my association starts using Спільно without the developer

### US-02: Follow, fix and refile the application
**As a** голова правління
**I want** to see whether my заявка на підключення is очікує, схвалена or відхилена, read the reason of a rejection, fix it and file again
**So that** I know what happens and can correct a mistake without starting over

### US-03: Decide an application
**As an** оператор
**I want** to review a заявка на підключення with the signer, the керівник named in the extract and any розбіжність імен, then approve it or reject it with a reason
**So that** only a person proven by a signed document becomes the first член правління of a new association

### US-04: Request a transfer after an election
**As a** голова правління
**I want** to file a запит на передачу for an association already connected, with a витяг з ЄДР naming me and signed with my КЕП
**So that** I take over the association in Спільно even when the previous board does not add me

### US-05: Decide a transfer request
**As an** оператор
**I want** to approve or reject a запит на передачу with a reason, seeing competing requests for the same association side by side
**So that** the new голова joins the roster and the previous голова's access ends, on a document and with a recorded reason

### US-06: Disable and enable an association
**As an** оператор
**I want** to disable a підключене ОСББ with a reason and enable it again
**So that** a disputed or abandoned association stops changing records while its signed protocols stay readable

### US-07: Work in a disabled association
**As a** член правління
**I want** to see «доступ призупинено» with the reason and still read and download the signed protocols of the реєстр протоколів
**So that** the association keeps its record even while it is вимкнене ОСББ

### US-08: Connect the association's document storage
**As a** член правління
**I want** to connect the association's own storage account and see which account holds the files
**So that** documents stay with the association, not with a member who may leave

### US-09: See how the голова was confirmed
**As a** член правління
**I want** to see on the association's card which витяг з ЄДР, signed by whom, the оператор relied on, and when the decision was made
**So that** I can show the ревізійна комісія who runs the association in Спільно and why

### US-10: Set up the association of one's own installation
**As an** адміністратор of an installation that serves one association
**I want** to open the association and correct its data in the browser
**So that** I set up spilno without commands on the server

### US-11: Keep the association's contacts, accounts, fund and managing company
**As a** член правління or the адміністратор of an installation that serves one association
**I want** to keep its phone, mail and bank account, and the fund with its account, contribution, managing company, contract and service fee
**So that** what the association's decisions cite is in one place

### US-12: See who changed what
**As a** член правління, ревізор or адміністратор of an installation that serves one association
**I want** to see who changed the association's settings and documents, when, and what was there before
**So that** a changed account number or a deleted document can be traced to a person

### US-13: Move the files to another storage account
**As a** член правління or the адміністратор
**I want** to change the Google account that holds the files and have every file moved to it
**So that** the association can leave a personal or a wrong account without losing a document

## 5. Acceptance criteria

### AC-01 (US-01) — happy path
**Given** a person signed in with their sign-in account, whether or not they are a член правління of another association, with a витяг з ЄДР for ЄДРПОУ 12345678 signed with their valid КЕП
**When** they file a заявка на підключення with that ЄДРПОУ, the association's name and address, their own full name (ПІБ), their term start and, when they know it, their term end; the position is always «голова правління» and is not chosen by the applicant
**Then** the system records the заявка as очікує with the filing date, keeps the signed extract file with it unchanged, and shows «Заявку подано, очікує розгляду оператором»

### AC-02 (US-01) — error
**Given** a голова правління filling a заявка на підключення
**When** they file it with the ЄДРПОУ not of 8 digits, the name or address empty, their full name empty, a position other than «голова правління», the term start missing or later than the filing date, or no extract file attached; a запит на передачу is refused the same way for its own fields
**Then** the system refuses and names every missing or wrong field at once, and nothing is recorded

### AC-03 (US-03) — domain invariant (signature checked by the оператор)
**Given** an оператор reviewing a заявка на підключення or a запит на передачу that очікує, who has not yet recorded the check of the extract (the signer, the signing date, the керівник, the extract's ЄДРПОУ and date)
**When** the оператор approves it
**Then** the system refuses with «Спершу перевірте підпис КЕП і внесіть підписанта, керівника, код і дату витягу»; a signature the оператор found invalid is a rejection with that reason (AC-14)

### AC-03b (US-03) — domain invariant (edge case: extract of another association)
**Given** a заявка на підключення with the typed ЄДРПОУ 12345678, for which the оператор recorded that the extract names ЄДРПОУ 87654321
**When** the оператор approves it
**Then** the system refuses with «Витяг стосується іншого ОСББ — відхиліть заявку або перевірте внесений код», and the заявка stays очікує

### AC-04 (US-01) — domain invariant (code already connected)
**Given** an association with ЄДРПОУ 12345678 that is підключене ОСББ
**When** a person files a заявка на підключення for ЄДРПОУ 12345678
**Then** the system refuses with «Це ОСББ вже підключене — зверніться до голови вашого ОСББ або подайте запит на передачу», does not show who heads it, and offers the запит на передачу form

### AC-04b (US-01) — domain invariant (edge case: duplicate by the same person)
**Given** a person with a заявка на підключення for ЄДРПОУ 12345678 that очікує
**When** they try to file a second заявка for the same ЄДРПОУ
**Then** the system refuses with «У вас уже є заявка на це ОСББ» and shows the open one

### AC-04c (US-03) — domain invariant (edge case: competing applications)
**Given** a заявка на підключення for ЄДРПОУ 12345678 that очікує, filed by one person
**When** another person files a заявка for the same ЄДРПОУ with their own signed extract
**Then** the system records it as очікує without telling the second applicant that another заявка exists; the оператор sees both side by side marked «конкуруюча заявка»; once one is approved, approving the other is refused as for a connected code (AC-04), and the оператор rejects it with a reason

### AC-04d (US-01) — cross-context (edge case: member of several associations)
**Given** a current член правління of ОСББ «Сонячний» whose заявка на підключення for ОСББ «Липки» was approved
**When** they sign in
**Then** they choose which association to work in — every page and action names its association, the choice is not kept for the session, so two windows can hold two associations — and the records, roster and settings of each association are shown only within that association and only to a person on its own roster

### AC-05 (US-02) — happy path
**Given** a голова правління whose заявка на підключення очікує since 2026-11-10
**When** they sign in
**Then** they see their заявка with the status «очікує розгляду з 10.11.2026» and the оператор's contact address, and nothing of the association it names

### AC-06 (US-02) — happy path (refile after rejection)
**Given** a голова правління whose заявка на підключення is відхилена with the reason «у витягу інший керівник, документа про обрання не надано»
**When** they attach a new витяг, correct the fields and file it again
**Then** the system records the same заявка as очікує again with the new filing date, keeps the rejected version and its reason in the заявка's history, and shows the new status

### AC-07 (US-02) — authorization
**Given** a person signed in who is not on the roster of ОСББ «Липки» (an applicant whose заявка очікує, a member of another association, or nobody)
**When** they try to open the реєстр протоколів, a справа or the roster of ОСББ «Липки»
**Then** the system denies access the same way whether the record exists or not

### AC-08 (US-03) — happy path
**Given** an оператор reviewing a заявка на підключення that очікує, with the check of the extract recorded, the extract's ЄДРПОУ equal to the typed one and no розбіжність імен
**When** the оператор approves it
**Then** the system creates the підключене ОСББ with the ЄДРПОУ, name and address from the заявка, records the decision with its date and the оператор, and the applicant becomes its first член правління with the position голова правління and the term from the заявка

### AC-09 (US-03) — cross-context
**Given** a заявка на підключення the оператор has just approved
**When** the applicant signs in
**Then** they appear in the association's roster as a current член правління from the term start in the заявка, can open the реєстр протоколів and add the other члени правління, and see that the document storage is not yet connected

### AC-10 (US-03) — traceability
**Given** an оператор opening a заявка на підключення
**When** the review page shows the association's data and the applicant
**Then** every value names its source: ЄДРПОУ, name, address, the applicant's full name, position and term «введено заявником»; the керівник, the extract's ЄДРПОУ and date «з витягу з ЄДР, внесено оператором <дата перевірки>»; the signer and the signing date «з КЕП, перевірено оператором <дата перевірки>»; until the check is recorded these values show «не перевірено»

### AC-11 (US-03) — traceability (advisory розбіжність імен)
**Given** a заявка на підключення or a запит на передачу where the applicant's full name typed in the filing and the signer and the керівник recorded by the оператор are not all the same person — three names are the same person when they are equal after ignoring letter case, extra spaces, the form of the apostrophe and the order of the words; any other difference (another surname, a missing по батькові, Latin letters instead of Cyrillic) is a розбіжність
**When** the оператор records the check or opens it again
**Then** the system shows a розбіжність імен warning naming which values differ, and does not block approval or rejection by itself

### AC-11b (US-03) — traceability (advisory: extract age)
**Given** a заявка на підключення or a запит на передачу whose витяг з ЄДР is dated, as recorded by the оператор, more than 30 days before the filing date
**When** the оператор records the check or opens it again
**Then** the system shows «Витяг сформовано <дата> — старший за 30 днів», and approval needs nothing more than without the warning

### AC-12 (US-03) — legal competence
**Given** a заявка на підключення or a запит на передачу with an open розбіжність імен (for example, the extract still names the previous голова after an election)
**When** the оператор approves it without naming the document relied on (a typed reference of up to 500 characters, for example «протокол загальних зборів № 3 від 01.03.2026»; no file is uploaded)
**Then** the system refuses and says «Схвалення з розбіжністю потребує документа: вкажіть, на чому ґрунтується рішення» — the оператор checks documents and does not decide who heads the association, which the general meeting or the board does per the charter and ЄДР records

### AC-13 (US-03) — error
**Given** an оператор reviewing a заявка на підключення or a запит на передачу that очікує
**When** the оператор rejects it with an empty reason
**Then** the system refuses with «Вкажіть причину — її побачить заявник», and the заявка stays очікує

### AC-14 (US-03) — happy path (reject)
**Given** an оператор reviewing a заявка на підключення that очікує
**When** the оператор rejects it with the reason «у витягу інший керівник, документа про обрання не надано»
**Then** the system records the заявка as відхилена with the reason, the date and the оператор, no association is created, and the applicant sees the reason after signing in

### AC-15 (US-03) — domain invariant (refused transitions)
**Given** a заявка на підключення or a запит на передачу that is схвалена, or відхилена and not refiled
**When** the оператор tries to approve or reject it again
**Then** the system refuses with «Рішення за цією заявкою вже ухвалено» and the recorded decision stays unchanged

### AC-16 (US-03) — authorization
**Given** a person signed in who is not the оператор (a член правління, a голова with a pending заявка, anyone)
**When** they try to open the list of заявки, approve, reject, disable or enable an association
**Then** the system denies access and shows nothing of the operator's queue

### AC-16b (US-03) — authorization (the оператор role opens no association records)
**Given** the оператор signed in
**When** they try to open a протокол правління, a справа or the roster of an association whose roster they are not on
**Then** the system denies access the same way as to any person off that roster (AC-07): the оператор role gives заявки, запити and their extracts only, never an association's records; an оператор who is also a current член правління of an association works there as its member, with a member's rights and nothing more

### AC-16c (US-03) — domain invariant (the оператор's own filing)
**Given** a заявка на підключення or a запит на передачу that очікує, filed by the person who is the оператор
**When** the оператор tries to approve or reject it
**Then** the system refuses with «Це ваша власна заявка — оператор не ухвалює рішення щодо себе», and it stays очікує

### AC-17 (US-04) — happy path
**Given** a підключене ОСББ with ЄДРПОУ 12345678 and a newly elected голова правління, whether or not they are already on its roster, with a витяг з ЄДР naming them and signed with their valid КЕП
**When** they file a запит на передачу for ЄДРПОУ 12345678 with their term start
**Then** the system records the запит as очікує, keeps the signed extract, and shows «Запит на передачу подано, очікує розгляду оператором» without revealing who is on the current roster

### AC-18 (US-04) — domain invariant (not connected)
**Given** no підключене ОСББ with ЄДРПОУ 12345678
**When** a голова правління files a запит на передачу for it
**Then** the system refuses with «Це ОСББ ще не підключене — подайте заявку на підключення» and offers the заявка form

### AC-18b (US-05) — domain invariant (edge case: signature on a transfer)
**Given** a запит на передачу that очікує, with no recorded check of its extract, or with an extract recorded for another ЄДРПОУ
**When** the оператор approves it
**Then** the system refuses the same way as for a заявка на підключення (AC-03, AC-03b), and the запит stays очікує

### AC-19 (US-05) — happy path + cross-context
**Given** a запит на передачу that очікує for a підключене ОСББ whose current голова was recorded by an earlier approval, with the new голова's term start 2026-11-20 typed in the запит
**When** the оператор approves it on 2026-11-25
**Then** the new голова joins the roster as a current член правління with the position голова правління from 2026-11-20 — an applicant who already has a current roster entry gets no second entry, the position of that entry becomes голова правління from that date; the previous голова's term ends on 2026-11-19, the day before the new term start (never later than the day before approval) — their whole roster entry ends, not only the position, and if they stay on the board the board adds them again; the previous голова's access ends at the moment of approval; the entries of the other члени правління are not changed by the approval, the board manages its own roster; both changes are recorded with the extract and the decision

### AC-19b (US-05) — happy path (edge case: two factions)
**Given** two запити на передачу that очікує for the same association
**When** the оператор opens either one
**Then** the system shows both side by side marked «конкуруючий запит»; approving one does not decide the other, which stays очікує until the оператор rejects it with a reason or approves it; approving it later is a new transfer under AC-19 and ends the term of the голова confirmed by the first approval

### AC-19c (US-05) — cross-context (edge case: association set up by hand)
**Given** the association set up by hand before onboarding, with no ЄДРПОУ and no голова recorded by an approval, and its голова who is a current член правління
**When** they file a запит на передачу from the association's card with its ЄДРПОУ and a витяг з ЄДР naming them, and the оператор approves it
**Then** the запит is attached to that association, its ЄДРПОУ is recorded from the запит, their roster entry gets the position голова правління, no other term ends, and the card shows the extract instead of «підключено вручну, без витягу»; while the голова of that association is the оператор, the запит cannot be decided (AC-16c) and the association keeps «підключено вручну, без витягу»

### AC-20 (US-05) — traceability
**Given** an approved запит на передачу
**When** a член правління opens the roster
**Then** the entries of the new and the previous голова show «призначено / повноваження завершено за запитом на передачу від <дата>, схвалено оператором <дата>» with a link to the extract

### AC-21 (US-06) — happy path (disable)
**Given** a підключене ОСББ
**When** the оператор disables it with the reason «спір щодо складу правління»
**Then** the association becomes вимкнене ОСББ, the reason, the date and the оператор are recorded, and on their next action its members see «Доступ призупинено: спір щодо складу правління»

### AC-22 (US-06) — error
**Given** a підключене ОСББ
**When** the оператор disables it with an empty reason
**Then** the system refuses with «Вкажіть причину — її побачать члени правління», and the association stays підключене

### AC-23 (US-06) — happy path (enable)
**Given** a вимкнене ОСББ
**When** the оператор enables it
**Then** the association becomes підключене again, every record is as it was before disabling, and the enabling is recorded with the date and the оператор

### AC-24 (US-06) — domain invariant (refused transitions)
**Given** a вимкнене ОСББ, or a підключене ОСББ
**When** the оператор tries to disable the already вимкнене one, or to enable the already підключене one
**Then** the system refuses with «ОСББ уже в цьому стані» and records nothing

### AC-24b (US-06) — cross-context (edge case: transfer for a disabled association)
**Given** a вимкнене ОСББ
**When** a newly elected голова files a запит на передачу and the оператор approves it
**Then** the roster changes as in AC-19 and the association stays вимкнене until the оператор enables it

### AC-25 (US-07) — authorization
**Given** a member of a вимкнене ОСББ
**When** they try to edit a draft, upload a document, change the roster or the settings, or connect the document storage
**Then** the system refuses with «Доступ призупинено» and the reason, and nothing changes

### AC-26 (US-07) — happy path

> **Amended 2026-12-28** ([board-protocol](../board-protocol/PRD.md) AC-107, AC-112): the реєстр is the tab «Підписані рішення» of «Протоколи»; the tab «Усі» stays unavailable.

**Given** a member of a вимкнене ОСББ
**When** they open the реєстр протоколів and download a signed protocol
**Then** the system shows the registry and serves the signed copy as before disabling

### AC-27 (US-08) — happy path
**Given** a підключене ОСББ without a connected document storage
**When** a член правління connects the association's own storage account
**Then** the system records the connection with the account's address and the member who connected it, and shows «Сховище документів: <адреса акаунта>» to every член правління

### AC-27b (US-08) — domain invariant (edge case: another account while files exist)
**Given** a підключене ОСББ whose document storage is connected and that has at least one file in it
**When** a член правління completes the consent with a Google account whose address differs from the connected account's (letter case ignored)
**Then** the connection and every file stay as they are, and the system proposes a перенесення сховища to that account (AC-60); the same account reconnects as before, and an association without files connects any other account at once. **Rewritten 2026-12-28** ([repo ADR 0011](../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md)): until then the system refused with «У сховищі ОСББ уже є файли — підключіть той самий акаунт, з яким вони були збережені»

### AC-28 (US-08) — cross-context
**Given** a підключене ОСББ without a connected document storage
**When** a член правління tries to attach a document to a справа
**Then** the system refuses with «Спершу підключіть сховище документів ОСББ» and says that any член правління can connect it

### AC-28b (US-08) — domain invariant (edge case: personal account)
**Given** a член правління connecting a storage account whose address is the sign-in address of a член правління of this association
**When** they confirm the connection
**Then** the system refuses with «Це особистий акаунт члена правління — підключіть акаунт ОСББ», and nothing is connected; on any later запит на передачу the оператор sees which account holds the files

### AC-29 (US-09) — traceability
**Given** a підключене ОСББ
**When** a член правління opens the association's card
**Then** the card shows the current голова, the витяг з ЄДР they were confirmed by with its date and signer, the оператор's decision date, and every later запит на передачу and disabling with its reason; an association connected before onboarding existed shows «підключено вручну, без витягу» until AC-19c

### AC-30 (US-02) — legal competence (term of the applicant)
**Given** a голова правління whose term end, given in the заявка or the запит, is earlier than the filing date (a term that ends on the filing date is still in force; a filing without a term end is not refused by this rule)
**When** they file the заявка на підключення or the запит на передачу
**Then** the system refuses with «Строк повноважень голови вже завершився — подайте витяг після переобрання», because a person whose term has ended does not head the association

### AC-31 (US-10) — happy path ([repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md))
**Given** an installation that serves one association and has none yet, and the адміністратор signed in
**When** they enter the association's назва, ЄДРПОУ and address and confirm
**Then** the system creates the підключене ОСББ with those values, spaces around them cut off, and «підключено вручну, без витягу»; nobody is put on the roster or becomes голова; the адміністратор lands in «Налаштування». `api open-association` on the server opens it as well

### AC-31b (US-10) — domain invariant (once)
**Given** an installation whose association exists, or is being opened at that moment in the browser or by the command
**When** another opening arrives
**Then** exactly one succeeds, the others are refused (`identity.association_already_connected`) and the existing association is unchanged

### AC-31c (US-10) — authorization
**Given** a signed-in person who is not the адміністратор, or an installation with `SPILNO_HOSTED=true`
**When** they try to open an association this way
**Then** the system refuses (`identity.not_operator`; on the hosted installation `identity.self_hosted_only`, to everyone and before anything is read), and nothing is created

### AC-32 (US-10) — happy path (edit)
**Given** the association of an installation that serves one
**When** a член правління or the адміністратор saves another назва, ЄДРПОУ or address in «Налаштування» → «ОСББ» → «Дані ОСББ»
**Then** the card, the list of the person's associations and the screens show the new values; the last save wins, and the history of changes keeps what it replaced (AC-50)

### AC-32b (US-10) — authorization (edit)
**Given** a ревізор, a member of a вимкнене ОСББ, a person off the roster who is not the адміністратор, or a hosted installation
**When** they try to change the association's data
**Then** the system refuses (`identity.board_only`, `identity.association_disabled`, `identity.not_current_member`, `identity.self_hosted_only`) and nothing changes; the ревізор sees the data

### AC-32c (US-10) — error
**Given** the form of AC-31 or AC-32
**When** it is saved with several broken fields: the name or address empty, the ЄДРПОУ not of 8 digits
**Then** the system refuses and names every broken field at once, a value of spaces only counts as empty, and nothing is recorded

### AC-33 (US-08) — happy path (another account before the first file)
**Given** an installation that serves one association, and a connected document storage with no file in it yet
**When** a член правління or the адміністратор connects again, from «Сховище» in the settings or on the card
**Then** Google lets them choose the account: the connected one or another, which replaces it under AC-27 and AC-28b. **Amended 2026-12-28:** with a file in the association another account no longer replaces the connection at once: it proposes a move (AC-27b, AC-60)

### AC-34 (US-11) — happy path (requisites, [repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md))
**Given** the association of an installation that serves one
**When** a член правління or the адміністратор saves the phone, mail, IBAN and bank in «Налаштування» → «ОСББ» → «Контакти і рахунок ОСББ»
**Then** the system keeps them with spaces around them cut off, the phone as `+380XXXXXXXXX`, the IBAN in capitals without spaces; every value is optional, a save replaces all four (one left blank is cleared), the last save wins, and the history of changes keeps what it replaced (AC-50)

### AC-35 (US-11) — error
**Given** the form of AC-34
**When** it is saved with a phone that is not a Ukrainian number, a broken mail, an IBAN that is not UA and 27 digits with a correct check number, or a bank name over 200 characters
**Then** the system refuses, names every broken field at once and at the field, with a fixed text that does not repeat the value, and nothing is changed

### AC-36 (US-11) — happy path (fund)
**Given** the association of an installation that serves one, without a fund record
**When** a член правління or the адміністратор saves in «Налаштування» → «Компанія і фонд», with both flags of AC-45 on, the fund's name, IBAN, bank and contribution per m² a month, the company's name and ЄДРПОУ, the contract and the addendum from the document library, the addendum's date and the monthly service fee
**Then** the system keeps the fund, and one finance contract holds the fee: the company as counterparty, UAH, `amount_period` «на місяць», signed on the addendum's date; the answer names it (`contract_id`)

### AC-37 (US-11) — domain invariant (one record of the fee)
**Given** a saved fund with a service fee
**When** it is saved again with another fee, date or company name, or with the fee and date cleared
**Then** the same finance contract is updated, or deleted; two saves at once make one contract

### AC-38 (US-11) — error (fund)
**Given** the form of AC-36
**When** the fee is given without the date or the date without the fee, the association works with a company and its name is empty, or a field is broken (a name over 200 characters, IBAN, an ЄДРПОУ not of 8 digits, an amount not above zero, a document that is not in this association's library)
**Then** the system refuses, names every broken field at once without repeating a value, and nothing is changed

### AC-39 (US-11) — domain invariant (linked documents)
**Given** a document the fund links as the contract or the addendum
**When** a член правління tries to delete it (by any version of it), to split it, or to delete the справа that holds it
**Then** the system refuses (`governance.document_in_use`, for the справа `governance.case_in_use`) and nothing is removed; after the link is taken off the fund the document can be deleted

### AC-40 (US-11) — authorization
**Given** the association of an installation that serves one
**When** a ревізор opens the requisites and the fund, the адміністратор off the board saves them, or a person off the roster, a ревізор or a member of a вимкнене ОСББ tries to save
**Then** the ревізор only sees the values; the адміністратор saves them and can link documents, though not upload any; the others are refused (`identity.not_current_member`, `identity.board_only`, `identity.association_disabled`) and nothing changes

### AC-41 (US-11) — authorization (hosted)
**Given** an installation with `SPILNO_HOSTED=true`
**When** anyone reads or saves the requisites or the fund
**Then** the system answers `404 identity.self_hosted_only`

### AC-42 (US-11) — cross-context (nothing filled in)
**Given** an installation where no requisites and no fund were saved, new or upgraded
**When** its members use spilno
**Then** everything works as before: the requisites and the fund are empty and both flags of AC-45 are off (the API answers 200 with both `false` and every other value null), nothing has to be filled in, and the contracts registered earlier read as one-off (`one_off`)

### AC-43 (US-11) — domain invariant (isolation)
**Given** two associations in one database
**When** the requisites, the fund, its contract or a document link of one are read, changed or deleted in the scope of the other
**Then** nothing of the first is visible or changed

### AC-44 (US-11) — happy path (tabs of the settings)
**Given** the association of an installation that serves one
**When** a person opens «Налаштування»
**Then** it is split into the tabs «ОСББ» (дані; контакти і рахунок), «Компанія і фонд», «Протоколи», «Сховище» and, last, «Історія» (AC-50); the open tab is in the address (`?tab=company|protocols|storage|history`, none for the first), and values typed in one tab are still there after a switch to another and back. A Google consent started in the settings returns to «Сховище»; one started on the card returns to the card

### AC-45 (US-11) — domain invariant (working with a company is stated)
**Given** the fund form of «Компанія і фонд»
**When** a член правління or the адміністратор sets «ОСББ працює з управляючою компанією» (`has_managing_company`) and «Фондом керує управляюча компанія» (`company_manages_fund`, only with the first) and saves
**Then** both flags are kept with the fund; both are off when nothing was saved. Without a company its name, ЄДРПОУ, contract, addendum, date and fee are empty. With a company its name is required; one that does not manage the fund has no addendum, date or fee, and the association keeps the fund itself. The fund's name, IBAN, bank and contribution are optional in every combination

### AC-46 (US-11) — error (a value a flag rules out)
**Given** a save that carries a value its flags rule out (AC-45), or «Фондом керує управляюча компанія» without a company
**When** it reaches the server
**Then** the system refuses (422), names every such field at once without repeating a value, and nothing is changed

### AC-47 (US-11) — domain invariant (switching a flag off)
**Given** a fund with values that a flag covers
**When** a член правління or the адміністратор switches that flag off
**Then** the web app asks first and says what will be cleared; after confirming and saving, those values and the finance record of the fee are gone, and the library files stay and are no longer linked

### AC-48 (US-11) — happy path (required fields are marked)
**Given** the first-run form of AC-31 or a form of «Налаштування»
**When** a person fills it in
**Then** every field the server refuses when empty has a visible «*» and is read to assistive technology as required, and such a form shows «* обов'язкове поле»; the marks follow the state at once: the company's name while its flag is on, the addendum's date once a fee is entered and the fee once a date is entered. A form without required fields has neither. **Amended 2026-12-28:** the decision template form is marked too (name, context and, while the share is on, both areas), and so are the page numbers of the split of a file ([board-protocol AC-98](../board-protocol/PRD.md)). The document card, its sums, an agenda item and the text of a decision have no mark: the server refuses no empty field there

### AC-49 (US-01..US-06) — happy path (required fields are marked, the other forms)
**Given** the form of a заявка or a запит (filing and refiling), the оператор's check, decision and disabling forms, or the form of a roster entry
**When** a person fills it in
**Then** the fields the server refuses when empty are marked as in AC-48: in the decision, the document it relies on only while the names differ, and the reason of a rejection; the reason of a disabling; in the roster form, the name and the term start (an ended entry only the name). Optional fields (the term end, the email, the position) and the «the signature is valid» checkbox are not marked. A partly typed term end is refused at its field and nothing is sent; it is checked before the other fields, so it is reported first and alone (AC-02 names all the others at once)

### AC-50 (US-12) — happy path ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md))
**Given** an installation that serves one association
**When** its data, requisites, fund, protocol settings, board roster or a decision template is created, changed or deleted, and a person opens «Налаштування» → «Історія»
**Then** the entry says who (name and mail), when, what it is about and, for every changed field, the old and the new value in full, the IBAN included; newest first, 20 entries, «Показати ще» adds the next ones

### AC-51 (US-12) — happy path (documents)
**Given** the document library
**When** a document or a new version of it is uploaded, or its card is saved or a sum confirmed
**Then** the history shows it with the file name, the author and the time, a card change with the old and the new value of each changed field

### AC-52 (US-12) — domain invariant (only real changes)
**Given** a save, a deletion or a connection
**When** it changes nothing, or the system refuses it
**Then** no entry appears; a change appears exactly once. A template whose basis document got a newer version has not changed. Connecting the storage is an entry even with the same account (AC-54)

### AC-53 (US-12) — traceability (the author)
**Given** a change
**When** its author later leaves the board or is renamed on the roster
**Then** the entry keeps the name and mail as of that moment. The адміністратор off the board is shown by mail, and only as «Адміністратор» on a change of the roster or of the protocol settings, whose versions name no author

### AC-54 (US-12) — domain invariant (storage)
**Given** the storage connection of AC-27
**When** an account is connected, again or for the first time
**Then** the entry says which account, who and when; no token, key, folder or other value of the Google connection is in the history

### AC-55 (US-12) — domain invariant (deleted and split documents)
**Given** a document with cards
**When** it is deleted, on its own or with its справа, or split into several
**Then** the history says who and when, the file name and the values of the last card, and every earlier change of the card stays readable until it is 3 years old; a split also names the new files

### AC-56 (US-12) — domain invariant (3 years)
**Given** an entry older than 3 years
**When** anyone opens the history
**Then** it is not listed. A record kept only for the history is also deleted from the database, when the next record is written or the API starts; the versions of the roster, the protocol settings and the document cards, and the uploads, stay in the database as the program's own data

### AC-57 (US-12) — authorization
**Given** the history of AC-50
**When** a person asks for it
**Then** a current член правління, the ревізор and the адміністратор read it and nobody can change or delete an entry; without a session, off the roster or in a вимкнене ОСББ it is refused like any other read; with `SPILNO_HOSTED=true` there is no tab and it answers `404 identity.self_hosted_only`

### AC-58 (US-12) — domain invariant (isolation)
**Given** two associations in one database and a person on both rosters
**When** the history of one is read
**Then** nothing of the other is in it

### AC-59 (US-12) — domain invariant (before the update)
**Given** an installation updated to the version with the history
**When** the board opens it
**Then** the association's data, requisites, fund, storage, templates and earlier deletions have no entry from before the update; the roster, the protocol settings, the uploads and the cards show what their stored versions already know, and no past author is made up

### AC-60 (US-13) — happy path (proposal, [repo ADR 0011](../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md))
**Given** a connected storage with files
**When** a член правління or the адміністратор completes the consent with another account
**Then** «Сховище» shows both addresses, the current and the new one, the number of files and their size, and offers to start or to cancel the move; nothing is copied or blocked, and the history gets no entry. A further consent with a third account replaces the proposal; the refusal of a member's personal account applies to the new account too (AC-28b); an association without files has its connection replaced at once and a leftover proposal is deleted; a consent with the connected account also drops the proposal

### AC-61 (US-13) — happy path (start)
**Given** a proposed move
**When** the person confirms it, naming the new account's address
**Then** the move starts; a start of a move already running changes nothing. If the proposal now holds another account than the one named, the system refuses (`identity.storage_move_changed`) and starts nothing. The start of a proposal checks the personal account again (AC-28b): an account that is by now a member's sign-in address is refused (`identity.storage_account_personal`)

### AC-62 (US-13) — domain invariant (files are read-only during the move)
**Given** a running move, or one that waits for a decision (AC-66)
**When** a person uploads a document or a new version, splits a file, deletes something that holds a stored file, or makes a protocol's PDF (starting a vote with «Сформувати PDF і почати голосування», finishing it, changing the number or the date of a numbered protocol, renumbering — [board-protocol](../board-protocol/PRD.md) US-18)
**Then** the system refuses with the reason (`governance.storage_moving`) and changes nothing; viewing and downloading work from the old account, and a справа without files can be deleted; cards, settings and everything else in protocols work, voting and «Повернути до формування» included

### AC-63 (US-13) — happy path (progress)
**Given** a running move
**When** a current член правління, the ревізор or the адміністратор opens «Сховище»
**Then** they see both addresses and how many files and bytes are copied of how many

### AC-64 (US-13) — domain invariant (continue after a failure or a restart)
**Given** a running move
**When** Google does not answer, refuses a request for a while, or the API restarts
**Then** the move goes on by itself from the first file not yet copied, with growing pauses of up to about a minute, and no file appears twice in the new account; what is wrong is shown on the screen meanwhile (сховище не відповідає)

### AC-65 (US-13) — happy path (the switch)
**Given** a move whose every file is copied
**When** the system has checked each copy in the new account against the record (it is there, not in the trash, the same sha256 and size)
**Then** the new account becomes the storage at once for every file, protocol PDFs and their folders included (their bytes never change), the old account's token is deleted from the database, and «Сховище» shows the new account and the address of the old one, saying that spilno deleted nothing there, and that the folder `spilno` in it may be removed by hand when no left file names that account (AC-66). The address stays until the account changes again; a reconnect of the same account keeps it

### AC-66 (US-13) — domain invariant (missing or changed files)
**Given** a move in which some files are gone from the old account or their bytes differ from the record
**When** every other file is copied
**Then** the move waits and lists those files by name with the reason («немає в старому акаунті» / «змінено» / «Google не віддає файл», when Drive does not let the file be downloaded); the person checks again («Перевірити ще раз», only those files are read again), finishes without them («Завершити без цих файлів», naming the new account and exactly the listed files; if either has changed the system refuses with `identity.storage_move_changed`) or cancels. A finish does not switch at once: the move runs again, the copies are checked, a lost one is copied again, then the switch (AC-65); a file that cannot be read by then brings the move back to waiting with only the new ones. After the switch of a finish without them the screen lists what was left behind, each with its reason and the account it stayed in. The list is permanent: a later start, check or cancel does not clear it, those files take no part in later moves, and a file leaves the list only when the files move back into its account

### AC-67 (US-13) — happy path (cancel)
**Given** a proposed move, a running one or one that waits for a decision
**When** the person cancels it
**Then** the new account's token and the record of the copies are deleted, the old account stays the storage with every file, uploads work again, and the copies already made stay in the new account (spilno deletes nothing on any Drive)

### AC-68 (US-13) — domain invariant (lost access, full new Drive)
**Given** a running move
**When** access to the old or to the new account is lost, or the new Drive is full
**Then** the screen says which, the move keeps its copies and keeps trying by itself (a root folder of the new account that is gone or in the trash counts as lost access to it, and a reconnect makes a new folder); a consent with the old account reconnects it, a consent with the new account replaces the move's token, and either makes the move try at once (a reconnect of the new account is not recorded in the history); a consent with a third account is refused (`identity.storage_move_running`). A full Drive goes on once there is space

### AC-69 (US-13) — authorization
**Given** a storage with or without a move
**When** a person starts, cancels or finishes a move
**Then** the rights are those of connecting the storage: a current член правління and the адміністратор off the board may; the ревізор sees the move and changes nothing (`identity.board_only`); a вимкнене ОСББ refuses, its running move pauses until it is enabled and is never switched while disabled; without a move each of the three actions answers `identity.storage_move_not_found`

### AC-70 (US-12, US-13) — traceability (history)
**Given** a move
**When** it is started, cancelled or finished
**Then** «Історія» says who and when: the start and the cancel with the new account, the finish with the old and the new account and, when files were left behind, their number. The switch is recorded under whoever started the move, or whoever finished it without the unreadable files; a check again does not change the author; a proposal is not recorded, nor a reconnect of the new account during a move (AC-52, AC-54)

### AC-71 (US-13) — domain invariant (an upload racing with a change)
**Given** an upload, or a protocol's PDF, whose bytes are on their way to Drive
**When** meanwhile a move starts or the storage account changes
**Then** the file is not recorded, the person is refused (`governance.storage_moving` while the move runs, `governance.storage_unavailable` if the account already changed) and the uploaded copy is removed; no record ever points to another account's Drive

## 5.1 Error catalogue

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.application_invalid` | validation | Перевірте поля заявки: <поля> | AC-02, AC-32c, AC-35 |
| `identity.signature_not_checked` | invariant | Спершу перевірте підпис КЕП і внесіть підписанта, керівника, код і дату витягу | AC-03, AC-18b |
| `identity.extract_code_mismatch` | invariant | Витяг стосується іншого ОСББ — відхиліть заявку або перевірте внесений код | AC-03b, AC-18b |
| `identity.association_already_connected` | conflict | Це ОСББ вже підключене — зверніться до голови вашого ОСББ або подайте запит на передачу | AC-04, AC-04c, AC-31b, AC-32 |
| `identity.application_already_open` | conflict | У вас уже є заявка на це ОСББ | AC-04b |
| `identity.not_current_member` | authorization | Немає доступу (existing, board-protocol ADR-0003) | AC-07, AC-16b |
| `identity.mismatch_needs_document` | invariant | Схвалення з розбіжністю потребує документа: вкажіть, на чому ґрунтується рішення | AC-12 |
| `identity.reason_required` | validation | Вкажіть причину — її побачить заявник (AC-13) / її побачать члени правління (AC-22) | AC-13, AC-22 |
| `identity.application_not_pending` | conflict | Рішення за цією заявкою вже ухвалено | AC-15 |
| `identity.not_operator` | authorization | Немає доступу | AC-16, AC-31c |
| `identity.operator_own_application` | invariant | Це ваша власна заявка — оператор не ухвалює рішення щодо себе | AC-16c |
| `identity.association_not_connected` | invariant | Це ОСББ ще не підключене — подайте заявку на підключення | AC-18 |
| `identity.association_state_unchanged` | conflict | ОСББ уже в цьому стані | AC-24 |
| `identity.association_disabled` | authorization | Доступ призупинено: <причина> | AC-21, AC-25, AC-32b |
| `identity.term_ended` | invariant | Строк повноважень голови вже завершився — подайте витяг після переобрання | AC-30 |
| `identity.storage_account_personal` | invariant | Це особистий акаунт члена правління — підключіть акаунт ОСББ | AC-28b |
| `identity.storage_move_running` | conflict | Триває перенесення файлів — підключити можна лише старий або новий акаунт | AC-68 |
| `identity.storage_move_changed` | conflict | Стан перенесення змінився. Перевірте й натисніть ще раз. | AC-61, AC-66 |
| `identity.storage_move_not_found` | not found | Зміну акаунта не розпочато (the screen shows it as the changed state: «Стан перенесення змінився. Перевірте й натисніть ще раз.») | AC-69 |
| `governance.storage_moving` | conflict | Триває перенесення файлів на інший акаунт Google Drive. Додавати й видаляти файли можна буде після його завершення. On a PDF action of a protocol the screen says: Триває перенесення файлів на інший акаунт Google Drive. PDF протоколу можна буде зробити після його завершення. | AC-62, AC-71 |
| `identity.self_hosted_only` | not found | Ця установка обслуговує багато ОСББ: відкрити чи змінити ОСББ тут не можна | AC-31c, AC-32b (repo ADR 0008), AC-41, AC-57 |
| `governance.drive_not_connected` | invariant | Спершу підключіть сховище документів ОСББ | AC-28 |
| `governance.document_in_use` | conflict | (existing, board-protocol; the web app's own text) | AC-39 |
| `governance.case_in_use` | conflict | (existing, board-protocol; the web app has no text for it and no screen that deletes a справа) | AC-39 |

Objects of another association, and another person's заявка, answer as not existing (same body as `identity.not_current_member`), so their existence is not revealed. The `identity.*` codes are registered in `identity/domain.ErrorRegistry` (with `identity.session_required`, which the board-protocol feature added), `governance.drive_not_connected` in `governance/domain.ErrorRegistry`; each is defined once, with the string above.

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Latency p95, read or list (application page, operator queue, association card) | ≤ 200 ms (default) | request-duration histogram per route |
| Latency p95, write without file (decide, disable, enable) | ≤ 500 ms (default) | same histogram |
| Latency p95, filing with the extract upload | ≤ 5 s for a 5 MB file | same histogram, filing routes |
| Throughput | ≥ 50 req/s per instance on the read path (default) | load smoke test in CI |
| Availability | 99.5 % monthly (default) | uptime check on the health endpoint |
| Durability | RPO ≤ 24 h, RTO ≤ 4 h (default) | daily backup + quarterly restore drill |
| File size | the extract is one file ≤ 5 MB: a PDF with the signature inside it, or a signed container that holds the PDF (`.p7s`, ASiC-E); a signature sent as a second, separate file is not accepted | upload validation |
| Retention | заявки, запити на передачу, extracts and decisions kept ≥ 5 years, never hard-deleted | storage policy |
| Isolation | 0 records of association B readable by a person not on B's roster, for every kind of record, in a release-blocking check run against two seeded associations and one person on both rosters | CI check, blocks release on any hit |
| Effect of disabling and of a transfer | 0 requests of an affected member served with the old rights after the decision is recorded | integration test |
| Integrity | a decided заявка or запит changes only through a new filing or a new decision | integrity check, 0 mismatches |

## 6.1 Security / privacy

- **Data classification:** Confidential — the feature decides who reads an association's protocols and keeps signed proofs of office.
- **Personal data touched:** the applicant's full name, sign-in address, position and term; the signer's name and the certificate data inside the КЕП (it contains the РНОКПП — shown to nobody, kept only inside the signed file); the керівник's name from the extract; the storage account address. Medium sensitivity; the РНОКПП is high.
  > **Amended 2026-12-28** (AC-50..AC-59): the history of changes keeps old and new values for 3 years, also of deleted documents ([privacy](../../privacy.md)).
- **Authorization impact:** a new role оператор with access to the application queue only, which may sit on the account of a член правління (that person keeps a member's access to their own association and nothing wider, AC-16b); a signed-in person sees an association's records only while on its roster, and may be on several rosters; a member of a вимкнене ОСББ is limited to reading the registry; a transfer ends the previous голова's access at the moment of approval.
- **Abuse cases:**
  - Impostor with the public name of the голова and a matching account name: no approval without the оператор's recorded check of a signed extract (AC-03); a stranger's КЕП on a real extract raises розбіжність імен, and approving over it requires a document (AC-11, AC-12); filing first does not lock the real голова out (AC-04c).
  - Forged or edited extract: the оператор's check outside Спільно fails on any change of the file and the заявка is rejected; the stored file is kept unchanged as evidence (AC-03, AC-14).
  - Probing ЄДРПОУ codes to learn who heads which association: no refusal names the голова or another applicant, and a pending заявка is not revealed (AC-04, AC-04c, AC-17); only «already connected» is revealed (brief §9).
  - Cross-association read, including by a person on two rosters: denied with the same answer as a missing record, guarded by the release-blocking isolation check (AC-04d, AC-07, §6 Isolation).
  - Ex-голова keeps the document storage under a personal account: refused when the address is a member's sign-in address (AC-28b); a personal account with another address is not detectable — the оператор sees the account on every transfer.
  - Takeover of the оператор's account: the role opens no association's records beyond the оператор's own membership (AC-16b) and decides nothing the оператор filed (AC-16c); every decision records who made it and when.
  - Old board after a disputed transfer: the other члени правління keep their entries and may change the roster (AC-19); the оператор disables the association while the dispute lasts (AC-21), and a new запит на передачу restores the голова.
- **Security review:** Required — a new sign-in path for people off the roster, a new role, a manual signature check, membership in several associations and the first real second association.

## 7. Metrics / KPIs

- **Developer actions to connect an association** — baseline: 3 (a migration and two commands) per association, target: 0 for every association connected after release, measured over the first 6 months.
- **Time from filing to the оператор's decision** — baseline: none (no flow), target: ≥ 90 % of заявки and запити decided within 5 working days, over the first 6 months.
- **Cross-association exposures** — baseline: 0 with one association, target: 0 with 2+ associations, continuously (release-blocking check + reports from members).
- **Connected associations backed by a valid signed extract** — baseline: 0 %, target: 100 % of associations connected after release. The hand-made association is outside the target while its голова is the оператор (AC-16c): it keeps «підключено вручну, без витягу» until another person heads it and files under AC-19c.

## 8. Open questions

- [ ] How many associations actually wait to join (RICE Reach)? Default now: 6 filings a year. — owner: Andrii Opryshko. **Postponed 2026-12-27** with the hosted variant ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)).
- [x] Where the operator's back office lives (inside Спільно behind the оператор role or a separate surface)? Closed 2026-11-05 by SAD ADR-0001: inside Спільно, a section shown only to the оператор. — owner: Andrii Opryshko, due: SAD
- [ ] How long rejected заявки and their extracts are kept (personal data of a person who never got access)? Default now: ≥ 5 years like all decisions. — owner: Andrii Opryshko. **Postponed 2026-12-27** with the hosted variant ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)).
- [x] Who may replace a connected document storage, and what happens to the files kept on the old account? Closed 2026-11-17 by the product owner (second re-review, R07): any член правління connects another account under the rules of AC-27 and AC-28b, but another account is refused while the association has at least one file (AC-27b, `identity.storage_has_files`); the same account connects again; files are never moved. Alternatives not taken: keep the replacement and write the consequence down, or answer with a distinct status in place of the 404. — owner: Andrii Opryshko. **Reopened and closed again by the product owner, 2026-12-27 and 2026-12-28:** another account is allowed with files and spilno moves every file (US-13, AC-27b, AC-60..AC-71, [repo ADR 0011](../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md)); during the move files are view-only, and nothing in the old account is deleted
- [x] When does the real sign-in provider's adapter (Google OIDC: ID-token verification, issuer pinning, the real `email_verified` rule, client configuration from the environment) replace the development shim? Closed 2026-12-27: the adapter exists (`services/core/internal/identity/adapters/oidc/google.go`, repo ADR 0006, [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)). — owner: Andrii Opryshko
- [ ] How does the sign-in state reach more than one API instance? Default now: the pending sign-in is sealed into a cookie under a key random per process (T99, `identity/app/signin.go`), so a restart or a second instance refuses a sign-in already in progress; the storage consent keeps one server-side entry per account in process memory. One API instance is enough for the volume of §6. — owner: Andrii Opryshko, due: before a second API instance is deployed (a shared key comes with the provider adapter above)
- [ ] Has the document storage been run against real Google? Default now: T97, T112 and T113 are proven on a fake Google through HTTP (`cmd/api/drive_consent_test.go`, `drive_wiring_test.go`); AC-26, AC-27 and AC-28b have never run against a real account. — owner: Andrii Opryshko, due: board-protocol T13 (a run with a test Google account), before rollout step 4 of §9
- [ ] What removes a file whose record failed to write? Default now: the upload is removed in the same request, best effort (T94); a removal that fails is logged with the storage id and the file stays in the association's storage. — owner: Andrii Opryshko, due: board-protocol T14 and T32 (the `remove_orphan_file` job and the nightly cleanup)
- [ ] Can the e2e suite run twice on one database? Default now: it needs a fresh database per run. T127 made the development storage's file ids unique and T133 took the AC-16c spec off the оператор's rosters, so AC-16c and AC-26 pass twice; what remains is that the specs read only the first page of the оператор's queue (20 rows, oldest first; they do not press «Показати ще»). — owner: Andrii Opryshko, due: 2026-12-08
- [ ] Does the API meet the latency targets of §6 under load? Default now: the CI load job (T107, T128) fails on throughput and error rate and only prints the three p95 values next to their limits, because a shared runner proves no production latency; the full `mise run load` is run by hand. — owner: Andrii Opryshko, due: before the release of rollout step 1 of §9 (a full `mise run load` on a host like SAD §7)
- [ ] Which findings of the [security review](./_review/security-2026-11-10.md) are still open? Default now: no High. Closed since: SEC-02 and SEC-12 (T99), SEC-04 (T57), SEC-08 (T50), SEC-13 (T112), SEC-16 (the consent state is named in the tracker's gaps); SEC-03 in part (T53: body caps and a `ReadTimeout`; still without a session check before the validator, a `WriteTimeout` and `IdleTimeout`). Open: SEC-01 (the shim logs nothing and nothing stops it in a deployment), SEC-05 (no cap on filings per account), SEC-06 (any член правління downloads the голова's signed extract: a decision for the product owner, to be written into §6.1 and SAD §8 or reversed), the rest of SEC-03; SEC-07, SEC-09 (the download name; the DER length check came with T56), SEC-10, SEC-11, SEC-14, SEC-15, SEC-17, SEC-18, SEC-19 and SEC-20. The review has not been run again after any of the three follow-ups. — owner: Andrii Opryshko, due: 2026-11-24 for SEC-01, SEC-03, SEC-05 and SEC-06; 2026-12-08 for the others (the dates of the review)
- [ ] Should every operation advertise the 413 the API answers? Default now: `BodyLimit` answers 413 on every operation of a context; the contract names `PayloadTooLarge` on the three upload operations only, so `createAssistantTurn`, `lockProtocolWithSignedCopy` (21 MB multipart) and the JSON operations (1 MB) answer it unnamed ([api-sync-report.md](./contracts/api-sync-report.md) run 6 §D). — owner: Andrii Opryshko, due: 2026-12-08
- [x] **Closed 2026-12-28:** the refusal is gone, the rule is drawn in SAD §6 Flow 15. Should SAD §6 Flow 10 draw the refusal of AC-27b (409 `identity.storage_has_files`)? Default now: it is a guard step inside the write transaction of the connection and the coverage row says so; no branch is drawn, on the standing decision for guard steps (api-sync-report run 6 §D). — owner: Andrii Opryshko, due: 2026-12-08
- [x] Which form opens and edits the association of one's own installation? Closed 2026-12-27 by the product owner: назва, ЄДРПОУ and address, nothing else (AC-31, AC-32). — owner: Andrii Opryshko. **Amended 2026-12-27** (T137): that form is unchanged; contacts, accounts, the fund and the managing company have their own two sections (AC-34, AC-36), since the tabs in «ОСББ» and «Компанія і фонд» (AC-44).
- [x] Who edits the association's data there? Closed 2026-12-27 by the product owner: every current член правління and the адміністратор (AC-32, AC-32b). — owner: Andrii Opryshko
- [x] Is a history of the association's data kept, and what of two people saving at once? Closed 2026-12-27 by the product owner: no history, the last save wins (AC-32). — owner: Andrii Opryshko. **Amended 2026-12-28:** a history of changes is kept for 3 years, the last save still wins (AC-50..AC-59, [repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md))
- [x] Who keeps the association's contacts, accounts, fund and managing company, and where? Closed 2026-12-27 by the product owner: the board and the адміністратор, in «Налаштування»; the contract is kept both as a file in the library and as a record in finance (AC-34..AC-43, [repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)). — owner: Andrii Opryshko
- [x] Is every setting on one page, and does every association have a managing company that manages its fund? Closed 2026-12-27 by the product owner: the settings are split into tabs; working with a company and the company managing the fund are two saved flags, both off until set (AC-44..AC-47, [repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)). — owner: Andrii Opryshko

## 9. Migration plan

- **New records:** заявки на підключення and запити на передачу, each with its signed extract file kept as uploaded, the оператор's check of it (signer, signing date, керівник, the extract's ЄДРПОУ and date, who checked and when), every filing and the оператор's decision with its reason and the document relied on; disable and enable records with reason; the association gets its ЄДРПОУ, address, state (підключене / вимкнене) and a link to the decision that confirmed its current голова.
- **Changed records:** a signed-in account no longer carries one association: it may have none (an applicant before approval) or several (a person on several rosters); which associations a person may open comes from the rosters. A roster entry gains a position (голова правління or член правління) and, for a голова, a link to the decision that put them there or ended their term.
- **The signed extract is kept by Спільно itself**, not in the association's document storage: at filing time no storage is connected, and the proof must survive a change of the storage account.
- **Existing records:** the one association set up by hand becomes підключене ОСББ with no заявка, no ЄДРПОУ, marked «підключено вручну, без витягу»; its address is entered by the board in the settings, its ЄДРПОУ and голова come from its голова's запит на передачу (AC-19c) — not while that голова is the оператор (AC-16c). Existing roster entries get the position член правління; nobody is marked голова until AC-19c. Its accounts keep their association as a roster-derived membership; sessions, protocols and the storage connection stay untouched.
  > **Amended 2026-12-27** ([repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)): on an installation that serves one association the адміністратор opens it in the browser (AC-31), and the board or the адміністратор enters and corrects the name, ЄДРПОУ and address in the settings (AC-32).
  > **Amended 2026-12-27** ([repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)): the requisites and the fund start empty, contracts keep no period and read as one-off; the migrations need no manual step (AC-42).
  > **Amended 2026-12-28** ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)): the history of changes starts empty, except what stored versions already know (AC-59); no manual step.
  > **Amended 2026-12-28** ([repo ADR 0011](../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md)): two new tables and one column (live `00075`, `00076`), all empty at first; no manual step.
- **Board-protocol plan:** tasks T08 and T12 are replaced by this feature; board-protocol PRD §3 and AC-19 are amended (§1 ¶4).
- **Reversibility:** rolling the release back keeps every заявка, extract and decision; new associations then go back to manual setup. Signed extracts and decisions are never deleted. Restoring «one association per account» is possible only while no account has none or several.
- **Rollout order:**
  1. Isolation guard: the release-blocking cross-association check against two seeded associations and a person on both rosters; positions on roster entries; the hand-made association's backfill. Members see no change.
  2. Sign-in for people off the roster and on several rosters, заявки на підключення and the оператор's review. New associations connect without the developer.
  3. Запити на передачу, the roster change on approval, and AC-19c for the hand-made association.
  4. Disable / enable, and the board connecting its own document storage (replaces T12). Between steps 2 and 4 the developer still connects the storage for a new association.

## 10. RBAC and state machine

### Roles and actions

| Role | File заявка / запит | See own заявка | Decide заявка / запит | Disable / enable ОСББ | Read association records | Change association records | Connect document storage |
|---|---|---|---|---|---|---|---|
| голова правління (applicant, not on that association's roster) | ✓ | own only | ✗ | ✗ | ✗ | ✗ | ✗ |
| член правління of a підключене ОСББ (incl. its голова) | ✓ (заявка for any other code; запит for their own or any other association) | own only | ✗ | ✗ | ✓ own association | ✓ own association | ✓ |
| член правління of a вимкнене ОСББ | ✓ (заявка for any other code; запит for their own or any other association) | own only | ✗ | ✗ | read only: signed protocols of the registry | ✗ | ✗ |
| оператор | ✗ by the role (files as any signed-in person) | ✗ by the role (own only, as any applicant) | ✓ except their own (AC-16c) | ✓ | ✗ by the role (AC-16b) | ✗ | ✗ |
| ревізійна комісія, співвласник | ✗ (no access in this feature) | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |

> **Amended 2026-12-27** ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)): a ревізор on the current roster reads the association's records and changes nothing; a співвласник still has no access. The installation's admin reads, manages people and connects storage even off the board.

> **Amended 2026-12-27** ([repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)): without `SPILNO_HOSTED=true` the admin also opens the association, once (AC-31), and, like a current член правління, corrects its name, code and address (AC-32); off the board the admin saves the protocol settings too ([board-protocol AC-83](../board-protocol/PRD.md)).

> **Amended 2026-12-27** ([repo ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)): there the board and the admin also keep the requisites and the fund (AC-34..AC-38), the ревізор sees them; off the board the admin links library documents to the fund but uploads none (AC-40).

> **Amended 2026-12-28** ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)): the board, the ревізор and the admin read the history of changes there (AC-57).

> **Amended 2026-12-28** ([repo ADR 0011](../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md)): a move of the storage is started, cancelled and finished by whoever may connect it, the ревізор only sees it (AC-69).

Scope is one association at a time: a person on several rosters has these rights in each association separately; a член правління's rights come from a term in force on the date of the action; a person whose term ended keeps no rights there. The оператор role and a roster membership may sit on one sign-in account: that person has the оператор's rights in the queue and a член правління's rights in their own association, and neither role widens the other.

### States

Заявка на підключення and запит на передачу (same machine):
- **Очікує** — filed with the signed extract attached, waiting for the оператор; Спільно does not check the signature at filing (AC-03).
- **Схвалена** — approved; the association is created (заявка) or the roster changed (запит). Final.
- **Відхилена** — rejected with a reason; the applicant may fix and refile it.

ОСББ:
- **Підключене** — created by an approved заявка (or by hand before onboarding); members work as usual.
- **Вимкнене** — disabled by the оператор with a reason; members read and download signed protocols only.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| — → Очікує (заявка) | голова правління | all fields valid, extract attached, code not connected, no open заявка of the same person for that code, term start not later than the filing date, term not ended; another person's pending заявка does not block | AC-01, AC-02, AC-04c |
| — → Очікує (запит) | голова правління | the association is підключене or вимкнене, extract attached, term start not later than the filing date, term not ended; the applicant may already be on its roster | AC-17, AC-02, AC-19c, AC-24b |
| Очікує → Схвалена (заявка) | оператор | not filed by the оператор, signature check recorded, extract's ЄДРПОУ equals the typed one, code not connected by then; a document named when розбіжність імен is open | AC-08, AC-03, AC-12 |
| Очікує → Схвалена (запит) | оператор | not filed by the оператор, signature check recorded, extract's ЄДРПОУ equals the association's or, for the association set up by hand that has none yet, the one typed in the запит; a document named when розбіжність імен is open; a competing запит approved earlier does not block | AC-19, AC-19b, AC-19c, AC-12 |
| Очікує → Відхилена | оператор | not filed by the оператор, a reason given | AC-14 |
| Відхилена → Очікує | голова правління (the same applicant) | refiled with the same checks as filing; the оператор checks the new extract again | AC-06 |
| — → Підключене | system, on approval of a заявка | — | AC-08 |
| Підключене → Вимкнене | оператор | a reason given | AC-21 |
| Вимкнене → Підключене | оператор | — | AC-23 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| — → Очікує with missing or wrong fields | the заявка must be complete to be checked | AC-02 |
| Очікує → Схвалена without a recorded signature check, or with an extract of another code | no proof of office | AC-03, AC-03b, AC-18b |
| — → Очікує (заявка) for a connected code | one association, one record | AC-04 |
| — → Очікує (заявка) by the same person for a code they already have pending | duplicate | AC-04b |
| — → Очікує with an applicant's term already ended | a person whose term ended does not head the association | AC-30 |
| — → Очікує (запит) for a code not connected | nothing to transfer | AC-18 |
| Очікує → Схвалена (заявка) when another заявка for the code was approved | the code is connected now | AC-04c |
| Очікує → Схвалена over розбіжність імен without a document | the оператор checks documents, does not decide elections | AC-12 |
| Очікує → Відхилена without a reason | the applicant must see why | AC-13 |
| Схвалена → any, Відхилена → Схвалена / Відхилена | a decision is final; a change is a new filing or decision | AC-15 |
| Any → any by a person who is not the оператор | only the оператор decides access | AC-16 |
| Очікує → Схвалена / Відхилена by the оператор who filed it | nobody decides their own proof of office | AC-16c |
| Підключене → Вимкнене without a reason | members must see why | AC-22 |
| Вимкнене → Вимкнене, Підключене → Підключене | no change to record | AC-24 |

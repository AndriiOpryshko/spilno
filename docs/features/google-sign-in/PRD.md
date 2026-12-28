---
status: Draft
skill: ao-prd
retrospective: true
sources: ["PR #87", "PR #92", "PR #93", "PR #100"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
ticket: ""
---

# PRD — google-sign-in

> Written after the feature shipped, from PR #87, #92, #93 and #100, their code, repo ADR 0005-0007 and the association-onboarding and board-protocol documents.

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/identity` (sign-in, sessions, storage connection).
> **Other channels:** [ADR 0005](../../adr/0005-temporary-operator-password-sign-in.md), [ADR 0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md), [ADR 0007](../../adr/0007-one-association-per-installation-by-default.md), [privacy.md](../../privacy.md), [self-hosting.md](../../self-hosting.md).

## 1. Context

A server with spilno had no usable sign-in: the provider chosen in the design was not built, and the development sign-in
lets anyone in as anyone. The board's records are legal and hold personal data, so both «nobody can enter» and «anyone
can enter» were blocking.

The first release was meant for one person, so the work went in three steps, all on main: the тимчасовий пароль of the
оператор (PR #87); sign-in through Google for that one address, whose account may also hold the files (PR #92); and
sign-in through Google for the адміністратор and everyone on the current roster (PR #100). This PRD describes the state
after the third.

Google proves who the person is; the roster says what they may see. No AI takes part. PR #93 only repaired the entry page
after sign-in (a quick return to it stayed empty). Later changes to the neighbouring text: PR #103 lets a person choose
the Drive account during the consent, PR #112 records a connection of the storage in the history of changes.

**Where the running record is:** the [association-onboarding PRD](../association-onboarding/PRD.md) stays the source of truth
for the storage connection (AC-27, AC-27b, AC-28b, AC-33) and access of people off the roster (AC-07); the decisions stay
in the repo ADRs. This document only gathers the sign-in part.

## 2. Goals

- The адміністратор, the board and the ревізор enter a real server with their Google account.
- Nobody else gets in, and nothing about them is stored.
- One person can run the installation alone, files included, without opening the rest of their Drive to spilno.

## 3. Non-goals

- Opening the association and its settings — in [self-hosted-setup](../self-hosted-setup/PRD.md).
- Password sign-in for members — ADR 0005 gives it to one person, temporarily.
- Other identity providers — none was asked for.
- Co-owners as viewers — not in the first version (ADR 0007).
- Moving files between Google accounts — refused while a file exists (parent AC-27b).

## 4. User stories

### US-01: Enter as the адміністратор through Google
**As a** адміністратор
**I want** to sign in with the Google account named at installation
**So that** I can run the installation on a real server

### US-02: Enter as the board or the ревізор
**As a** член правління or ревізор
**I want** to sign in with the address on my roster entry
**So that** I need no separate password

### US-03: Keep strangers out
**As a** голова правління
**I want** everyone who is not on the roster refused
**So that** co-owners' data stays with the board

### US-04: Enter with the тимчасовий пароль
**As a** оператор of a server without Google sign-in
**I want** to sign in with one password from the server's settings
**So that** the server is usable before Google is set up

### US-05: Run an installation that cannot be left open by mistake
**As a** адміністратор
**I want** unsafe or contradictory sign-in settings refused at start
**So that** a mistake in a file does not let anyone in

### US-06: Keep the files on my own Drive
**As a** адміністратор
**I want** to connect my own Google account as the storage
**So that** one person can run everything

### US-07: Leave
**As a** signed-in person
**I want** to sign out
**So that** the next person at this computer sees nothing of mine

## 5. Acceptance criteria

### AC-01 (US-01) — happy path
**Given** an installation with Google sign-in on and an адміністратор named in its settings
**When** they press «Увійти» and choose that Google account, in any letter case of the address
**Then** they are signed in as the адміністратор

### AC-02 (US-01) — traceability
**Given** an оператор who signed in with the тимчасовий пароль before and filed or decided something
**When** they first sign in through Google with the same address
**Then** they keep the same account, so their own заявки are still recognised as theirs (parent: association-onboarding AC-16c)

### AC-03 (US-02) — cross-context
**Given** a person whose address is on the current roster
**When** they sign in through Google
**Then** they get a сесія and see the association of that roster (parent: association-onboarding AC-04d)

### AC-03b (US-02) — legal competence (term in force)
**Given** a person whose term has ended, or whose roster entry now carries another address
**When** they sign in, or go on with a сесія opened earlier
**Then** the sign-in is refused as in AC-04, and the earlier сесія reads nothing of the association (parent: AC-07)

### AC-04 (US-03) — authorization
**Given** a verified Google account that is not допущений
**When** its owner signs in
**Then** they see «Немає доступу» with «Увійти іншим акаунтом», and no account and no сесія of theirs is stored

### AC-04b (US-03) — authorization (edge case: hosted installation)
**Given** an installation that serves many associations, with Google sign-in on
**When** a член правління who is not the оператор signs in
**Then** they are refused as in AC-04: only the оператор is допущений there

### AC-05 (US-03) — error
**Given** an answer of the provider that proves nothing: an unverified address, a forged or expired proof, or one made for another program or by another issuer
**When** the sign-in returns to spilno
**Then** it is refused with one answer for every reason, nothing is stored, and the reason goes only to the server's log, without the address

### AC-06 (US-03) — domain invariant
**Given** a sign-in started in one browser
**When** it is finished in another browser, a second time, after 10 minutes, or with the proof of another sign-in
**Then** it is refused and no сесія is opened

### AC-07 (US-04) — happy path
**Given** a server with the тимчасовий пароль set
**When** the оператор opens the sign-in, enters the login and the password and presses «Увійти»
**Then** they get an ordinary сесія with the оператор's rights

### AC-08 (US-04) — error
**Given** the same server
**When** the login or the password is wrong
**Then** both cases answer «Неправильний логін або пароль», the same way

### AC-08b (US-04) — error (edge case: password sign-in is off)
**Given** a server without the тимчасовий пароль
**When** somebody submits the password form
**Then** they read «Вхід за паролем не налаштовано на сервері» and nothing is opened

### AC-09 (US-05) — domain invariant
**Given** a сесія opened with the тимчасовий пароль
**When** the password is replaced, or another спосіб входу is turned on, and the server restarts
**Then** that сесія has ended; a restart with the same password keeps it

### AC-09b (US-05) — domain invariant (edge case: another адміністратор)
**Given** sessions opened through Google
**When** the адміністратор's address is changed and the server restarts
**Then** every one of them has ended; a restart with the same address keeps them

### AC-10 (US-05) — error
**Given** settings that turn on two способи входу, or Google sign-in without its client
**When** the program starts
**Then** it refuses to start and names the settings in conflict

### AC-10b (US-05) — error (edge case: unsafe settings)
**Given** a password outside 20-200 characters, an адміністратор's address that is not an email, or a site that is neither encrypted nor on the same machine
**When** the program starts with the password or Google sign-in on
**Then** it refuses to start, and the message never repeats the password

### AC-10c (US-05) — domain invariant (edge case: development sign-in)
**Given** the development sign-in turned on
**When** the program starts, or its settings are checked, with a site address that is missing or not on the same machine
**Then** it is refused before the database is touched

### AC-11 (US-06) — cross-context
**Given** Google sign-in on and the адміністратор on the roster
**When** they connect their own Google account as the storage
**Then** the connection is accepted (an exception to parent AC-28b)

### AC-11b (US-06) — authorization
**Given** the same installation
**When** somebody connects the account of any other person on the roster
**Then** it is refused with «Це особистий акаунт члена правління або ревізора — підключіть акаунт ОСББ» and nothing is stored (parent: AC-28b)

### AC-12 (US-06) — domain invariant
**Given** a person connecting the storage
**When** Google asks for their permission
**Then** only access to files spilno itself created is asked for, and the connection is not made when that access is not granted

### AC-13 (US-07) — happy path
**Given** a signed-in person
**When** they press «Вийти»
**Then** their сесія is deleted, the sign-in page loads anew, and the old сесія opens nothing (sign-out itself is older than this feature)

### AC-13b (US-07) — error (edge case: no сесія)
**Given** a person without a сесія, or with one that ended
**When** they open any page of the association
**Then** they are asked to sign in

## 5.1 Error catalogue

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.session_required` | authorization | the web app leads to «Увійти»; on the password form «Неправильний логін або пароль» | AC-05, AC-06, AC-08, AC-13b |
| `identity.not_current_member` | authorization | Немає доступу | AC-03b |
| `identity.storage_account_personal` | invariant | Це особистий акаунт члена правління або ревізора — підключіть акаунт ОСББ | AC-11b |

No code: AC-04 is a redirect to a page, AC-08b is «not implemented» without a code, AC-10..AC-10c are messages of a program
that did not start.

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Time to finish a started sign-in | 10 minutes | `stateTTL`, `identity/app/signin.go` |
| Life of a сесія | 30 days | `sessionTTL`, `identity/app/signin.go` |
| Length of the тимчасовий пароль | 20-200 characters | `MinPasswordLength`, `MaxPasswordLength`, `identity/adapters/oidc/password.go` |
| Wait for one call to Google during a sign-in | ≤ 15 s | `googleTimeout`, `identity/adapters/oidc/google.go` |
| Latency, throughput, availability of the sign-in | TBD | none recorded, §8 |

## 6.1 Security / privacy

- **Data classification:** confidential: it guards records with co-owners' personal data.
- **Personal data touched:** the address and the Google account identifier are stored; neither is written to a log.
- **Authorization impact:** decides who gets a сесія; rights inside an association stay with the roster on every request.
- **Abuse cases:**
  - A stranger with a Google account: «Немає доступу», nothing stored (AC-04).
  - A stolen or replayed return link: refused, it is tied to the browser that started (AC-06).
  - A leaked тимчасовий пароль: replacing it ends its sessions (AC-09). Attempts are not counted (ADR 0005).
  - The development sign-in left on a server: the program does not start (AC-10c).
  - A leaked permission for the Drive: it opens only the files spilno created (AC-12).
- **Security review:** done for PR #92: [security-2026-12-27.md](../association-onboarding/_review/security-2026-12-27.md), PASS; sign-in had no finding. PR #100 states a review without a blocker. PR #87 left it «to be run in a separate session», no result found.

## 7. Metrics / KPIs

N/A - not recorded at the time: no baseline and no target exist.

## 8. Open questions

- [ ] What does a person see when Google refuses or they cancel? Now: a technical text of the API, not a page. The cancel answer has no code, which the callback requires. Known in PR #92, still so on main. — owner: Andrii Opryshko, due: TBD
- [ ] Should the check before a deploy cover the sign-in settings? Now `api check` tests only the development shims, the document reader and the number of associations; two способи входу or an unsafe password are found only when the new version starts, after the running one was replaced (`cmd/api/open_association.go`, `runCheck`; `scripts/deploy-vps.sh`). Read in code, not reproduced. — owner: Andrii Opryshko, due: TBD
- [ ] When is the тимчасовий пароль removed? ADR 0005 says «when the OIDC adapter exists»; it exists and the password is still there. — owner: Andrii Opryshko, due: TBD
- [ ] No automated test covers AC-10 (two способи входу, Google without its client). — owner: Andrii Opryshko, due: TBD
- [ ] Sessions opened through Google survive a switch to the hosted variant for up to 30 days (deferred in PR #100). — owner: Andrii Opryshko, due: TBD
- [ ] A сесія opened with the тимчасовий пароль survives a change of the address alone: it is tied to the password. The old address then has no оператор's rights. — owner: Andrii Opryshko, due: TBD
- [ ] The amendment of association-onboarding ADR-0004 says any verified address signs in on a hosted installation. In code, ADR 0006 and the contract only the оператор does; everybody only with the development sign-in. — owner: Andrii Opryshko, due: TBD
- [ ] Parent AC-28b has neither the exception of AC-11 nor the ревізор in its text. — owner: Andrii Opryshko, due: TBD
- [ ] Real Google was tried by hand for PR #92 only; PR #100 lists it as not tried in the new mode. — owner: Andrii Opryshko, due: TBD

## 9. Migration plan

- No new stored records and no change of the schema: accounts and sessions existed before.
- One existing record changes: at the first sign-in through Google the account opened with the тимчасовий пароль is moved to Google (AC-02).
- Rollback: turning the password on again creates another account for the same person; nothing moves back.
- Order: PR #87, then #92, then #100; between them only the оператор could enter.

## 10. RBAC and state machine

### Roles and actions

| Role | Sign in through Google | Sign in with the тимчасовий пароль | Connect their own account as the storage |
|---|---|---|---|
| адміністратор | ✓ | ✓, when it is the спосіб входу | ✓, with Google sign-in on |
| член правління | ✓ | ✗ | ✗ |
| ревізор | ✓ | ✗ | ✗ |
| оператор (hosted) | ✓ | ✓, when it is the спосіб входу | ✓, with Google sign-in on |
| член правління (hosted) | ✗ | ✗ | ✗ |
| anyone else | ✗ | ✗ | ✗ |

### States

- **Без сесії** — the person sees the sign-in page.
- **Вхід розпочато** — the browser holds a sealed note for 10 minutes; the server stores nothing.
- **Сесія відкрита** — up to 30 days.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| Без сесії → Вхід розпочато | anyone | — | AC-01 |
| Вхід розпочато → Сесія відкрита | допущений | proven identity, same browser, in time | AC-01, AC-03, AC-06 |
| Без сесії → Сесія відкрита | адміністратор (оператор) | right login and password | AC-07 |
| Сесія відкрита → Без сесії | the person, or a change of settings | sign-out, new password, new address, 30 days | AC-09, AC-09b, AC-13 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| Вхід розпочато → Сесія відкрита | not допущений | AC-04, AC-04b |
| Вхід розпочато → Сесія відкрита | not proven, another browser, repeated or late | AC-05, AC-06 |
| Без сесії → Сесія відкрита | wrong login or password, or the password is off | AC-08, AC-08b |

---
status: Draft
skill: ao-architecture
retrospective: true
sources: ["PR #87", "PR #92", "PR #100"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [identity, platform]
---

# Software Architecture Document — google-sign-in

> Written after the feature shipped, from PR #87, #92 and #100, their code and the ADRs linked in §9.

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · parent [SAD](../association-onboarding/sad.md) · code `services/core/internal/identity`

## 1. Introduction and goals

Sign the адміністратор and the current roster in with Google, refuse everybody else before anything is stored, and let the
адміністратор's own account hold the files. Quality goals: (1) nobody who is not допущений gets a сесія (PRD AC-04, AC-05);
(2) unsafe settings do not start (AC-10..AC-10c); (3) the way to sign in is replaceable without touching access rules.

## 2. Constraints

- [Board-protocol ADR-0003](../board-protocol/adr/0003-sign-in-with-oidc-and-postgres-sessions.md): authorization code with PKCE, sessions in Postgres behind an HttpOnly cookie, the roster asked on every request.
- Repo ADR 0003: one contract, generated server and client. `CLAUDE.md`: no addresses or tokens in logs.
- New dependency in PR #92: `github.com/coreos/go-oidc/v3` (with `go-jose`).

## 3. Context and scope

```mermaid
flowchart LR
    person["адміністратор, правління, ревізор"] -->|HTTPS| web["web app"]
    web -->|session cookie| core["core API: identity"]
    person -->|account choice, consent| google["Google sign-in"]
    core -->|code exchange, signing keys| google
    core -->|drive.file| drive["Google Drive"]
    core --> pg[("Postgres: accounts, sessions, google_connections")]
```

In scope: the three providers, the gate, the session, the exception for the storage account. Out of scope: opening an
association and the hosted split ([self-hosted-setup](../self-hosted-setup/PRD.md)).

## 4. Solution strategy

1. **Surfaces:** `backend-service` and `web-frontend`.
2. **One port, three providers.** `ports.SignInProvider` has `oidc.Google`, `oidc.Password` and `oidc.Dev`. What only some can do is an optional interface: `PasswordVerifier`, `SessionKeyer`, `RedirectAddresser`, `AddressPicker`, `OpenProvider`.
3. **Proof and permission are separate.** The provider says who the person is; the gate (`SignInConfig.Admit`) says whether they enter. It is asked before the account is written. An `OpenProvider` without a gate admits nobody.
4. **Settings decide, start refuses.** `cmd/api/main.go` turns on one provider and stops on a conflict.
5. **Two consents, not one.** Sign-in asks for `openid email`; the storage asks for `drive.file` in its own step, also for the same account.

## 5. Building block view

| Block | Path (under `services/core/` or `apps/web/src/`) | Responsibility |
|---|---|---|
| providers | `internal/identity/adapters/oidc/{google,password,dev}.go` | prove the identity; refuse unsafe settings |
| use case | `internal/identity/app/signin.go` | sealed pending sign-in, exchange, gate, account, session |
| storage use case | `internal/identity/app/storage.go` | refuses a roster address except the allowed one (`AllowPersonal`) |
| module | `internal/identity/signin.go` | `EnableSignIn`, `AdmitOperator`, `AdmitRoster`, provider constructors |
| persistence | `internal/identity/adapters/postgres/sessions.go` | `UpsertAccount`, `MoveAccount`, sessions by token hash |
| http | `internal/identity/adapters/http/handler.go` | the operations, both cookies, `/no-access` |
| consent | `internal/platform/google/consent.go` | `drive.file` consent and the `spilno` folder |
| wiring | `cmd/api/main.go`, `internal/platform/config` | which provider, which gate (`admission`), who may hold files |
| web | `features/identity/shell/{sign-in-page,password-sign-in-page,no-access-page,sign-out-button}.tsx` | the pages |

The roster belongs to `governance`; `identity` reads it through ports wired in `main.go` (`membershipsConfig`, `rosterOf`).

## 6. Runtime view

### Flow 1 — sign in through Google (AC-01, AC-02, AC-03, AC-03b, AC-04, AC-04b, AC-05, AC-06)

```mermaid
sequenceDiagram
    actor P as person
    participant W as browser
    participant I as identity
    participant G as Google
    participant R as roster (governance)
    participant D as Postgres
    P->>W: «Увійти»
    W->>I: start sign-in
    I-->>W: redirect to Google, sealed pending cookie (state, verifier, nonce)
    W->>G: choose account
    G-->>W: back with code and state
    W->>I: complete sign-in with the cookie
    alt cookie missing, foreign, late or used
        I-->>W: refused, identity.session_required
    else
        I->>G: exchange code with the verifier
        G-->>I: ID token
        alt signature, issuer, audience, expiry, nonce or verified address fails
            I-->>W: refused, identity.session_required (reason only in the log)
        else proven
            alt address of the адміністратор
                I->>I: admitted
            else one-association installation
                I->>R: memberships of the address today
            end
            alt not admitted
                I-->>W: redirect to «Немає доступу», pending cookie cleared
            else admitted
                I->>D: move the password account, if any
                I->>D: upsert account, insert session (token hash)
                I-->>W: session cookie, redirect to the entry page
            end
        end
    end
```

### Flow 2 — sign in with the тимчасовий пароль (AC-07, AC-08, AC-08b)

```mermaid
sequenceDiagram
    actor P as оператор
    participant W as web app
    participant I as identity
    participant D as Postgres
    P->>W: «Увійти»
    W->>I: start sign-in
    I-->>W: redirect to the password form
    P->>W: login and password
    W->>I: sign in with password
    alt password sign-in is off
        I-->>W: not implemented
    else login or password wrong (both always compared)
        I-->>W: refused, identity.session_required
    else right
        I->>D: upsert account, insert session (HMAC keyed by the password)
        I-->>W: session cookie
    end
```

### Flow 3 — the адміністратор's own account as the storage (AC-11, AC-11b, AC-12)

The full flow is parent [SAD](../association-onboarding/sad.md) §6; only the difference is drawn.

```mermaid
sequenceDiagram
    actor P as адміністратор
    participant I as identity
    participant G as Google
    participant R as roster (governance)
    P->>I: connect the storage
    I-->>P: consent for drive.file only
    P->>G: allow
    P->>I: code and state
    I->>G: exchange, read the account address, find or create the folder
    alt drive.file not granted
        I-->>P: not connected
    else
        I->>R: sign-in addresses of the roster
        alt a roster address, and not the адміністратор's
            I-->>P: refused, identity.storage_account_personal
        else
            I->>I: store the connection, token encrypted
            I-->>P: connected
        end
    end
```

### Coverage: US/AC → flows

| US / AC | Flow |
|---|---|
| US-01, US-02, US-03: AC-01, AC-02, AC-03, AC-04, AC-04b, AC-05, AC-06 | 1 |
| US-02: AC-03b | 1 for the sign-in; an open сесія is stopped by the guard, `internal/identity/guard.go` |
| US-04: AC-07, AC-08, AC-08b | 2 |
| US-05: AC-09, AC-09b | no flow: another session key gives another hash, so the row is not found (§8) |
| US-05: AC-10, AC-10b, AC-10c | no flow: checks at start |
| US-06: AC-11, AC-11b, AC-12 | 3 |
| US-07: AC-13, AC-13b | no flow: one row deleted, or not found |

## 7. Deployment view

No new process. Settings of `infra/vps/.env.example`: `OPERATOR_EMAIL`, `OPERATOR_PASSWORD`, `GOOGLE_SIGN_IN`, `WEB_ORIGIN`,
four `GOOGLE_*`. The OAuth client needs two return addresses, one for the sign-in and one for the storage, and has to be
published: unpublished, the Drive permission ends after 7 days ([self-hosting.md](../../self-hosting.md) §3).
`scripts/deploy-vps.sh` refuses a malformed settings file by line number, without its values (PR #87).

## 8. Crosscutting concepts

- **Session token:** random 32 bytes in an HttpOnly, Secure, SameSite=Lax cookie; the database keeps an HMAC-SHA-256 keyed by the provider's key: the password, or the адміністратор's address for Google. The development provider has no key and stores a plain SHA-256.
- **Pending sign-in:** AES-GCM under a key random per process, in a cookie scoped to the callback path. A restart or a second API instance refuses a sign-in in progress (parent PRD §8).
- **Replay:** completed states are kept in memory until they expire, at most 1000.
- **Errors:** problem+json with the codes of PRD §5.1; a person not admitted is a redirect.
- **Logs:** the reason of a refusal, never the address, the code or Google's answer. The proxy hides the query string, which holds the code, since PR #110 (`infra/vps/Caddyfile`).
- **Transport:** Google and password sign-in need https or a site on the same machine.
- **Migrations:** none. `MoveAccount` is a query over the existing `accounts` table.

## 9. Architecture decisions

| ADR | Decision | Status |
|---|---|---|
| [repo 0005](../../adr/0005-temporary-operator-password-sign-in.md) | Temporary password sign-in for the оператор | superseded by 0006 where Google sign-in is configured |
| [repo 0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md) | One Google account signs in and holds the files | superseded in part by 0007 |
| [repo 0007](../../adr/0007-one-association-per-installation-by-default.md) | One installation serves one association; the адміністратор and the roster sign in | accepted |
| [board-protocol 0003](../board-protocol/adr/0003-sign-in-with-oidc-and-postgres-sessions.md) | OIDC with sessions in Postgres | Accepted, superseded in part |
| [board-protocol 0005](../board-protocol/adr/0005-store-files-in-association-owned-google-drive-folder.md) | Files on the association's Drive under `drive.file` | Accepted, superseded in part |
| [onboarding 0004](../association-onboarding/adr/0004-let-any-verified-person-sign-in-and-derive-memberships-from-rosters.md) | Memberships come from the rosters | accepted, amended |
| [onboarding 0008](../association-onboarding/adr/0008-let-a-board-member-connect-the-association-storage-in-the-web-app.md) | A board member connects the storage | accepted |

No new ADR was written for this document.

## 10. Quality requirements

| Quality | Scenario | How it is verified |
|---|---|---|
| Access | an unproven or not admitted person signs in | no row in `accounts` or `sessions`: `TestGoogleSignInRefusesEveryoneElse`, `TestGoogleSignInSendsAPersonNotAdmittedToNoAccess` |
| Safe settings | plain http, weak password, development sign-in off the machine | `TestPasswordSignInProviderRefusesWeakSettings`, `TestDevSignInIsRefusedOffLocalhost` |
| Resilience | Google does not answer | each call ends after 15 s (`googleTimeout`); no test found |

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation |
|---|---|---|
| A bad sign-in setting is found only after the old version was replaced | Medium | none yet, PRD §8 |
| A cancelled or refused Google sign-in shows the API's technical answer | Low | none yet, PRD §8 |
| Password attempts are not limited | Low while only a generated password is used | length of 20 (ADR 0005) |
| The тимчасовий пароль outlived its reason | Low | PRD §8 |
| The Google path is tested only against a local issuer | Medium | the owner's manual run for PR #92 |

## 12. Glossary

See [CONTEXT](./CONTEXT.md): спосіб входу, допущений, тимчасовий пароль, сесія, згода на сховище.

---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "S"
stage: "04-05"
ticket: ""
target_surfaces: [web-frontend]
contexts: [identity, governance]
retrospective: true
sources: ["PR #90", "PR #98", "PR #102"]
---

# Software Architecture Document — web-navigation

> Written after the feature shipped, from PR #90, #98, #102, their code and [the parent SAD](../association-onboarding/sad.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · reference `apps/web/src/features/identity/shell/`

## 1. Introduction and goals

The frames around the pages of the web app, the sign-out and the window «Пошук і команди». Quality goals, in order:
(1) nothing of an ended session or of a foreign association on the screen; (2) a failed read never lies and never takes the
page away; (3) every page is reachable by clicks, on a phone too.

## 2. Constraints

- React 19, TanStack Router and Query, shadcn primitives ([repo ADR 0001](../../adr/0001-stack.md)).
- Generated hooks only, no query keys by hand, `Link` for links inside the app (`features/identity/reuse.test.tsx` checks it).
- Copy lives in `src/i18n/uk.ts`.
- The association is in the path ([association-onboarding ADR-0002](../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md)), not in the session (parent AC-04d).

## 3. Context and scope

Web app only: no operation, table or setting was added. It calls existing operations: `getSession`, `signOut`,
`listMemberships`, `listProtocols`, `listDocuments`. No C4 diagram: no new actor or system.

## 4. Solution strategy

**Target surface(s):** `[web-frontend]`

1. **One frame per kind of page.** The association has the menu, the розділ налаштувань has its frame, all others the header; `hasSiteHeader` decides by the address, so an unknown address gets the header.
2. **The way back is in the address.** `?from=<association id>` is kept by the router across the area. It is used only when the person is on that roster.
3. **Sign-out is a full page load.** `location.replace('/sign-in')` drops the page and the query cache at once. It is an option of the hook, so it runs even if the button is gone (`a7287c2`).
4. **Wait for a fresh list before refusing.** A cached empty list may be older than an approval, so a redirect waits for the read in flight.
5. **Search with what exists.** Documents are searched by the server (`listDocuments?q=`), protocols among the 100 newest in the browser.

## 5. Building block view

Paths under `apps/web/src/`.

| Block | Path | Responsibility |
|---|---|---|
| Меню ОСББ | `components/app-shell.tsx` | `Sidebar`, the phone menu, `AssociationShell`; makes no requests, takes the sign-out and `onSearch` as props |
| Шапка сайту | `features/identity/shell/site-header.tsx`, rendered by `routes/__root.tsx` | links by role; none for a signed-out person |
| Sign-out | `features/identity/shell/sign-out-button.tsx` | the one button used by all three frames |
| Розділ налаштувань | `features/identity/shell/settings-shell.tsx` | way back, tabs, `BackLink`, `validateFrom` |
| Its places | `routes/applications.tsx`, `routes/operator.tsx`, `routes/o.$associationId.tsx` | render the frame; keep their access checks |
| Entry page | `routes/index.tsx` | waits for fresh memberships |
| «Пошук і команди» | `features/governance/command-search.tsx` | shortcut, window, results |

`governance` owns the search because it finds protocols and documents; the association route mounts it outside the settings.

## 6. Runtime view

**Flow 1: from an association to the settings area and back — covers AC-03, AC-08, AC-09, AC-10**

```mermaid
sequenceDiagram
    actor M as член правління
    participant S as меню ОСББ
    participant F as settings frame
    participant C as core API
    M->>S: «Налаштування»
    S->>F: settings of this association
    F->>C: read the person's associations
    C-->>F: associations, or a failure
    Note over F: a failure only removes links
    F-->>M: tabs by role, «До протоколів»
    M->>F: «Мої заявки»
    Note over F: the address keeps from = this association
    alt the person is on the roster of from
        F-->>M: «До протоколів» of that association
    else absent, foreign or nonsense
        F-->>M: «Головна», no association named
    end
```

**Flow 2: sign-out — covers AC-05, AC-06**

```mermaid
sequenceDiagram
    actor M as член правління
    participant B as sign-out button
    participant C as core API
    M->>B: «Вийти»
    B->>C: close the session
    alt ended, or it had already ended
        C-->>B: done, or identity.session_required
        B-->>M: sign-in page loaded anew
    else any other failure
        C-->>B: failure
        B-->>M: same page, «Не вдалося виконати запит»
    end
```

**Flow 3: a newly approved person — covers AC-07**

```mermaid
sequenceDiagram
    actor M as applicant
    participant R as entry page or association route
    participant C as core API
    M->>R: «Головна», or the link of the approved заявка
    Note over R: the remembered list of associations is empty
    R->>C: read the associations again
    alt the association is there
        C-->>R: list with it
        R-->>M: the association opens
    else still none
        C-->>R: empty list
        R-->>M: from «Головна» the заявки, from the link «Немає доступу»
    else the read fails
        C-->>R: failure
        R-->>M: from «Головна» an alert with try again, from the link «Немає доступу» (PRD §8)
    end
```

**Flow 4: «Пошук і команди» — covers AC-12, AC-13, AC-14, AC-15**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as search window
    participant C as core API
    M->>W: button or shortcut
    W->>C: the 100 newest protocols
    M->>W: types
    Note over W: 300 ms after the last key
    W->>C: documents with this text
    alt both answered
        C-->>W: protocols and documents
        W-->>M: pages, protocols, documents, or «Нічого не знайдено»
    else one failed
        C-->>W: failure
        W-->>M: what was found, «Не вдалося знайти все», try again
    end
```

### Coverage: US/AC → flows

| US / AC | Flow |
|---|---|
| US-01: AC-01, AC-02 | no flow: links by role in `site-header.tsx` |
| US-01: AC-03 | 1 |
| US-02: AC-04 | no flow: the same links in the phone menu |
| US-03: AC-05, AC-06 | 2 |
| US-01: AC-07 | 3 |
| US-04: AC-08, AC-09, AC-10 | 1 |
| US-04: AC-11 | no flow: state of one form, `filing-form.tsx` |
| US-05: AC-12, AC-13, AC-14, AC-15 | 4 |

## 7. Deployment view

N/A - part of the web app's bundle.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | 401 → sign-in; the two access codes → «Немає доступу»; anything else → an alert with «Спробувати ще раз» | `shell/request-fallback.tsx`, `shell/entry.ts` |
| Authorization | links by session and roster; the server decides | `internal/identity/guard.go` |
| Accessibility | named `nav` regions, `aria-current`, `aria-expanded`, `role="status"` for the outcome of a search | the components of §5 |
| Keyboard | the shortcut goes by the key's place (`KeyK`), so it works on a Ukrainian layout | `command-search.tsx` |
| i18n | `uk.shell`, `uk.nav`, `uk.search` | `src/i18n/uk.ts` |

## 9. Architecture decisions

No ADR of its own. Existing decisions it stands on:

| Decision | Status |
|---|---|
| [association-onboarding ADR-0001](../association-onboarding/adr/0001-serve-the-operator-back-office-as-an-operator-only-section-of-the-web-app.md): the оператор's section is part of the web app | accepted |
| [association-onboarding ADR-0002](../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md): the association is in the path | accepted |
| [association-onboarding ADR-0009](../association-onboarding/adr/0009-treat-the-operator-role-and-a-roster-membership-as-independent-grants-on-one-account.md): оператор and membership are independent | accepted |
| [board-protocol ADR-0003](../board-protocol/adr/0003-sign-in-with-oidc-and-postgres-sessions.md): sessions on the server, so sign-out is a request | accepted |
| [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md): one association per installation, later than this feature | accepted |

Decisions made in the PRs and not raised to an ADR: §4, items 1–5.

## 10. Quality requirements

| Quality | Scenario | Verified by |
|---|---|---|
| Nothing left behind | sign-out with the button gone before the answer | `site-header.test.tsx` «still leaves when the button is gone before the answer» |
| No foreign association | `from` names one the person is not in | `settings-shell.test.tsx` «leads home when `from` is %s» |
| Typed text survives | the session arrives after typing began | `settings-shell.test.tsx` «does not remount it when the session arrives: what was typed stays» |
| Honest search | a read fails | `command-search.test.tsx` «says when nothing matches, and when the search failed instead of «nothing»» |

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| Protocols beyond the 100 newest are not found, and the window does not say so | Low | ask the server: since PR #110 `listProtocols` filters by `subject`, which the comment in `command-search.tsx` does not know yet | Andrii Opryshko |
| The query cache stays when a session ends by itself (PR #90) | Medium | open question, PRD §8 | Andrii Opryshko |
| `/code-review` and `/security-review` were not run on PR #102 | Low | run them, or accept it knowingly | Andrii Opryshko |
| The deferred findings of PR #98 | Low | PRD §8 | Andrii Opryshko |

## 12. Glossary

See [CONTEXT](./CONTEXT.md).

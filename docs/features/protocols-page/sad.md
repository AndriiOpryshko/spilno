---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "S"
stage: "04-05"
ticket: ""
target_surfaces: [backend-service, web-frontend]
contexts: [governance]
retrospective: true
sources: ["PR #110", "task-lead log protocols-page", "docs/features/board-protocol/sad.md", "docs/features/board-protocol/data-model.md"]
---

# Software Architecture Document — protocols-page

> Written after the feature shipped, from PR #110, its code, the task-lead log and [board-protocol sad](../board-protocol/sad.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · reference context `services/core/internal/governance`

## 1. Introduction and goals

**Intent.** One page where the board finds a protocol in any state and the ревізор finds a signed decision.

**Top-3 quality goals:** signed values decide for signed protocols; isolation between associations; search text stays private.

| Role | Interest | Sign-off? |
|---|---|---|
| член правління | finds and continues a protocol | No |
| ревізор | finds signed decisions | No |

## 2. Constraints

- Stack and versions: repo [ADR 0001](../../adr/0001-stack.md). Context boundary: [ADR 0002](../../adr/0002-bounded-contexts.md). Contract first: [ADR 0003](../../adr/0003-spec-first-codegen.md). Queries through sqlc: [ADR 0004](../../adr/0004-migrations-and-queries.md).
- No personal data or typed text in logs, spans and metrics (`CLAUDE.md`).
- Numbering rules belonged to PR #109, worked on at the same time, and were not touched (task-lead log, user-review.md).

## 3. Context and scope

The page reads the association's own protocols through the core API. No external system takes part in a search. C4 L1 adds nothing to the [parent's diagram](../board-protocol/sad.md).

| Actor | Type | Interaction |
|---|---|---|
| член правління | Person | lists, searches, starts a protocol |
| ревізор, admin off the board | Person | list and search |

## 4. Solution strategy

**Target surface(s):** `[backend-service, web-frontend]`

1. **Extend `listProtocols`, add no operation.** It takes the filters of `searchRegistry` except the exact sum, with one validation for both (`validateFilter` in `app/registry.go`).
2. **Two sources of truth in one query.** A `CASE` on the state, not on having a number, matches a signed protocol by `registry_entries`, any other by the meeting, the latest item name and the current cards ([ADR-0007](../board-protocol/adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md) freezes the signed values).
3. **Cards are matched first, in a query of their own.** `MatchDocumentsByCard` walks each linked document to its newest version and gives the ids to `ListProtocols`. Inside the list its recursive CTE made Postgres JIT-compile the whole list, 500–700 ms ([parent data-model](../board-protocol/data-model.md)).
4. **The search lives in the page component.** `ProtocolsScreen` holds the typed and the applied values, so they survive a switch of tabs; only the tab is in the address.
5. **Hiding a withdrawn number is a matter of the answer.** `shownNumber` in the HTTP adapter returns null; storage is untouched.

## 5. Building block view

| Context | New? | Owns | Provides to others via module.go | Uses from others |
|---|---|---|---|---|
| governance | existing | protocols, registry entries, documents and cards | nothing new | the access guard of identity |

| Block | Where |
|---|---|
| Queries | `services/core/internal/governance/adapters/postgres/queries/protocols.sql` (`ListProtocols`, `MatchDocumentsByCard`), `registry.sql` (`SearchRegistryDecisions`) |
| Use cases | `app/drafts.go` (`DraftService.List`), `app/registry.go` (`RegistryService.Search`) |
| HTTP | `adapters/http/protocols.go`, `adapters/http/registry.go` |
| Page and tabs | `apps/web/src/features/governance/protocols/protocols-screen.tsx`, `registry/registry-screen.tsx` |
| Search form | `registry/registry-filters.tsx`, `registry/filters.ts` |
| Check of the date | `protocols/new-protocol-dialog.tsx` |
| Routes | `apps/web/src/routes/o.$associationId.protocols.index.tsx`, `o.$associationId.registry.index.tsx` (redirect) |
| Proxy log | `infra/vps/Caddyfile` |

C4 L2 is the [parent's](../board-protocol/sad.md): no container was added.

## 6. Runtime view

**Flow 1: search on «Усі» — covers AC-03, AC-04, AC-05, AC-11, AC-12**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    participant D as db
    M->>W: Fills the form, presses «Знайти»
    W->>G: List protocols with the filters and the status
    G->>G: Validate the filters
    opt Counterparty or sum given
        G->>D: Documents whose newest version has a fitting latest card
        D-->>G: Document ids
    end
    G->>D: Page of protocols, signed by registry entries, others by item and document ids
    D-->>G: Rows, newest created first
    G-->>W: Protocols, no number for a withdrawn one, next cursor
    W-->>M: List, or «Нічого не знайдено» with the filters kept
```

**Flow 2: a refused search — covers AC-07, AC-10**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    M->>W: Sum from 300 to 10, presses «Знайти»
    W->>G: Search from either tab
    G-->>W: governance.search_invalid naming every broken filter, without the typed text
    W-->>M: «Пошук не виконано», fields marked, values kept
```

**Flow 3: the date of a new protocol — covers AC-06**

```mermaid
sequenceDiagram
    actor M as член правління
    participant W as web
    participant G as governance
    M->>W: «Новий протокол», picks a date
    W->>G: List protocols of that date, without the page filters
    alt An open protocol has the date
        G-->>W: The protocol
        W-->>M: Warning with a link, creating is allowed
    else The check fails
        G-->>W: Error
        W-->>M: Says so, offers a retry, creating is allowed
    end
```

### Coverage: AC -> flow

| AC | Flow | Note |
|---|---|---|
| AC-01, AC-02 | — | menu, tabs and addresses, web only |
| AC-03, AC-04, AC-11 | Flow 1 | |
| AC-05 | Flow 1 | on «Підписані рішення» `searchRegistry` reads the registry entries alone |
| AC-06 | Flow 3 | |
| AC-07 | Flow 2 | |
| AC-08, AC-09 | — | the identity guard answers before governance; [parent Flow 7 and 13](../board-protocol/sad.md) |
| AC-10 | Flow 2 | the proxy log is configuration |
| AC-12 | Flow 1 | the number is dropped in the answer |

## 7. Deployment view

<!-- N/A: reuses the core deployment unit -->

The only change is the log filter in `infra/vps/Caddyfile`: it cuts the query string and `Referer` from the proxy's log.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json with the codes of PRD §5.1 | `internal/platform/httpapi` |
| Authorization | the association guard; of the two searches a вимкнене ОСББ keeps only `searchRegistry` | [association-onboarding ADR-0007](../association-onboarding/adr/0007-enforce-a-disabled-association-as-read-only-in-the-identity-middleware.md) |
| Isolation | `association_id` in every query, RLS behind it | [ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) |
| Text | "contains", case-insensitive, NFC on both sides; `%` and `_` are literal | `protocols.sql`, `registry.sql` |
| Dates | the Europe/Kyiv day of the meeting | `kyivStartOf` in `adapters/postgres/protocols.go` |
| Money | integer kopiyky on the wire, hryvnias in the form | `registry/filters.ts` |
| Pagination | keyset over `(created_at, id)`; the реєстр over `(meeting_date, id)` | the queries |
| Migrations | none; the indexes are the parent's, so there is no `data-model.md` here | [parent data-model](../board-protocol/data-model.md) |

## 9. Architecture decisions

No ADR was written for this feature: the parent sad says the decision is easy to reverse. It relies on these:

| # | Decision | Status | Effect here |
|---|---|---|---|
| [board-protocol 0007](../board-protocol/adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md) | Signed protocols are immutable snapshots | amended 2026-12-28 by PR #110 | no withdrawn row in the реєстр |
| [board-protocol 0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) | Explicit association filters | Accepted, superseded in part by association-onboarding 0003 | every query of the search is filtered |
| [board-protocol 0017](../board-protocol/adr/0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md) | The protocol number | amended 2026-12-28 by PR #110 | no gap rows, no number shown for a withdrawn protocol |
| [association-onboarding 0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md) | Row-level security | accepted | second line of isolation |
| [association-onboarding 0007](../association-onboarding/adr/0007-enforce-a-disabled-association-as-read-only-in-the-identity-middleware.md) | A disabled association is read-only | accepted | «Усі» refused, the реєстр readable |

## 10. Quality requirements

**QG-1. Signed values decide**
- **When:** a card changes after signing
- **Then:** the protocol is found by the signed values only
- **How verify:** `TestSearchProtocolsBySignedValues`

**QG-2. Isolation**
- **When:** two associations hold matching protocols
- **Then:** none of the other's is returned
- **How verify:** `TestSearchProtocolsIsolatesAssociations`

**QG-3. Privacy of the search text**
- **When:** a search runs or is refused
- **Then:** its text is in no log and no span
- **How verify:** `TestSearchTextStaysOutOfSpans`, `TestSearchProtocolsPagesAndRefusals`; the proxy by hand

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| A search takes up to 450 ms on 3000 protocols, over the parent's 200 ms for the registry search | Low | far beyond real size (15–20 protocols a year) | Andrii Opryshko |
| Signed and withdrawn protocols exist only in fixtures until T29 and T30 | Medium | PRD §8 | Andrii Opryshko |
| `idx_protocol_snapshots_association_kind_number` serves no registry read | Low | kept: no migration in this feature | Andrii Opryshko |
| ⌘K searches the 100 newest protocols only | Low | marked `shortcut:` in `command-search.tsx` | Andrii Opryshko |

## 12. Glossary

Domain terms: [CONTEXT](./CONTEXT.md).

| Term | Meaning |
|---|---|
| NFC | the composed Unicode form; both sides of a text comparison are brought to it |
| Keyset | paging by the last row seen instead of an offset |

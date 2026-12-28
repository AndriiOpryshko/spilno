---
status: Draft
skill: ao-architecture
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "XS"
stage: "04-05"
ticket: "#70"
target_surfaces: [backend-service]
contexts: [finance]
retrospective: true
sources: ["PR #71", "PR #75", "issue #70"]
---

# Software Architecture Document — contracts-missing-uah

> Written after the feature shipped, from PR #71, its code and [the parent SAD](../contract-uah-equivalent/sad.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/) · reference context `services/core/internal/finance`

## 1. Introduction and goals

`listContracts` takes an optional `uah_equivalent=missing`. Quality goals, in order: (1) no contract of another
association; (2) an unknown value never widens the answer; (3) paging stays exact.

## 2. Constraints

- One OpenAPI contract, generated server and client ([repo ADR 0003](../../adr/0003-spec-first-codegen.md)).
- SQL through sqlc ([repo ADR 0004](../../adr/0004-migrations-and-queries.md)); no migration (issue #70).
- Scoped reads go through `db.InAssociation` (CLAUDE.md).

## 3. Context and scope

The [parent's context diagram](../contract-uah-equivalent/sad.md) holds. The filter never asks the rate source.

## 4. Solution strategy

**Target surface(s):** `[backend-service]`

1. **A parameter on the existing operation**, not a new one: same page, same cursor.
2. **The filter is a value of the port** (`ports.ContractFilter`), whose zero value lists everything, so existing callers do not change.
3. **Refuse twice.** The request validator refuses an unknown value; the handler does too, because a miss there would answer the full list (review finding, `fb25840`).

## 5. Building block view

| Block | Path in `services/core` | Change |
|---|---|---|
| contract | `api/openapi.yaml` | enum parameter `uah_equivalent: [missing]` |
| http | `internal/finance/adapters/http/handler.go` | `ListContracts` maps it; `queryProblem` builds the 422 for it and for the cursor |
| app | `internal/finance/app/contracts.go` | `List` hands the filter to the repository on every page |
| port | `internal/finance/ports/ports.go` | `ContractFilter{MissingUAHEquivalent}` |
| postgres | `internal/finance/adapters/postgres/queries/finance.sql` | `ListContracts` keeps rows with `uah_amount_kopiyky IS NULL AND currency <> 'UAH'` |

`finance` still owns `contracts`; no other context is touched.

## 6. Runtime view

**Flow 1: read the filtered list — covers AC-01, AC-02, AC-03, AC-04**

```mermaid
sequenceDiagram
    actor M as член правління
    participant G as identity guard
    participant H as finance http
    participant A as ContractService
    participant D as db
    M->>G: list contracts, missing only
    G->>D: open the association scope, check the roster
    alt not on the roster
        G-->>M: refused, identity.not_current_member
    else current member
        G->>H: list contracts
        H->>A: List(filter, limit, cursor)
        A->>D: one page plus one row, newest first
        D-->>A: contracts of this association only
        A-->>H: page and next cursor
        H-->>M: page
    end
```

**Flow 2: an unknown filter value — covers AC-05**

```mermaid
sequenceDiagram
    actor M as член правління
    participant G as identity guard
    participant V as request validator
    participant H as finance http
    M->>G: list contracts, unknown filter value
    G->>V: the person is a current member
    V-->>M: refused, names uah_equivalent
    Note over V,H: if a value ever passes the validator, the handler refuses it the same way before any read
```

### Coverage: US/AC → flows

| US / AC | Flow |
|---|---|
| US-01: AC-01, AC-02, AC-03 | 1 |
| US-02: AC-04 | 1 |
| US-01: AC-05 | 2 |

## 7. Deployment view

N/A - reuses the core deployment unit.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where defined |
|---|---|---|
| Errors | problem+json; the 422 names `/query/uah_equivalent` and does not repeat the value | `handler.go` `queryProblem` |
| Authorization | the shared guard, before the validator and the handler | `internal/identity/guard.go` |
| Paging | keyset over `(created_at, id)`; the cursor does not hold the filter, the caller repeats it | `queries/finance.sql`, `app/contracts.go` |
| Logging | nothing added | - |

## 9. Architecture decisions

No ADR of its own. Existing decisions it stands on:

| Decision | Status |
|---|---|
| [contract-uah-equivalent ADR-0002](../contract-uah-equivalent/adr/0002-store-the-hryvnia-equivalent-on-the-contract-and-never-recompute-it.md): the equivalent is stored, so a missing one is a plain read | accepted |
| [association-onboarding ADR-0002](../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md): the association comes from the path | accepted |
| [association-onboarding ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md): isolation by row-level security | accepted |

## 10. Quality requirements

| Quality | Scenario | Verified by |
|---|---|---|
| Isolation | a read with no association filter, inside A's scope | `TestListContractsMissingUahEquivalentIsScopedToTheAssociation` sees only A's row |
| Fail closed | an unknown value that passes the validator | `TestListContractsRefusesUnknownUahEquivalentWithoutTheValidator` |
| Exact paging | walks with several page sizes | `TestListContractsMissingUahEquivalentPages` |

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| No index for the filter: the read may pass many contracts that have an equivalent | Low | a partial index, one `CREATE INDEX CONCURRENTLY` file, when an association holds many | Andrii Opryshko |
| The contract omits 401, and the handler's 422 has no code (PRD §8) | Low | open question | Andrii Opryshko |

## 12. Glossary

See [CONTEXT](./CONTEXT.md).

---
status: Draft
skill: ao-prd
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "XS"
stage: "03"
depth: "easy"
ticket: "#70"
retrospective: true
sources: ["PR #71", "PR #75", "issue #70"]
---

# PRD — contracts-missing-uah

> Written after the feature shipped, from PR #71, issue #70, their code and [contract-uah-equivalent](../contract-uah-equivalent/PRD.md).

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/finance`
> **Other channels:** [review report](./review-report.md), [security review](./_review/security-2026-12-01.md)

## 1. Context

A contract in euros or dollars is saved even when the офіційний курс could not be read, and then has no гривневий
еквівалент until someone asks for it (parent AC-04, AC-05). Nothing listed those contracts, so the головуючий had to
page through all of them.

The feature adds one optional filter to the list of contracts. Nothing is computed and no AI takes part.

Traceability: the acceptance criteria below **are** AC-1…AC-5 of issue #70, written before the code and renumbered
AC-01…AC-05, in the wording of this template. The full record of the review is the [review report](./review-report.md); it
says «No PRD», which was true until this file. The equivalent itself is specified in the
[parent PRD](../contract-uah-equivalent/PRD.md).

## 2. Goals

- The head of a meeting sees at once which contracts still need their hryvnia equivalent.
- The list of contracts stays as it was for everyone who does not use the filter.

## 3. Non-goals

- Asking for the equivalents automatically — the parent parked a retry job.
- A screen — contracts have none; the filter is in the API and its generated client only.
- An index for the filter — deferred in PR #71 until an association holds many contracts.
- Any other filter value — the issue asks for one.

## 4. User stories

Two stories: more would be invented for a feature of this size.

### US-01: List contracts that still wait

**As a** головуючий
**I want** only the contracts in EUR or USD that have no гривневий еквівалент yet
**So that** I can ask for each one without paging through every contract

### US-02: Keep associations apart

**As a** член правління
**I want** the filtered list to hold only my association's contracts
**So that** nobody outside the board learns of them

## 5. Acceptance criteria

### AC-01 (US-01) — happy path

**Given** an association with a contract in UAH, a contract in EUR with an equivalent and a contract in USD without one
**When** a current член правління asks for the contracts without an equivalent
**Then** the page holds only the USD contract; a UAH contract never counts as missing

### AC-02 (US-01) — domain invariant (no filter, no change)

**Given** the same association
**When** the list is read without the filter
**Then** it holds all contracts, newest first, as before

### AC-03 (US-01) — domain invariant (paging)

**Given** more contracts without an equivalent than fit on one page
**When** the filtered list is read page by page
**Then** the pages stay newest first, no contract is repeated or skipped, and the last page says there is no next one

### AC-04 (US-02) — authorization and cross-context

**Given** contracts without an equivalent in two associations, and a person on the roster of the first only
**When** they read the filtered list of the first, then of the second
**Then** the first holds only its own contracts; the second is refused before anything is read

### AC-05 (US-01) — error

**Given** a current член правління
**When** they send any other value of the filter, an empty one included
**Then** the system refuses and names the filter; it never answers with the full list

Traceability and legal competence: N/A - a filter over stored values; it shows no new value and decides nothing.

### Test coverage (inline test plan, size XS)

Paths under `services/core/internal/finance/`.

| AC | Test |
|---|---|
| AC-01, AC-02 | `list_missing_uah_test.go` `TestListContractsMissingUahEquivalent`; `adapters/postgres/contracts_list_test.go` `TestContractsListMissingUAHEquivalent` |
| AC-03 | `list_missing_uah_test.go` `TestListContractsMissingUahEquivalentPages`; `adapters/postgres/contracts_list_test.go` `TestContractsListMissingUAHEquivalentPages`; `app/contracts_test.go` `TestListPassesTheFilterToTheRepository` |
| AC-04 | `list_missing_uah_isolation_test.go` `TestListContractsMissingUahEquivalentIsScopedToTheAssociation` |
| AC-05 | `module_test.go` `TestListContractsRejectsUnknownUahEquivalentFilter`; `adapters/http/handler_test.go` `TestListContractsRefusesUnknownUahEquivalentWithoutTheValidator` |

Gaps: no test uses the filter in a вимкнене ОСББ; the shared guard answers before the handler, and the tests of the guard
cover it for other operations. No end-to-end test: there is no screen.

## 5.1 Error catalogue

No new code. A refused filter value (AC-05) carries no code, only the name of the parameter: see §8.

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `identity.not_current_member` | authorization | Доступ мають лише чинні члени правління | AC-04 |
| `identity.association_disabled` | authorization | Доступ призупинено: <причина> | AC-04 (shared guard) |

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Page size | 1–100, default 20 | `limit` of `listContracts` in `services/core/api/openapi.yaml` |
| Latency | TBD: no number was set | - |

## 6.1 Security / privacy

- **Data classification:** internal; names of counterparties and sums of contracts, as in the list before.
- **Personal data touched:** nothing new.
- **Authorization impact:** none; whoever may read the list may filter it.
- **Abuse cases:**
  - reading another association's contracts: refused, and hidden by the database policy as well (AC-04);
  - a mistyped filter: refused, not widened to the full list (AC-05).
- **Security review:** done after the merge, PASS: [security-2026-12-01](./_review/security-2026-12-01.md).

## 7. Metrics / KPIs

N/A - not recorded at the time.

## 8. Open questions

- [ ] `listContracts` does not list the `401 identity.session_required` answer in the contract, while the guard gives it and `resolveContractUahEquivalent` lists it. Older than this feature. Default now: unchanged. — owner: Andrii Opryshko, due: TBD
- [ ] The `422` that the finance handler itself builds for the filter and the cursor carries no `code`, while [`.claude/rules/openapi.md`](../../../.claude/rules/openapi.md) says a `422` produced by a context carries one. Default now: unchanged. — owner: Andrii Opryshko, due: TBD
- [ ] Nothing in `apps/web/src` uses the filter outside the generated client. Where should the головуючий see these contracts? Default now: API only. — owner: Andrii Opryshko, due: TBD
- [ ] A partial index for the filter? Default now: none. — owner: Andrii Opryshko, due: when an association holds many contracts

## 9. Migration plan

N/A - the filter reads what the parent feature already stores.

## 10. RBAC and state machine

### Roles and actions

| Role | Read the list, with or without the filter |
|---|---|
| член правління, головуючий included | ✓ |
| ревізор on the roster (since PR #100) | read only |
| адміністратор of an installation for one association (since PR #100) | read only |
| anyone else | ✗ |

### States

The filter has no state. A contract stops being missing when its equivalent is stored (parent AC-05); there is no way back.

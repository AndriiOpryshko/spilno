---
status: Draft
skill: ao-architecture
retrospective: true
sources: ["PR #106", "PR #107", "docs/adr/0009", "association-onboarding sad.md §6 Flow 13", "task-lead logs association-requisites, required-marks"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "04-05"
ticket: "association-onboarding T137, T139"
target_surfaces: [backend-service, web-frontend]
contexts: [identity, finance, governance]
---

# Software Architecture Document — association-requisites

> Written after the feature shipped, from PR #106 and #107, their code and [ADR 0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md), [association-onboarding SAD](../association-onboarding/sad.md).

> **Inputs:** [PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · repo ADRs [`docs/adr/`](../../adr/)

## 1. Introduction and goals

**Intent.** An association that serves itself keeps its contacts, accounts, fund, managing company and agreement in the settings, so that decisions and protocols have one place to take them from (PRD §1).

**Top-3 quality goals** (§10): one fact stored once; isolation of associations; a linked document cannot disappear.

| Role | Interest | Sign-off? |
|---|---|---|
| член правління, адміністратор | enter and correct the values | not recorded |
| ревізор | read them | No |

## 2. Constraints

- Go modular monolith, Postgres with goose and sqlc, React with a generated client: [ADR 0001](../../adr/0001-stack.md)..[0004](../../adr/0004-migrations-and-queries.md).
- One installation serves one association by default: [ADR 0007](../../adr/0007-one-association-per-installation-by-default.md). The admin configures it in the browser: [ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md).
- A context imports another only through `module.go`; no foreign keys across contexts.
- Money is an integer in minor units with a currency; personal data is never logged.
- PR #105 added migrations at the same time; goose runs in order, so the PR merged second renumbers its own (PR #106).
- Regulatory: phone, mail, account and ЄДРПОУ are named in [docs/privacy.md](../../privacy.md).

## 3. Context and scope

No new external system. The persons and their rights are in PRD §10. The feature talks to Postgres and, for the picker, to the existing document library.

<!-- C4 L1 left out: it would repeat the diagram of association-onboarding SAD §3 with nothing new. -->

## 4. Solution strategy

**Target surfaces:** `[backend-service, web-frontend]`

1. **Data stays with its owner.** identity owns the requisites, finance the fund, governance the files (ADR 0009).
2. **The fee is one contract.** `association_funds` keeps only `contract_id`; the amount and the date live in `contracts` with `amount_period = month`.
3. **Shape is stated, not guessed.** Two stored flags; the domain refuses a value they rule out.
4. **Contexts ask each other through functions** wired in `cmd/api`, in both directions; neither package imports the other.
5. **A record is read and replaced as a whole.** One web form component holds only what the person changed, so every other field follows the latest read.

## 5. Building block view

| Context | New? | Owns | Provides through `module.go` | Uses from others |
|---|---|---|---|---|
| identity | existing | `association_requisites`; the guard's decision who may | the guard, `AssociationRequisites` (added for the PDF by #109) | governance: current member |
| finance | existing | `association_funds`, `contracts.amount_period` | `LinksDocument` | governance: `HoldDocument` |
| governance | existing | the document library | `HoldDocument`, `WithDocumentLinks` | finance: `LinksDocument` |

```mermaid
C4Container
    title association-requisites — containers
    Person(p, "член правління / адміністратор / ревізор")
    System_Boundary(s, "spilno") {
        Container(web, "Web", "React", "settings tabs, fund and requisites forms")
        Container_Boundary(core, "Core API") {
            Container(idn, "identity", "Go", "guard, requisites")
            Container(fin, "finance", "Go", "fund, contract of the fee")
            Container(gov, "governance", "Go", "document library")
        }
        ContainerDb(db, "Database", "Postgres", "association_requisites, association_funds, contracts, case_documents")
    }
    Rel(p, web, "uses")
    Rel(web, idn, "requisites")
    Rel(web, fin, "fund")
    Rel(web, gov, "picks a document")
    Rel(fin, gov, "hold a document", "function wired in cmd/api")
    Rel(gov, fin, "is it linked", "function wired in cmd/api")
    Rel(idn, db, "own tables", "SQL")
    Rel(fin, db, "own tables", "SQL")
    Rel(gov, db, "own tables", "SQL")
```

Main files: `services/core/internal/finance/{domain/fund.go,app/funds.go,adapters/postgres/funds.go,adapters/http/fund.go}`; `services/core/internal/identity/{domain/requisites.go,adapters/http/requisites.go,adapters/postgres/requisites.go,guard.go}`; `services/core/cmd/api/main.go` (`financeOf`). Web: `apps/web/src/features/finance/{fund-form,document-field}.tsx`, `features/identity/association/{requisites-form,record-form}.tsx`, `routes/o.$associationId.settings.tsx`, `components/ui/{tabs,label}.tsx`.

## 6. Runtime view

**Flow 1: saving the fund — covers AC-04, AC-05, AC-07, AC-09.** The same flow with the picker of the parent is [association-onboarding Flow 13](../association-onboarding/sad.md).

```mermaid
sequenceDiagram
    actor B as член правління / адміністратор
    participant W as web
    participant I as identity guard
    participant F as finance
    participant G as governance
    participant D as db
    B->>W: fill «Компанія і фонд»
    opt a flag switched off over values
        W-->>B: name what will be cleared, ask
    end
    W->>I: save the fund with both flags
    I->>D: open the association's transaction, read the roster entry
    I->>F: allowed
    F->>F: normalise, collect every broken field
    loop each document, in ascending id order
        F->>G: hold the document
        G->>D: lock the version until commit
    end
    F->>D: create the fund row if missing, lock it
    alt fee given
        F->>D: create the monthly contract, or update the linked one
    end
    F->>D: save the fund with its links
    opt fee cleared
        F->>D: delete the contract
    end
    F-->>W: the fund as saved
```

Since #112 the same transaction also writes the change to the [history](../change-history/PRD.md).

**Flow 2: a refused save — covers AC-02, AC-06, AC-08, AC-11, AC-12**

```mermaid
sequenceDiagram
    actor P as person
    participant W as web
    participant I as identity guard
    participant F as finance or identity
    participant D as db
    P->>W: save
    W->>I: save request
    alt many associations served
        I-->>W: not available here
    else no session, not on the roster, ревізор, or вимкнене ОСББ
        I-->>W: refused, nothing read
    else allowed
        I->>F: values
        F->>F: collect every broken or ruled-out field
        F-->>I: refused with the fields, no value repeated
        I->>D: roll the transaction back
        I-->>W: the fields
        W-->>P: a text at each field, typed values kept
    end
```

**Flow 3: deleting a linked document — covers AC-10**

```mermaid
sequenceDiagram
    actor M as член правління
    participant G as governance
    participant F as finance
    participant D as db
    M->>G: delete or split a document, or delete its справа
    G->>D: lock the versions in ascending id order
    Note over G,D: waits for a fund save that holds one of them
    G->>F: does the fund link any of these
    F->>D: look the ids up in the fund
    alt linked
        G-->>M: refused, nothing removed
    else not linked
        G->>D: delete exactly the locked versions
    end
```

### Coverage: US/AC → flows

| AC | Flow | Note |
|---|---|---|
| AC-01 | Flow 2 | the allowed branch: identity saves all four values |
| AC-02, AC-06, AC-08 | Flow 2 | |
| AC-03 | — | a read of an absent row gives empty values |
| AC-04, AC-05, AC-07, AC-09 | Flow 1 | |
| AC-10 | Flow 3 | |
| AC-11, AC-12 | Flow 2 | guard branches |
| AC-13 | Flow 1, Flow 2 | every step runs under the association's policies |
| AC-14 | — | a field of the existing contract operations |
| AC-15..AC-19 | — | behaviour of the web app only |

## 7. Deployment view

No new process, setting or storage. The API applies migrations `00064`..`00066` at start.

## 8. Crosscutting concepts

| Concept | Convention for this feature | Where |
|---|---|---|
| Errors | problem+json; codes of PRD §5.1; the fund's 422 has fields and no code | `finance/adapters/http/handler.go` |
| Authorization | decided once in the guard; the admin off the board has the two saves on its list | `identity/domain/access.go`, `identity/guard.go` |
| One association only | the four operations answer 404 with `SPILNO_HOSTED=true` | `selfHostedOnly`, `identity/guard.go` |
| Money | `contribution_kopiyky`: kopiyky per m² a month; `service_fee_kopiyky`: kopiyky a month, stored as `contracts.amount_cents` in UAH; `amount_cents`: minor units of the contract's currency, whole or monthly by `amount_period` | `finance/domain/{fund,contract}.go` |
| Money on screen | typed and shown in hryvnias, sent as an integer | `features/governance/documents/amounts.tsx` |
| Locks | documents in ascending id order in both contexts, then the fund row | `finance/app/funds.go`, `governance` queries `HoldDocument`, `LockCaseDocuments` |
| Concurrency | the last save wins; the fund row is locked, so the fee has one contract | `LockFund` |
| Accessibility | «*» stands beside the label and is hidden from assistive technology; the control has `aria-required` | `components/ui/label.tsx` |
| Privacy | fixed error texts without values | `Normalize` in both domains |

## 9. Architecture decisions

| # | Decision | Status | Section |
|---|---|---|---|
| [0009](../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md) | Requisites in identity, the fund in finance, the fee as one contract, ports both ways | accepted | §4, §5 |
| [0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md) | The admin configures the installation in the browser | accepted | §8 |
| [0007](../../adr/0007-one-association-per-installation-by-default.md) | One association per installation by default | accepted | §2 |
| [0010](../../adr/0010-keep-the-history-of-changes-in-governance.md) | History of changes (later, #112) | see the ADR | §6 |

No ADR of its own: the feature's decision is repo ADR 0009.

## 10. Quality requirements

**QG-1. One fact once.** Two saves at once leave one contract of the fee. Verified by `TestConcurrentFundSavesMakeOneContract`.

**QG-2. Isolation.** Nothing of association A is read or changed in the scope of B. Verified by `TestFundIsScopedToItsAssociation`, `TestRequisitesAreScopedToTheirAssociation`, `TestHoldDocumentIsScopedToItsAssociation`.

**QG-3. A linked document stays.** Verified by `TestLinkedDocumentIsNeitherDeletedNorSplit`, also against a link being written and a document added meanwhile.

Latency targets: N/A - none was stated or measured for this feature.

## 11. Risks and technical debt

| Risk / debt | Severity | Mitigation | Owner |
|---|---|---|---|
| The two calls between finance and governance must both be wired; without the second a linked document can be deleted | Medium | `financeOf` wires both; the tests of `cmd/api` serve through the same wiring | Andrii Opryshko |
| The IBAN rule is written twice | Low | accepted in ADR 0009; both copies have tests | Andrii Opryshko |
| The previous version, after a rollback, deletes a linked document | Low | the form then asks for another document (PRD §9) | Andrii Opryshko |
| The last save wins between two people | Low | the form follows the latest read (AC-19); the history keeps the replaced value | Andrii Opryshko |

**Accepted debt:** the open items of [PRD §8](./PRD.md#8-open-questions).

## 12. Glossary

Domain terms: [CONTEXT](./CONTEXT.md). Technical: **hold** — take a row lock on a document version so that it stays until the transaction ends.

---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: XS
stage: "01"
depth: easy
ticket: "#70"
value_score:
  rice: N/A
  state: proposed
feasibility_state: proposed
retrospective: true
sources: ["PR #71", "PR #75", "issue #70"]
---

# Idea Brief — contracts-missing-uah

> Written after the feature shipped, from PR #71, issue #70, their code and [contract-uah-equivalent](../contract-uah-equivalent/idea-brief.md).

## 1. Raw idea

Issue #70, «Problem», verbatim:

> `contract-uah-equivalent` (#58) saves a EUR or USD contract with `uah_equivalent: null` when the NBU rate could not be read, and offers «get it later» (`resolveContractUahEquivalent`). Nothing shows which contracts still wait for it: the головуючий has to page through every contract.

## 2. Problem

A contract in euros or dollars can be saved without its [гривневий еквівалент](../contract-uah-equivalent/CONTEXT.md).
Someone has to ask for it later, but nothing says for which contracts. How often this happens was not measured.

## 3. Users

The головуючий, named in the issue. Any current член правління can read the same list.

## 4. Why now

Follow-up of the parent feature. The issue also names it as the feature for the course's end-to-end loop
(worktree → PR → review → merge).

## 5. Out of scope

- Asking for the missing equivalents automatically: the parent parked a retry job.
- A database index for the filter: only when an association holds many contracts.

## 6. Status quo and alternatives

### Status quo
Read every page of contracts and look for the ones with no equivalent.

### Alternatives
N/A - not recorded at the time.

## 7. Strategic approaches

One approach is recorded, the one in the issue: an optional filter on the existing list. No others were written down.

## 8. Multi-perspective feedback

N/A - not recorded at the time.

## 9. Trade-offs and edge cases

- A contract in hryvnias has no equivalent either and must never count as missing.
- An unknown filter value must be refused, not read as «no filter».
- The filter must work together with paging.

## 10. Risks

- A list that reads across associations: covered by AC-04 and by the [security review](./_review/security-2026-12-01.md).

## 11. RICE — Claude proposed

N/A - not recorded at the time. **State**: proposed

## 12. Feasibility — Claude proposed

N/A - not recorded at the time. **State**: proposed

## 13. Recommendation

An optional filter on the list that already exists: no new screen, no new stored data.

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | A partial index for the filter | parked | few contracts per association (PR #71) | an association holds many contracts |

## 15. Open questions

See [PRD §8](./PRD.md).

## 16. Source of truth

| Value in the document | Source | Written by | Who may change it |
|---|---|---|---|
| whether a contract still waits | the stored contract: currency and equivalent | data | nobody by hand; it goes away when the equivalent is stored |

## 17. Repo reference

- **Bounded context**: `finance` (existing)
- **Adjacent modules**: `services/core/internal/finance`
- **Sentinel error seeds**: none new

## 18. Legal and competence check

N/A - a read-only filter decides nothing.

## Related

[PRD](./PRD.md) · [CONTEXT](./CONTEXT.md) · [review report](./review-report.md) · parent [contract-uah-equivalent](../contract-uah-equivalent/PRD.md)

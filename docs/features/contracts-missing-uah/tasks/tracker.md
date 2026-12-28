---
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71", "PR #75", "issue #70"]
---

# Tracker - contracts-missing-uah

> Written after the feature shipped, from PR #71, PR #75, issue #70, their code and commits.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [MU1](./MU1-filter-the-contract-query-by-a-missing.md) | Filter the contract query by a missing equivalent | sqlc | finance | Andrii Opryshko | M | - | AC-01, AC-02, AC-03 | done |
| [MU2](./MU2-pass-the-filter-to-the-repository-on.md) | Pass the filter to the repository on every page | app | finance | Andrii Opryshko | S | MU1 | AC-01, AC-03 | done |
| [MU3](./MU3-take-uah-equivalent-missing-on-listcontracts-and.md) | Take uah_equivalent=missing on listContracts and refuse any other value | http | finance | Andrii Opryshko | M | MU2 | AC-01, AC-02, AC-03, AC-05 | done |
| [MU4](./MU4-prove-that-the-filtered-list-stays-inside.md) | Prove that the filtered list stays inside its association | e2e | finance | Andrii Opryshko | S | MU3 | AC-04 | done |
| [MU5](./MU5-record-the-code-review-and-the-security.md) | Record the code review and the security review | docs | finance | Andrii Opryshko | S | MU3, MU4 | AC-04, AC-05 | done |

**Total:** 5 tasks (1 sqlc, 1 app, 1 http, 1 e2e, 1 docs). Hours were not recorded.

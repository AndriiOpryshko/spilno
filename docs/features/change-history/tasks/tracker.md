---
retrospective: true
sources: ["PR #112"]
updated_at: "2026-12-28"
---

# Tracker - change-history

> Written after the feature shipped, from PR #112, its code and [T140](../../association-onboarding/tasks/T140-history-of-changes.md), the one task it was built under. These tasks did not exist while the work was done.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [CH1](./CH1-create-change-records.md) | Create the append-only change_records table | migration | governance | Andrii Opryshko | S | - | AC-07, AC-08, AC-09 | done |
| [CH2](./CH2-name-the-history-fields.md) | Name the sections, actions and fields of an entry | domain | governance | Andrii Opryshko | S | - | AC-01 | done |
| [CH3](./CH3-query-the-history.md) | Query the records together with the stored versions | sqlc | governance | Andrii Opryshko | M | CH1, CH2 | AC-02, AC-04, AC-07, AC-09, AC-10 | done |
| [CH4](./CH4-record-list-and-forget.md) | Record template changes and keep the changes of deleted documents | app | governance | Andrii Opryshko | M | CH2, CH3 | AC-01, AC-02, AC-03, AC-04, AC-06, AC-07 | done |
| [CH5](./CH5-list-change-history-operation.md) | Serve listChangeHistory on a self-hosted installation | http | governance | Andrii Opryshko | M | CH4 | AC-08, AC-08b, AC-11 | done |
| [CH6](./CH6-record-identity-and-finance.md) | Record changes of the association, fund and storage; purge at start | app | identity | Andrii Opryshko | M | CH4 | AC-01, AC-03, AC-05, AC-07 | done |
| [CH7](./CH7-history-tab.md) | Show the history in the settings | web | governance | Andrii Opryshko | M | CH5 | AC-01, AC-02, AC-04, AC-08, AC-11, AC-12 | done |
| [CH8](./CH8-required-marks.md) | Mark the required fields of the split and the template form | ui | governance | Andrii Opryshko | S | - | AC-13 | done |
| [CH9](./CH9-describe-the-history.md) | Describe the history in the ADR, the parent documents and the guides | docs | governance | Andrii Opryshko | M | CH6, CH7, CH8 | AC-07, AC-12 | done |

**Total:** 9 tasks, all merged in PR #112 (`cf8821a`). Follow-ups are in [PRD §8](../PRD.md).

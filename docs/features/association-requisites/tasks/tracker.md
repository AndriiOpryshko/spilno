---
skill: ao-break-tasks
slug: "association-requisites"
retrospective: true
sources: ["PR #106", "PR #107", "association-onboarding T137, T139"]
prd: "PRD.md"
sad: "sad.md"
feature_size: "M"
updated_at: "2026-12-28"
---

# Tracker - association-requisites

> Written after the feature shipped, from PR #106 and #107, their commits and tasks [T137](../../association-onboarding/tasks/T137-association-contacts-accounts-fund.md) and [T139](../../association-onboarding/tasks/T139-mark-required-fields-in-the-remaining-forms.md).

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [AR1](./AR1-add-the-tables-and-the-amount-period.md) | Add the requisites and fund tables and the period of a contract amount | migration | finance | Andrii Opryshko | S | - | AC-03 | done |
| [AR2](./AR2-check-the-fund-by-its-flags.md) | Check the fund, its flags and its money in the domain | domain | finance | Andrii Opryshko | M | - | AC-06, AC-07, AC-08, AC-14 | done |
| [AR3](./AR3-keep-the-requisites-in-identity.md) | Keep the association's requisites and decide who may save | http | identity | Andrii Opryshko | M | AR1 | AC-01, AC-02, AC-03, AC-11, AC-12, AC-13 | done |
| [AR4](./AR4-save-the-fund-with-one-contract.md) | Save the fund and keep its fee as one contract | app | finance | Andrii Opryshko | M | AR1, AR2 | AC-04, AC-05, AC-06, AC-08, AC-13 | done |
| [AR5](./AR5-refuse-to-remove-a-linked-document.md) | Refuse to delete or split a document the fund links | sqlc | governance | Andrii Opryshko | M | AR1 | AC-10, AC-13 | done |
| [AR6](./AR6-serve-the-fund-and-the-period.md) | Serve the fund and the amount period, wire the contexts | http | finance | Andrii Opryshko | M | AR4, AR5 | AC-03, AC-04, AC-05, AC-06, AC-08, AC-10, AC-11, AC-12, AC-14 | done |
| [AR7](./AR7-edit-in-the-tabs-of-the-settings.md) | Edit the requisites and the fund in the tabs of the settings | web | finance | Andrii Opryshko | L | AR3, AR6 | AC-01, AC-02, AC-04, AC-06, AC-07, AC-09, AC-11, AC-12, AC-15, AC-19 | done |
| [AR8](./AR8-mark-the-required-fields.md) | Mark required fields and refuse a partly typed date | web | identity | Andrii Opryshko | M | AR7 | AC-16, AC-17, AC-18 | done |
| [AR9](./AR9-walk-the-settings-end-to-end.md) | Walk the requisites and the fund end to end | e2e | finance | Andrii Opryshko | S | AR7 | AC-01, AC-04, AC-09, AC-11 | done |
| [AR10](./AR10-record-the-decision-and-the-docs.md) | Record the decision and update the docs | docs | identity | Andrii Opryshko | M | AR8, AR9 | - | done |

**Total:** 10 tasks (1 migration, 1 domain, 2 http, 1 app, 1 sqlc, 2 web, 1 e2e, 1 docs), all done. `Est` is a size taken from the diff, not a record of time ([_epic](./_epic.md)).

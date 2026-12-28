---
status: Draft
retrospective: true
sources: ["PR #112", "docs/features/association-onboarding/test-plan.md (US-12)"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
---

# Test plan — change-history

> Written after the feature shipped, from PR #112, its code and [association-onboarding test plan](../association-onboarding/test-plan.md).

The tests exist already; this is a map, not a plan. They were read, not run again for this document. CI was green on PR #112 and on its merge commit.

- «gov»: `services/core/internal/governance/history_test.go`; «api»: `services/core/cmd/api/history_test.go`. Both run on a real Postgres.
- «list»: `apps/web/src/features/governance/history/change-history.test.tsx`; «settings»: `apps/web/src/features/identity/shell/self-hosted.test.tsx`; «documents»: `apps/web/src/features/governance/documents/documents.test.tsx`; «templates»: `apps/web/src/features/governance/settings/decision-templates.test.tsx`.

| AC | Go | Web | Gap |
|---|---|---|---|
| AC-01 | api `TestHistoryOfAnOpening`, `TestHistoryOfTheAssociationData`, `TestHistoryOfTheRequisites`, `TestHistoryOfTheFund`; gov `TestHistorySettingsAndRoster`, `TestHistoryTemplates`, `TestHistoryFieldsAreTheContracts` | list «labels every field and words money, dates, marks, names and areas, never a code», «shows only the new value of what was created», «says there is nothing»; settings «reads the history only when its tab is open, and again on every return» | no browser spec |
| AC-02 | gov `TestHistoryDocumentVersionsAndCards`, `TestHistoryOfAVersionWithTheSameFileName` | list «heads a split, a new version and a deleted document, …» | - |
| AC-03 | gov `TestRecordChange`, `TestHistoryTemplates`, `TestHistoryOfATemplateWhoseBasisGotAVersion`; api `TestConcurrentRequisitesSavesChain`, `TestHistoryListsInTheOrderOfWriting`; `services/core/cmd/api/requisites_fund_test.go` `TestConcurrentFundSavesMakeOneContract` | - | - |
| AC-04 | gov `TestHistorySettingsAndRoster`, `TestHistoryByTheAdmin`, `TestHistoryKeepsTheAuthorsNameOfThatDay` | list «names who: the name with the mail, the admin with a mail and the admin without one» | - |
| AC-05 | api `TestHistoryOfTheStorage` | - | - |
| AC-06 | gov `TestHistoryOfDeletedDocuments` (document, справа, split), `TestHistoryOfADeletedDocumentOlderThanThreeYears` | list «heads a split, a new version and a deleted document, …» | - |
| AC-07 | gov `TestHistoryPagesAndKeepsThreeYears`, `TestHistoryPurgeKeepsTheDataItself`; api `TestRunPurgesTheHistory` | - | - |
| AC-08 | gov `TestHistorySettingsAndRoster` (the ревізор), `TestHistoryByTheAdmin`, `TestRecordChange` (no update), `TestHistoryRecordsAreDeletedOnlyWhenExpired`; `services/core/internal/platform/postgres/migrate_test.go` `TestMigrationsRoundtrip` (privileges) | - | - |
| AC-08b | gov `TestHistoryIsRefused`, `TestHistoryPagesAndKeepsThreeYears` (hosted); `services/core/internal/platform/isolation_test.go` `TestIsolationEveryScopedOperationKeepsAssociationBFromPeopleOffItsRoster` | settings «is only the protocol settings on a hosted installation»; list «leaves to the layout the words of a disabled association» | - |
| AC-09 | gov `TestHistoryIsOneAssociations` | - | - |
| AC-10 | - | - | rehearsed by hand on 2026-12-28 (parent test plan, AC-59); no automated test |
| AC-11 | gov `TestHistoryPagesAndKeepsThreeYears` (paging, bad cursor) | list «appends the next page», «keeps the loaded entries when the next page fails, and reads it again», «holds «Показати ще» while the list is read again on opening» | a failed re-read after a failed next page hides the list (PRD §8) |
| AC-12 | - | documents «says in a self-hosted installation that the history keeps the file name», «says nothing of a history in the hosted one», «says in a self-hosted installation that the history keeps the original» | - |
| AC-13 | - | templates «marks the name and the context, and both areas while the share is on»; documents «marks both page numbers of every part, with one note» | - |

Stories `Mixed`, `Empty` and `Failed` in `change-history.stories.tsx` run as browser component tests with accessibility checks.

**Not covered at all:** the latency of the list; an impossible date in a cursor; a save path that forgets to write to the history.

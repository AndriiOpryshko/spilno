---
status: Draft
retrospective: true
sources: ["PR #106", "PR #107", "association-onboarding test-plan.md"]
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
prd: "PRD.md"
---

# Test plan — association-requisites

> Written after the feature shipped, from the tests on main, PR #106 and #107 and the [association-onboarding test plan](../association-onboarding/test-plan.md). The tests were read, not run, for this document.

Short names: `api` = `services/core/cmd/api/requisites_fund_test.go`; `installation` = `services/core/cmd/api/installation_test.go`; `settings` = `apps/web/src/features/identity/shell/self-hosted.test.tsx`; `e2e` = `apps/web/e2e/self-hosted.spec.ts`. Go paths are under `services/core/internal/`, web paths under `apps/web/src/`.

| AC | Go | Web and e2e |
|---|---|---|
| AC-01 | `api` `TestAssociationRequisites`; `identity/domain/requisites_test.go` `TestRequisitesNormalize` | `settings` «saves the requisites as typed, blank ones as null, and shows what the server made of them»; `e2e` |
| AC-02 | the same two | `settings` «keeps the typed values of «%s» after a 422 and words every field»; story `FieldErrors` of `requisites-form.stories.tsx` |
| AC-03 | `api` `TestAssociationRequisites`, `TestAssociationFund`, `TestContractWithoutAPeriodIsOneOff`; `platform/postgres/fund_migration_test.go` `TestFundMigrationsKeepContracts` | stories `Empty`, `NoCompany` |
| AC-04 | `api` `TestAssociationFund` | `settings` «saves the fund with the money in kopiyky»; `e2e` (without documents) |
| AC-05 | `api` `TestAssociationFund`, `TestConcurrentFundSavesMakeOneContract` | `settings` «sends null for what was cleared or removed» |
| AC-06 | `api` `TestAssociationFund`; `finance/domain/fund_test.go` `TestFundNormalize` | `settings` «sends nothing while a sum is not an amount or a date is partly typed», «sends a fee of 0 for the server to refuse, not as no fee» |
| AC-07 | `finance/domain/fund_test.go` `TestFundNormalizeByFlags` | `settings` «shows and sends only what each flag allows»; stories `NoCompany`, `CompanyWithoutTheFund`, `Filled` |
| AC-08 | `api` `TestAssociationFund`; `TestFundNormalizeByFlags`; `finance/app/funds_test.go` `TestFundSaveDoesNotLookUpARuledOutDocument` | `settings` «words a refusal of a flag» |
| AC-09 | `api` `TestAssociationFund` | `settings` «asks before clearing the fund part, keeps everything on cancel and until the save», «clears everything of the company for good, unreadable hidden text included», «switches a part with nothing in it off at once»; story `ConfirmSwitchingOff`; `e2e` |
| AC-10 | `governance/documents_linked_test.go` `TestLinkedDocumentIsNeitherDeletedNorSplit`; `finance/app/funds_test.go` `TestFundSaveHoldsDocumentsInIDOrder`; `api` `TestAssociationFund` | - |
| AC-11 | `api` `TestAssociationRequisites`, `TestAssociationFund`; `installation` `TestInstallationRefusesEveryWriteOfAnAuditorAndTheAdmin`, `TestInstallationAssociationIsCorrected` (вимкнене ОСББ); `platform/isolation_test.go` `TestIsolationEveryScopedOperationKeepsAssociationBFromPeopleOffItsRoster` | `settings` «gives the ревізор the flags off»; stories `ReadOnly`; `e2e` |
| AC-12 | `installation` `TestHostedInstallationHasNoOpeningAndNoEditing` | `settings` «shows neither on a hosted installation and reads neither» |
| AC-13 | `identity/adapters/postgres/requisites_test.go` `TestRequisitesAreScopedToTheirAssociation`; `finance/adapters/postgres/funds_test.go` `TestFundIsScopedToItsAssociation`; `governance/documents_linked_test.go` `TestHoldDocumentIsScopedToItsAssociation` | - |
| AC-14 | `api` `TestContractWithoutAPeriodIsOneOff`; `finance/uah_equivalent_test.go` `TestContractAmountPeriod` | - |
| AC-15 | - | `settings` «keeps the tab in the address, goes back with the browser and keeps what was typed», «stays on the tab the browser went back to when the other one is focused», «moves between the tabs with the arrow keys»; `features/identity/storage/storage-line.test.tsx` «returns to %s after success»; `components/ui/tabs.stories.tsx` |
| AC-16 | - | `settings` «marks the required fields of «%s» for the board and nothing for the ревізор», «marks nothing among the requisites», «marks the company name, and the date and fee each once the other is entered» |
| AC-17 | - | `features/identity/applications/filing-form.test.tsx` «marks every required field, and not the term end»; `features/identity/operator/check-form.test.tsx` «marks every field but the checkbox»; `decision-panel.test.tsx` «marks the document only while the names differ, and the rejection reason always»; `associations.test.tsx` «marks the reason of the opened disable form, keeping its name»; `features/governance/roster/roster-screen.test.tsx` «marks the name and the term start; an ended entry has no term start, so only the name»; `features/governance/protocols/protocols.test.tsx` «marks the meeting date alone»; `meeting-dialog.test.tsx` «marks the date alone»; `features/governance/documents/document-upload.test.tsx` «marks the file», «marks nothing while nothing can be uploaded» |
| AC-18 | - | `filing-form.test.tsx` and `roster-screen.test.tsx` «sends nothing while the term end is partly typed (AC-49)»; `settings` «sends nothing while a sum is not an amount or a date is partly typed» |
| AC-19 | - | `settings` «lets a flag ticked and unticked again follow the next read», «forgets what was typed under a flag switched off after a question», «forgets the fund flag when the company is switched off without a question», «lets a value typed back during a save that fails follow the next read» |

## Gaps

- No e2e step links a document to the fund; the link is proved in Go (`api`) and in `settings` separately.
- The texts for a sum over the upper bound are not checked (PRD §8).
- Nothing measures latency.

## Checks recorded at the time

- PR #106: lint and tests ticked; e2e of both modes passed in CI on a9edbc8. Locally the self-hosted spec passed and the hosted suite had 10 of 52 failures, each a Chromium crash on a loaded machine.
- PR #107: lint and tests ticked, though no single local run was clean under load; e2e was left to CI.
- The owner tried both versions of #106 on running stands (task-lead log, association-requisites/user-review.md).

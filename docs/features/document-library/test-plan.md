---
status: Draft
retrospective: true
sources: ["PR #95", "PR #97", "PR #106", "PR #112", "board-protocol test-plan.md"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
---

# Test plan — document-library

> Written after the feature shipped, from PR #95, its tests and [board-protocol test plan](../board-protocol/test-plan.md).

It maps each criterion of the [PRD](./PRD.md) to tests that exist on main. The suites were not run for this document;
PR #95 reports `mise run lint`, `mise run test` and `mise run e2e` (42 passed on a fresh database, commit `62244bd`).

## Levels

| Level | Scope | Where |
|---|---|---|
| Unit | card rules | `services/core/internal/governance/domain/document_card_test.go` |
| Integration | operations over a real migrated database, storage faked | `services/core/internal/governance/`, `services/core/internal/platform/` |
| Component | screens against a stubbed API | `apps/web/src/features/governance/documents/documents.test.tsx` |
| Stories | a11y and look | `apps/web/src/features/governance/documents/documents.stories.tsx` |
| E2E through UI | the main path | `apps/web/e2e/us14-document-library.spec.ts` |

## AC coverage

Go files are under `services/core/internal/governance/` unless a path is given; `endpoints` = `documents_endpoints_test.go`,
`delete` = `documents_delete_test.go`, `web` = `documents.test.tsx`, `e2e` = `us14-document-library.spec.ts`.

| AC | Existing tests |
|---|---|
| AC-01 | endpoints: `TestLibraryUpload`; web: «opens the card of the uploaded document»; e2e |
| AC-02 | endpoints: `TestLibraryUpload`, `TestUploadRefusesAFileNameWithNUL`; web: «counts the name in characters like the server: 255 astral symbols go through» |
| AC-03 | `drive_guard_test.go`: `TestDriveNotConnectedRefusesDocumentCalls` |
| AC-04 | `library_migration_test.go`: `TestLibraryShowsDocumentsFromBeforeIt`; endpoints: `TestLibraryShowsDocumentsOfCases`; `services/core/internal/platform/postgres/library_migration_test.go`: `TestLibraryMigrationKeepsCaseDocuments` |
| AC-05 | endpoints: `TestLibraryNewVersion`, `TestNewVersionOfACaseDocument`; unit: `TestDocumentCardNewVersion`; e2e |
| AC-06 | endpoints: `TestLibraryNewVersion`, `TestConcurrentNewVersions`, `TestAddCaseDocumentRefusesAVersionOfAReplacedOne`; web: «explains an upload over a version that is already replaced» |
| AC-07 | endpoints: `TestSaveDocumentCard`; web: «saves every field with the amounts as integers of kopiyky»; e2e |
| AC-08 | endpoints: `TestSaveDocumentCard`; unit: `TestDocumentCardLimits`, `TestDocumentCardCounterpartyCode`; web: «shows every field error of a 422 at its field, in Ukrainian» |
| AC-09 | web: «splits ПДВ out of the one sum, half a kopiyka up, and sends nulls when unchecked», «opens a card that is not 20% in manual mode, unchanged, and says why it cannot be confirmed»; e2e |
| AC-10 | delete: `TestConfirmAllDocumentAmounts`; endpoints: `TestConfirmDocumentAmounts`; unit: `TestDocumentCardConfirmAll`, `TestDocumentCardConfirmationIsCarriedOrDropped`; web: «says why «Підтвердити» is off: no sums, unsaved edits» |
| AC-11 | unit: `TestDocumentCardAmountsState`; endpoints: `TestConfirmDocumentAmounts`; web: «says how the three amounts add up» |
| AC-12 | endpoints: `TestStaleDocumentCardIsRefused`, `TestConcurrentCardSaves`; web: «keeps what was typed and sends the old revision after a background refetch, and after a refused save» |
| AC-13 | endpoints: `TestLibraryIsIsolatedBetweenAssociations`; delete: `TestDeleteDocument` |
| AC-14 | `services/core/internal/identity/domain/access_test.go`: `TestDecide_AuditorAndAdmin`; `apps/web/e2e/self-hosted.spec.ts`; web: «shows no error and no upload in a вимкнене ОСББ» |
| AC-15 | endpoints: `TestListDocumentsSearchAndPages`; web: «sends search, type and «Лише непідтверджені» to the API, and says when nothing matches without flashing», «pages by next_cursor with «Показати ще»»; e2e |
| AC-16 | web: «shows a PDF in a frame and frees its URL on leaving», «says that it cannot be shown, retries, and leaves the card usable with a download link»; e2e |
| AC-17 | delete: `TestDeleteDocument`, `TestDeleteDocumentWithABranch`, `TestConcurrentDeleteAndNewVersion`; `history_test.go`: `TestHistoryOfDeletedDocuments`; web: «deletes from the library list, which is read again without it»; e2e, on the page |
| AC-18 | delete: `TestDeleteDocumentRefusesADocumentInUse`, `TestConcurrentDeleteAndLink`; `decision_templates_test.go`: `TestDecisionTemplateBasisDocument`; web: «says why the server refused» |
| AC-19 | `documents_linked_test.go`: `TestLinkedDocumentIsNeitherDeletedNorSplit` |
| AC-20 | `upload_commit_test.go`: `TestUploadKeepsTheFileWhenTheCommitOutcomeIsUnknown`; `services/core/internal/platform/db/commit_test.go`: `TestCommitError` |

Across all: `TestLibraryLogsNoPersonalData` (endpoints).

## Gaps

- AC-03: an unreachable storage is tested through the справа upload (`cases_endpoints_test.go`, `TestAddCaseDocumentAnswersStorageUnavailable`), not through the library upload.
- AC-14: the access table is tested for a generic write; no Go test sends a ревізор's request to a library operation. The e2e checks that the buttons are absent.
- AC-17: deletion from the list has a component test only; the parent test plan also names it at the e2e level, and that spec deletes on the page only.
- AC-17: no test covers the entry of `deleteDocument` in the guard's list of operations with outside calls (`services/core/internal/identity/middleware_outside_io_test.go` walks the upload, reading and split).
- Latency of the list and of a 20 MB upload: not measured.

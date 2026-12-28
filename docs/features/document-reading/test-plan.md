---
status: Draft
retrospective: true
sources: ["PR #99", "PR #105", "PR #111"]
updated_at: "2026-12-28"
prd: "PRD.md"
---

# Test plan — document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

The tests exist; none was run while this file was written. No test, e2e or CI job reaches Gemini: a fake reader stands behind the port, and the
adapter gets recorded answers with invented values. The plan made before the code is in the parent [test-plan](../board-protocol/test-plan.md), US-16.

Paths: `gov` = `services/core/internal/governance`, `web` = `apps/web/src/features/governance/documents`.

| AC | Tests | Level |
|---|---|---|
| AC-01 | `gov/adapters/gemini/reader_test.go`: `TestReadSendsTheFileInline`, `TestReadEmptyFields`; `gov/document_readings_test.go`: `TestReadingIsAProposalUntilSaved` (no call after an upload or a new version); `web/reading.test.ts`; `apps/web/e2e/us16-read-document.spec.ts` | unit, integration, e2e |
| AC-02 | `gov/document_readings_test.go`: `TestReadingIsAProposalUntilSaved`; `web/documents.test.tsx`: «reads an empty form at once…» | integration, component |
| AC-03 | `web/reading.test.ts`: «Замінити всі», «Лише порожні»; `web/documents.test.tsx`: «asks first when something is filled…», «Лише порожні…»; e2e «typed values are kept…» | unit, component, e2e |
| AC-04 | `gov/domain/document_reading_test.go`: `TestDocumentCardKeepsItsReading`; `TestReadingIsAProposalUntilSaved`; `web/documents.test.tsx`: «marks a saved card by card_reading…» | unit, integration, component |
| AC-05 | `gov/domain/document_reading_test.go`: `TestParsePrintedAmount`, `TestProposal`; `gov/document_readings_test.go`: `TestReadingSums`; e2e «several totals leave the sums empty…» | unit, integration, e2e |
| AC-06 | `gov/adapters/gemini/reader_test.go`: `TestReadStatuses`, `TestReadTimeoutAndNetwork`, `TestReadUnusableAnswers`, `TestReadSecondAttemptPastTheDeadline`; `gov/document_readings_test.go`: `TestReadingFailures`; e2e «after Google refuses…», «with reading off…» | unit, integration, e2e |
| AC-07 | `gov/document_readings_test.go`: `TestOneReadingOfAVersionAtATime`, `TestReadingLimit`; `gov/item_proposals_test.go`: `TestProposalAndReadingShareTheLimit` | integration, concurrent |
| AC-08 | `gov/document_readings_test.go`: `TestReadingOutlivesTheClient`, `TestDocumentChangedWhileRead`; e2e «a reading that was never saved is offered again…» | integration, e2e |
| AC-09 | `gov/document_readings_test.go`: `TestReadingIsScoped`; `gov/document_split_test.go`: `TestAuditorNeitherReadsNorSplits` | integration |
| AC-10 | `gov/adapters/gemini/reader_test.go`: `TestReadDocumentWithOrders`; `TestReadingSums` (case `orders`) | unit, integration |
| AC-11 | `gov/adapters/gemini/reader_test.go`: `TestReadSeveralDocuments`; `gov/document_reading_parts_test.go`: `TestReadingSeveralDocuments`, `TestReadingSeveralDocumentsEdges`; `gov/domain/split_test.go`: `TestPartsOfAnUnreadDocument`; `web/documents.test.tsx`: «names every document and leaves the form alone» | unit, integration, component |
| AC-12 | `gov/domain/split_test.go`: `TestCheckPageRanges`; `gov/adapters/pdfpages/cutter_test.go`: `TestCountAndCut`, `TestCutLeavesNothingOfTheOtherPage`; `gov/document_split_test.go`: `TestSplitDocument`, `TestSplitDocumentOfACaseWithACard`, `TestSplitDocumentsOnOnePage`, `TestSplitDocumentFailures`, `TestSplitTwiceAtOnce`, `TestSplitOutlivesTheClient`; e2e `apps/web/e2e/us16-split-document.spec.ts` | unit, integration, e2e |
| AC-13 | `gov/document_split_test.go`: `TestSplitDocumentRefusals`, `TestSplitRefusesADocumentInUse`, `TestSplitDocumentChangedMeanwhile`; `gov/adapters/pdfpages/cutter_test.go`: `TestHostileFiles`, `TestMemoryBombs`; `gov/adapters/pdfpages/lossless_test.go`: `TestCutRefusesAFieldOnlyTheFormDraws` | integration, unit |
| AC-14 | `gov/document_split_test.go`: `TestSplitMovesLinksOfDrafts`, `TestSplitAgainstWritersAtOnce` | integration |
| AC-15 | `gov/document_readings_test.go`: `TestReadingFailures` (storage down, replaced bytes, missing file, no Drive); `gov/document_split_test.go`: `TestSplitDocumentFailures`, `TestUnreadStoredFileIsLogged` | integration |
| AC-16 | `gov/document_split_test.go`: `TestSplitIsScoped`, `TestAuditorNeitherReadsNorSplits` | integration |
| AC-17 | `web/split-window.test.tsx`: «saves and confirms three documents in turn…», «saves without confirming a card without a total…»; e2e «one file with two documents is read, split and both are confirmed…» | component, e2e |
| AC-18 | `web/split-window.test.tsx`: «shows a refusal at its document…», «sends nothing while one field is broken…», «only confirms a card whose confirmation was refused…» | component |
| AC-19 | `gov/document_readings_test.go`: `TestReadingLog`; `gov/adapters/gemini/reader_test.go`: `TestReadLeaksNothing`; `TestSplitDocument` (captured log) | integration, unit |
| NFR time | `gov/app/limits_test.go`: `TestTimeBudgets` | unit |
| Migration | `gov/reading_migration_test.go`: `TestReadingMigrationsKeepCards` | integration |
| Settings | `services/core/cmd/api/reader_test.go`: `TestDocumentReader`, `TestDevReaderIsRefusedOffLocalhost`, `TestCheckRefusesBadReaderSettings` | unit |

## Gaps

- **Accuracy is not measured.** `TestCompareWithExpected` runs only with `SPILNO_EVAL_DIR` and a real key; no run on real documents is recorded.
- The real API was not tried with a photo close to 20 MB or with a damaged or locked PDF.
- A split is not timed on real Google Drive.
- Screen reader: names, announcements and axe rules are tested; nobody tried a real one.
- The last PDF fixes (9c6ac72, db4fe8b) have tests and no second review.

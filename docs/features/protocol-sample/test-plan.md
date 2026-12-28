---
status: Draft
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: "L"
retrospective: false
state: in progress
snapshot: "e3825cb, 2026-12-28"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Test plan — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

The parent test plan on the branch lists the planned cases per AC. This table says which tests exist. They were found in the
files, **not run** for this document. Go paths are in `services/core/internal/governance`, web paths in `apps/web/src/features/governance`.

| AC | Existing test | Missing |
|---|---|---|
| AC-01 | `TestPreviewIsThePDFOfTheVote`, `sameAsMarked`; `protocols/protocol-page.test.tsx` «the preview» | - |
| AC-02 | `TestPreviewShowsAndMarksWhatIsNotReady`, `TestPreviewMarks`, `TestPreviewOfEmptyAndProposedItems`, `TestMarksAreUnderTheMarkedWords`, `TestMarksTheEmptyPlaces` | - |
| AC-03 | `TestPreviewWithOfferedProposals`, `TestProposedNoteIsInTheMargin`; `protocol-page.test.tsx` (the switch) | - |
| AC-04 | `TestSampleTexts`, `TestWriterSendsASampleAsData`, `TestAVariableLeftInAnAnswerIsReported`; `settings/decision-templates.test.tsx` | - |
| AC-05 | `TestProtocolLayoutTypedFacts`, `TestPreviewMarksAnOldSumFromASample`, `TestAnOldFactOfASampleStaysMarked`, `TestAnOldFactOfAnExampleStaysMarked` | - |
| AC-06 | `domain/example_test.go`, `TestReadExampleStoresAndSendsNothing`; `settings/from-example.test.tsx`, `example.test.ts` | - |
| AC-07 | `TestComposeSendsExactlyTheTexts`, `TestComposeWithoutTheModel`, `TestCheckComposed`; `from-example.test.tsx` | - |
| AC-08 | `adapters/docx/docx_test.go`, `TestReadExampleRefuses` | - |
| AC-09, AC-11 | `protocol_layouts_test.go`; `settings/protocol-layouts.test.tsx` | - |
| AC-10 | `TestParseLayoutRefuses`, `TestProtocolLayoutInvalid`; `protocol-layouts.test.tsx` | - |
| AC-12 | `TestVoteKeepsItsLayout`, `TestStartPollRoundWhileTheLayoutChanges`, `TestFinishPollRoundFrozenWithoutLayout` | - |
| AC-13 | `TestSampleMigrationKeepsTemplates`, `TestLayoutMigrationsKeepTheVoteAndTheSample` | - |
| AC-14 | `TestPreviewAccess`, `TestProtocolLayoutRoles`, `TestExampleOperationsAreOfTheBoard`, `TestAddItemsFromSamplesIsScoped`, the three `…LogNoText` | the admin off the roster; traces and metrics of the new operations |
| AC-15 | `TestComposeFromScan`; `from-example.test.tsx` | - |
| AC-16 | `TestKeepExampleFile`, `TestKeepExampleFileFails`, `TestAddItemsFromSamples`; `from-example.test.tsx` | - |
| AC-17 | `domain/tables_test.go` and `protocols/tables.test.ts` over `testdata/tables.json`, `adapters/pdf/table_test.go`, `TestValueInATableCell`; `text-blocks.test.tsx` | - |
| AC-18, AC-19 | `protocols/proposal.test.tsx`, `settings/decision-templates.test.tsx` | - |
| AC-20 | `TestComposeSendsTheTextsAsData`, `TestWriterSendsASampleAsData` | - |
| AC-21 | `TestHistorySampleTexts`, `TestHistoryProtocolLayouts`, `TestKeepExampleFile` | - |

**Main risk.** The old sum goes through read → compose → save → proposal → preview with a fake model that puts it back:
`TestAnOldFactOfAnExampleStaysMarked`, from a `.docx` and from a scan.

**Data.** Invented documents only, a fake model and a fake Drive; Gemini is never called. `TestProposeByHand` is run by the owner by hand; its
cases with a sample exist, no run is recorded.

**End to end.** One planned scenario: example → sample → protocol → proposal in the preview → save → own layout → PDF of the vote: `apps/web/e2e/us20-protocol-sample.spec.ts`, which also checks that a scan leaves only after its own press.

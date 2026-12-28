---
status: Draft
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: "L"
retrospective: false
state: in progress
snapshot: "4602796 + uncommitted changes, 2026-12-28 18:00"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Test plan — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

The parent test plan on the branch lists the planned cases per AC. This table says which tests exist in the snapshot. They were found in the
files, **not run** for this document. Go paths are in `services/core/internal/governance`.

| AC | Existing test | Planned or missing |
|---|---|---|
| AC-01 | `preview_test.go`: `TestPreviewIsThePDFOfTheVote`; `adapters/pdf/marks_test.go`: `sameAsMarked` over the cases of `printer_test.go` | component test of the page and the tab |
| AC-02 | `preview_test.go`: `TestPreviewShowsAndMarksWhatIsNotReady`; `domain/print_preview_test.go`: `TestPreviewMarks`, `TestPreviewOfEmptyAndProposedItems`; `marks_test.go`: `TestMarksAreUnderTheMarkedWords`, `TestMarksTheEmptyPlaces` | component |
| AC-03 | `preview_test.go`: `TestPreviewWithOfferedProposals`; `marks_test.go`: `TestProposedNoteIsInTheMargin` | component test of the switch |
| AC-05 | `preview_test.go`: `TestPreviewMarksAnOldSumFromASample` (the note of today's template) | second press, names of people, layout, the whole path from an example |
| AC-14 | `preview_test.go`: `TestPreviewAccess`, `TestPreviewLogsNoText` | the same for every other operation; the admin off the roster |
| AC-04 | none | unit with recorded answers, integration, component |
| AC-06 | none | unit with invented `.docx` files |
| AC-07 | none | integration with a fake model: sent = shown |
| AC-08 | none | unit and integration: zip bomb, 1,001 entries, broken XML, macro, outside link |
| AC-09, AC-11 | none | integration with concurrent changes, component |
| AC-10 | none | unit table of layouts, component |
| AC-12 | none | integration: a layout changed or deleted during a vote |
| AC-13 | none | integration: migrate over existing rows |
| AC-15 | none | integration: the fake is not called before the press |
| AC-16 | none | integration with a fake Drive, component |
| AC-17 | none | one shared table of cases for Go and the web |
| AC-18, AC-19 | none for the change | component; the shipped forms have `proposal.test.tsx` and `decision-templates.test.tsx` |
| AC-20 | none for examples and layouts | fake writer with orders in the text |
| AC-21 | none | integration: records and names in «Історія» |

**Main risk.** The old sum goes through read → compose → save → proposal → preview with a fake model that puts it back at each step; today only the
last two steps are covered.

**Data.** Invented documents only, a fake model and a fake Drive; Gemini is never called. `TestProposeByHand` is run by the owner by hand; its
cases with a sample do not exist yet.

**End to end.** One planned scenario: example → sample → protocol → proposal in the preview → save → own layout → PDF of the vote. None yet.

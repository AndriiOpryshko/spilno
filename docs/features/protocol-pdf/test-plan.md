---
status: Draft
skill: plan-tests
retrospective: true
sources: ["PR #109", "the tests on main at 85c4fe3"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "L"
---

# Test plan — protocol-pdf

> Written after the feature shipped, from PR #109 and the tests on `main`. It maps each criterion to tests that exist; it was not the plan the tests were written from.

> **Inputs:** [PRD](./PRD.md) §5 · [sad.md](./sad.md) §6, §10 · [data-model.md](./data-model.md)

## Levels

| Level | Where | What runs |
|---|---|---|
| Unit, Go | `services/core/internal/governance/domain`, `adapters/pdf` | rules, words, layout read back from the PDF |
| Integration, Go | `services/core/internal/governance/*_test.go` | the HTTP operations on a fresh Postgres as the app role, with a fake storage |
| Component | `apps/web/src/features/governance/protocols/*.test.tsx` | pages with a mocked API |
| Story | `protocol-page.stories.tsx`, `protocols.stories.tsx` | states of the screens in Chromium with accessibility checks |
| Browser | `apps/web/e2e/protocol-draft.spec.ts` | the whole path against the API with fake storage |

In the table: **P** `poll_test.go`, **N** `protocol_numbers_test.go` (both in `services/core/internal/governance`), **D** the `domain` package, **L** `adapters/pdf/printer_test.go`, **W** `protocol-page.test.tsx`, **R** `protocols.test.tsx`, **E** the browser spec.

## AC coverage

| AC | Tests |
|---|---|
| AC-01 | P `TestStartPollRound`; L `TestLayoutHoldsEveryPartInOrder`, `TestPreviewHasNoNumberAndSaysSoOnEveryPage`; E «AC-100–AC-103, AC-115, AC-116: preview and vote without a number…» |
| AC-02 | P `TestStartPollRoundRefusesAnUnfinishedDraft`, `TestStartPollRoundRefusesAnUnconfirmedSlot`; D `TestBeforePDFBlocksAnUnconfirmedSlot`; W «Сформувати PDF…» |
| AC-03 | P `TestPrintedStaysAsItWas` |
| AC-04 | P `TestStartPollRoundWhilePrintedFactsChange` |
| AC-05 | P `TestCastPollVote`; D `TestPollRound_MemberChangesOwnVote`, `TestPollRound_TallyListsMembersTimesAndTheInformalLabel`; W «the vote…» |
| AC-06 | D `TestPollTally_CarriesNoVerdict`, `TestPollRound_TallyListsMembersTimesAndTheInformalLabel` |
| AC-07 | P `TestCastPollVote`; D `TestPollRound_RefusesAVoteOnBehalfOfAnotherMember` |
| AC-08 | P `TestVoteWhileReturning`; N `TestVoteWhileFinishing`; D `TestPollRound_RefusesVotesOutsideReadyForVote` |
| AC-09 | N `TestFinishPollRound`; W «Завершити голосування»; E the first spec |
| AC-10 | N `TestFinishPollRound`, `TestFinishTwoAtOnce`, `TestFinishOneProtocolTwiceAtOnce` |
| AC-11 | N `TestRegisterStartIsLockedWhileANumberIsHeld`; `settings_endpoints_test.go` `TestSaveAssociationSettingsLocksTheStartAfterTheFirstNumber` |
| AC-12 | N `TestSetProtocolNumber`; W «готовий до підпису…» |
| AC-13 | N `TestSetProtocolNumber`, `TestConcurrentSetProtocolNumber`; story `NumberTaken` |
| AC-14 | N `TestSetProtocolDate`; E the first spec |
| AC-15 | N `TestSetProtocolDate`; story `DateDialogWithWarnings` |
| AC-16 | N `TestRenumbering`, `TestRenumberingOutOfOrder`; R «Перенумерувати за датами»; E «AC-117…» |
| AC-17 | N `TestRenumberingSwapAndChangedList`; R «Перенумерувати за датами» |
| AC-18 | P `TestReturnToDraft`; N `TestReturnReleasesTheNumber`; D `TestPollRound_ClosedRoundKeepsVotesUncounted` |
| AC-19 | P `TestNothingChangesWhileVoting`, `TestAWriterOfTheDraftLosesToTheVote`; N `TestFinishPollRound`; D `TestProtocol_StateActionMatrix` |
| AC-20 | P `TestReturnToDraft`; `protocol_drafts_test.go` `TestDeleteProtocolDraft`; W «deleting a чернетка (AC-44)» |
| AC-21 | P `TestStartPollRoundWhenSomethingFails`, `TestStartPollRoundTwiceAtOnce`; N `TestFinalPDFAllOrNothing`, `TestRenumberingThirdUploadFails`; W «a refusal whose control is gone from the page» |
| AC-22 | N `TestPDFOutlivesTheClient` |
| AC-23 | N `TestFinalPDFAuthorization`, `TestAdminOffTheBoardOnlyReadsProtocols`; stories `VotingAsAuditor`, `ReadyForSigningAsAuditor` |
| AC-24 | P `TestPollIsIsolatedBetweenAssociations`; N `TestNumbersAreEachAssociationsOwn` |
| AC-25 | P `TestStartPollRound`, `TestReturnToDraft`; story `ReturnedWithVoidPdf` |
| AC-26 | `in_words_test.go` `TestSumInWordsIsKept`; D `TestAmountsInWords`, `TestInWordsOnlyOnASum`, `TestInWordsOfAModel`; `computed.test.ts`, `tokens.test.ts` |

## Beyond the criteria

- Migration: `TestPrintCopyNumberMigrationKeepsPreviews`.
- Logs: P `TestPollLogsNoPersonalData`. Guard: `TestFinalPDFOperationsAreOutsideIO`.
- Layout: L `TestTypedTextPrintsLiterally`, `TestLongTextAndBigBoardRunOverPages`, `TestNoHeadingEndsAPage`, `TestLongWordsStayInside`.

## Results known from the PR

On `017ce49`: `mise run lint` passed, CI passed (core, web, load, e2e). A local `mise run test` was not green in one run: web tests exceeded a one-second wait on a loaded machine (PR #109, Checks). Nothing was run for this document.

## Gaps

- A closed page (AC-22) is tested for the preview and for a plain finish, not for a number, a date or a renumbering. [PD11](./tasks/PD11-close-review-leftovers.md) (PR #114, open) adds a finish that starts over.
- `TestProtocol_NumberIsReservedOnceAndSurvives` tested the replaced number rule; PD11 removed it.
- The p95 of PRD §6 has no load test. The real Google Drive and the real Gemini are not covered by any automatic test.

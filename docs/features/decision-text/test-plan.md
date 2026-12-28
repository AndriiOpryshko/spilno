---
status: Draft
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
feature_size: L
prd: "PRD.md"
retrospective: true
sources: [PR #105, PR #108, PR #111]
---

# Test plan — decision-text

> Written after the feature shipped, from the tests on `main` and [board-protocol test-plan](../board-protocol/test-plan.md) (US-17). The tests were read, not run, for this document.

Paths: Go tests under `services/core/internal/governance/`, web tests under `apps/web/src/features/governance/`. No test calls Google; the fake writer is `adapters/readerfake/writer.go`.

## AC → tests

| AC | Level | Test |
|---|---|---|
| AC-01 | integration, component, e2e | `item_proposals_test.go`: `TestProposalFromDocumentsCommentAndTemplate`; `protocols/proposal.test.tsx` «asking»; `us17-propose-texts.spec.ts` first test |
| AC-02 | integration, component | `TestProposalFromDocumentsCommentAndTemplate`, `TestWordingProposalID` (`decision_texts_test.go`); `proposal.test.tsx` «the proposal», «Повернути мій текст» |
| AC-03 | unit | `domain/proposal_test.go`: `TestCheckAnswerPieces`; `domain/proposal_tidy_test.go`: `TestCheckAnswerLostReferences`; `adapters/gemini/notation_test.go`: `TestParseText`, `TestLostReferencesInTheNotation` |
| AC-04 | unit, integration, component | `TestCheckAnswerSumCountsOnce`; `domain/computed_test.go`: `TestComputeSum`; `TestChangedSumOfAnotherText`; `protocols/computed.test.ts` |
| AC-05 | unit in Go and web, e2e | `TestComputeSum` and `computed.test.ts` over one table, `domain/testdata/computed_sums.json`; e2e first test |
| AC-06 | unit, component | `domain/typed_facts_test.go`: `TestTypedFacts`; `TestCheckAnswerBesideASum`, `TestCheckAnswerInvisibleCharacters`; `proposal.test.tsx` «the proposal» |
| AC-07 | integration, component, e2e | `TestApplyProposal`; `proposal.test.tsx` «several questions (AC-89)»; e2e second test |
| AC-08 | integration | `TestApplyIsAllOrNothing`, `TestApplyAfterAnUnlink`, `TestConcurrentApply` |
| AC-09 | integration, component, e2e | `decision_templates_test.go`: `TestDecisionTemplates`; `settings/decision-templates.test.tsx`; e2e first test |
| AC-10 | integration, unit, component | `TestDecisionTemplateLimit`, `TestDecisionTemplateInvalid`, `TestDecisionTemplateBasisDocument`, `TestConcurrentDecisionTemplateSaves`; `domain/decision_template_test.go`: `TestDecisionTemplateClean`; `decision-templates.test.tsx` «a template changed by somebody else» |
| AC-11 | integration, component | `TestProposalFromDocumentsCommentAndTemplate`; `proposal.test.tsx` «asking» |
| AC-12 | integration | `TestProposalRefusals`, `TestProposalAndReadingShareTheLimit` |
| AC-13 | integration, unit, component | `TestProposalFailures`; `app/proposals_test.go`: `TestProposalDocumentErrors`; `adapters/gemini/writer_test.go`: `TestWriteFailures`; `proposal.test.tsx` «asking» |
| AC-14 | integration | `TestProposalOutlivesTheClient`, `TestOneProposalAtATime`, `TestProposalAfterChanges` |
| AC-15 | integration, component | `TestProposalAfterChanges`; `proposal.test.tsx` «the proposal» |
| AC-16 | integration, component | `TestProposalIsScoped`, `TestDecisionTemplateRoles`, `TestDecisionTemplatesAreIsolatedBetweenAssociations`; `proposal.test.tsx` «rights (AC-94)» |
| AC-17 | integration, unit | `TestOrdersInTheInput`; `notation_test.go`: `TestBracesInTheDataStayData` |
| AC-18 | integration, unit, e2e | `decision_texts_test.go`: `TestThreeTexts`, `TestADocumentOfAnyTextStays`, `TestChangedSumOfAnotherText`; `proposal_migration_test.go`: `TestProposalMigrationsKeepTexts`; `domain/decision_text_test.go`: `TestBeforePDFOfThreeTexts`; e2e third test |
| AC-19 | integration, unit, component | `TestCounterpartyCode`, `TestReadingCounterpartyCode`; `domain/document_card_test.go`: `TestDocumentCardCounterpartyCode`; `documents/split-window.test.tsx` |
| AC-20 | integration, component, e2e | `TestProposalRefinement`; `domain/proposal_test.go`: `TestAddRound`; `proposal.test.tsx` «clarifying (AC-97)»; e2e first and second tests |
| AC-21 | integration | `TestRefinementKeepsTheTemplate` |
| AC-22 | integration, component | `TestProposalAfterChanges`; `proposal.test.tsx` «the proposal» |
| AC-23 | integration | `TestProposalLog`, `TestDecisionTemplatesLogNoText` |

What may leave to the model: `adapters/gemini/writer_test.go`: `TestWriteRequestHoldsOnlyWhatIsAllowed`.

## Quality of the texts

`adapters/gemini/propose_eval_test.go`: `TestProposeByHand` sends ten invented cases to the real model when a person sets `SPILNO_PROPOSE_EVAL_DIR` and a key; never in CI. CI runs the same checks on recorded answers: `TestProposeCasesPassWithRecordedAnswers`, `TestProposeFirstRunAnswers`, `TestProposeFlashRunAnswers`, `TestProposeChecksCatchBadAnswers`. Results: ADR-0023 «Facts of the hand run».

## Gaps

- AC-05: no test found that changes a template and then reads a text saved before; the areas are copied into the text (`domain/proposal.go`, `fragmentOf`).
- AC-16: the comment of `TestProposalIsScoped` names the адміністратор off the board, but the test covers only the ревізор, a former member and another ОСББ; the web test covers the адміністратор.
- AC-01: the 60 seconds are constants (55 + 4 s), not a measured test.
- Quality on real documents: not measured. Reading on `gemini-3.8-flash`: not measured.

---
id: DT5
title: "Ask Gemini for item texts and check its answer"
layer: domain
ao_layer: domain
context: governance
deps: [DT3]
acs: [AC-03, AC-04, AC-06, AC-17]
adrs: ["0021", "0023"]
errors: []
files_hint: [services/core/internal/governance/domain/proposal.go, services/core/internal/governance/domain/typed_facts.go, services/core/internal/governance/ports/writer.go, services/core/internal/governance/adapters/gemini/writer.go, services/core/internal/governance/adapters/gemini/writer_prompt.go, services/core/internal/governance/adapters/readerfake/writer.go, services/core/internal/governance/adapters/gemini/propose_eval_test.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, 82df45c, 1fd4a07]
updated_at: "2026-12-28"
---

# DT5 - Ask Gemini for item texts and check its answer

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-03, AC-04, AC-06, AC-17 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
The port, the request of the existing client, the fake, the check of references and the search of facts typed as text; ten invented cases for a check run by hand.

Commits: `82df45c`, `1fd4a07`.

## Definition of Done
- [x] Foreign documents and missing fields become «___» with a remark - `TestCheckAnswerPieces`.
- [x] Each typed fact with its origin - `TestTypedFacts`.
- [x] Only the allowed data leaves - `TestWriteRequestHoldsOnlyWhatIsAllowed`.
- [x] The ten cases can be passed - `TestProposeCasesPassWithRecordedAnswers`; spoiled answers are caught - `TestProposeChecksCatchBadAnswers`.

## Notes
The first answer format, a list of typed pieces, was replaced in DT10.

---
id: PD6
title: "Open the vote with a preview, vote, return"
layer: app
ao_layer: app
context: governance
deps: [PD3, PD4, PD5]
acs: [AC-01, AC-02, AC-03, AC-04, AC-05, AC-07, AC-08, AC-18, AC-20, AC-21, AC-22, AC-25]
errors: [governance.draft_incomplete, governance.settings_missing, governance.draft_revision_conflict, governance.poll_not_open, governance.vote_on_behalf, governance.transition_not_allowed, governance.protocol_not_deletable, governance.storage_unavailable]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD6 - Open the vote with a preview, vote, return

**Why.** Flows 1 and 2 of the [SAD](../sad.md#6-runtime-view). [ADR-0009](../../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md), [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** `Start` prints and uploads outside a transaction and records in one; `Vote`; `Return`. The upload and the record outlive the client. A чернетка that had a PDF or a round cannot be deleted.

**Files.** `services/core/internal/governance/app/poll.go`, `services/core/internal/governance/app/drafts.go`, `services/core/internal/governance/poll_test.go`

**Commits.** `8b70d43`, `e0992a6`, `1e439e4` (PR #109)

## Definition of Done

- [x] Opening and its refusals: `TestStartPollRound`, `TestStartPollRoundRefusesAnUnfinishedDraft`, `TestStartPollRoundWhilePrintedFactsChange`
- [x] Failures and a double press: `TestStartPollRoundWhenSomethingFails`, `TestStartPollRoundTwiceAtOnce`
- [x] Votes and return: `TestCastPollVote`, `TestReturnToDraft`, `TestVoteWhileReturning`
- [x] A closed page: `TestPDFOutlivesTheClient`; logs: `TestPollLogsNoPersonalData`

## Notes

`1e439e4` answers the review: before it the upload ran in the request's context and a lost connection could leave a file.

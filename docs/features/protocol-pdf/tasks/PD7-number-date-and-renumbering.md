---
id: PD7
title: "Finish the vote, change the number or the date, renumber"
layer: app
ao_layer: app
context: governance
deps: [PD6]
acs: [AC-09, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-19, AC-21, AC-22]
errors: [governance.poll_not_open, governance.protocol_number_taken, governance.renumbering_changed, governance.register_start_locked, governance.draft_revision_conflict, governance.transition_not_allowed, governance.protocol_locked, governance.storage_unavailable]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD7 - Finish the vote, change the number or the date, renumber

**Why.** Flow 3 of the [SAD](../sad.md#6-runtime-view): every numbered PDF goes one way. [ADR-0017](../../board-protocol/adr/0017-reserve-the-protocol-number-at-first-print-and-never-reuse-it.md), [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** The next number under the register's lock; one all-or-nothing path for finish, number, date and renumbering; warnings of a new date; the перший номер locked while a number is held.

**Files.** `services/core/internal/governance/app/final_pdf.go`, `services/core/internal/governance/app/numbers.go`, `services/core/internal/governance/app/settings.go`, `services/core/internal/governance/protocol_numbers_test.go`

**Commits.** `299c329`, `e0992a6`, `1fd8df8`, `1e439e4` (PR #109)

## Definition of Done

- [x] Finish: `TestFinishPollRound`, `TestFinishTwoAtOnce`, `TestFinishOneProtocolTwiceAtOnce`, `TestVoteWhileFinishing`
- [x] Number and date: `TestSetProtocolNumber`, `TestConcurrentSetProtocolNumber`, `TestSetProtocolDate`, `TestReturnReleasesTheNumber`
- [x] Renumbering: `TestRenumbering`, `TestRenumberingSwapAndChangedList`, `TestRenumberingThirdUploadFails`
- [x] Nothing half done: `TestFinalPDFAllOrNothing`

## Notes

`299c329` gave the number at creation and was replaced by `e0992a6`. `1fd8df8` fixed the counts shown as 0 after a finish, found by hand. Larger than a day; L is the largest size the checker knows.

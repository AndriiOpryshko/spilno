---
id: PD3
title: "Hold the states, the voted content and the sums in words"
layer: domain
ao_layer: domain
context: governance
deps: []
acs: [AC-02, AC-03, AC-06, AC-07, AC-08, AC-18, AC-19, AC-26]
errors: [governance.draft_incomplete, governance.settings_missing, governance.transition_not_allowed, governance.protocol_locked, governance.poll_not_open, governance.vote_on_behalf]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD3 - Hold the states, the voted content and the sums in words

**Why.** What may happen in which state, and what a PDF prints, are rules without a database. [ADR-0009](../../board-protocol/adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md), [ADR-0020](../../board-protocol/adr/0020-bind-values-in-the-decision-text-to-document-cards.md), [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** `FinishVote`, `Amend`, `ReturnToDraft`; `Printed` and its text pieces; sums in words with one table of examples shared with the web; an unconfirmed slot blocks the PDF; one full stop after an abbreviation.

**Files.** `services/core/internal/governance/domain/protocol.go`, `services/core/internal/governance/domain/poll.go`, `services/core/internal/governance/domain/printed.go`, `services/core/internal/governance/domain/print_text.go`, `services/core/internal/governance/domain/amount_words.go`, `services/core/internal/governance/domain/testdata/amounts_in_words.json`

**Commits.** `1d79621`, `8b70d43`, `e0992a6`, `8a68495`, `1e439e4` (PR #109)

## Definition of Done

- [x] Every state and action: `TestProtocol_StateActionMatrix`
- [x] No verdict of a vote: `TestPollTally_CarriesNoVerdict`
- [x] Words: `TestAmountsInWords`, `TestInWordsOnlyOnASum`, `TestInWordsOfAModel`
- [x] Text: `TestPieces`, `TestBeforePDFBlocksAnUnconfirmedSlot`, `TestFullStops`

## Notes

`MarkReadyForSigning` of the replaced rule was left in; see [PD11](./PD11-close-review-leftovers.md).

---
id: PD9
title: "Vote, number, date and renumbering on the pages"
layer: ui
ao_layer: web
context: governance
deps: [PD8]
acs: [AC-01, AC-02, AC-05, AC-06, AC-09, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-18, AC-20, AC-21, AC-23, AC-25, AC-26]
errors: [governance.draft_incomplete, governance.draft_revision_conflict, governance.poll_not_open, governance.protocol_number_taken, governance.renumbering_changed, governance.register_start_locked, governance.protocol_not_deletable, governance.storage_unavailable]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD9 - Vote, number, date and renumbering on the pages

**Why.** The member works on the protocol page and in the list «Протоколи». [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** The button with its reason, the PDF beside the votes, the finish and return dialogs, earlier PDFs, the number and date dialogs with warnings, the list of new numbers, «словами» at a sum.

**Files.** `apps/web/src/features/governance/protocols/poll.tsx`, `apps/web/src/features/governance/protocols/number-dialog.tsx`, `apps/web/src/features/governance/protocols/date-dialog.tsx`, `apps/web/src/features/governance/protocols/renumber.tsx`, `apps/web/src/features/governance/protocols/writes.tsx`, `apps/web/src/features/governance/protocols/protocol-page.tsx`, `apps/web/src/i18n/uk.ts`

**Commits.** `0b989fc`, `3e91c59`, `1d79621`, `e0992a6`, `643c1f6` (PR #109)

## Definition of Done

- [x] `protocol-page.test.tsx`: the button, the vote, «Завершити голосування», «готовий до підпису», kept refusals
- [x] `protocols.test.tsx`: «Перенумерувати за датами»
- [x] Stories of every state, among them `ReadyForSigning`, `DateDialogWithWarnings`, `NumberTaken`, `RenumberDialog`

## Notes

`643c1f6` answers the review: a refusal stays when its window closes, votes show their time, sums beside the PDF are the voted ones.

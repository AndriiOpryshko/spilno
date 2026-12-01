# Code review — PR #76 (T20, T10 settings, T22), 2026-12-01

`/code-review medium origin/main...HEAD` over commits db44148..d419939. Fix now = blocker-class only (review-loop rules).

| # | Finding | Severity | Resolution |
|---|---|---|---|
| 1 | addAgendaItemFromCase answers 500 for `governance.draft_revision_conflict` | important | Fixed: every 409 lifecycle code (protocol_locked, transition_not_allowed, draft_revision_conflict) maps to its problem |
| 2 | Two concurrent first settings saves can leave `next_number` at the other revision's start, locking the start for good | important | Fixed: the first save creates the register before locking it, and a revision is stamped with `clock_timestamp()` under the lock. Not reproduced by a test: the interleaving is too narrow to force over HTTP |
| 3 | createMeeting accepts a головуючий whose term does not cover the meeting date | important | Fixed: the chair's term must cover the meeting's Kyiv date; regression test with the previous голова |
| 4 | Adding a справа to a protocol out of draft is a 500 | important | Fixed: 409 `governance.transition_not_allowed` until T26/T28; regression test |
| 5 | A справа already on a signed protocol gets 409, on a draft a no-op 201 | nit | Dismissed: the lock check winning is intended; a signed protocol takes no request |
| 6 | listProtocols accepts a listMeetings cursor (shared cursor shape) | nit | Deferred: the same holds for every listing in the context (meetings, cases, roster); one change for all, not here |
| 7 | getProtocol reads documents per agenda item (N+1) | nit | Deferred: a protocol holds a handful of справи (15-20 protocols a year); revisit with the QG-4 read p95 |

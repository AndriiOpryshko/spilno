# Tracker - protocol-pdf

> Written after the feature shipped, from PR #109, its commits and PR #114. `retrospective: true`

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [PD1](./PD1-record-number-pdf-and-vote-rules.md) | Record the rules of the number, the PDF and the vote | docs | governance | Andrii Opryshko | L | - | AC-01, AC-09, AC-10, AC-18 | done |
| [PD2](./PD2-make-copy-number-optional.md) | Let a print copy have no number | migration | governance | Andrii Opryshko | S | - | AC-01 | done |
| [PD3](./PD3-domain-states-content-words.md) | Hold the states, the voted content and the sums in words | domain | governance | Andrii Opryshko | L | - | AC-02, AC-03, AC-06, AC-07, AC-08, AC-18, AC-19, AC-26 | done |
| [PD4](./PD4-lay-out-the-pdf.md) | Lay out a protocol as a PDF | infra (pdf) | governance | Andrii Opryshko | L | PD3 | AC-01, AC-06 | done |
| [PD5](./PD5-store-rounds-votes-copies.md) | Store rounds, votes, copies and numbers | sqlc | governance | Andrii Opryshko | M | PD2 | AC-05, AC-10, AC-13, AC-24, AC-25 | done |
| [PD6](./PD6-open-vote-and-return.md) | Open the vote with a preview, vote, return | app | governance | Andrii Opryshko | L | PD3, PD4, PD5 | AC-01, AC-02, AC-03, AC-04, AC-05, AC-07, AC-08, AC-18, AC-20, AC-21, AC-22, AC-25 | done |
| [PD7](./PD7-number-date-and-renumbering.md) | Finish the vote, change the number or the date, renumber | app | governance | Andrii Opryshko | L | PD6 | AC-09, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-19, AC-21, AC-22 | done |
| [PD8](./PD8-operations-and-guard.md) | Answer the nine operations | http | governance | Andrii Opryshko | L | PD6, PD7 | AC-01, AC-04, AC-07, AC-09, AC-13, AC-17, AC-21, AC-23, AC-24 | done |
| [PD9](./PD9-protocol-page-vote-and-dialogs.md) | Vote, number, date and renumbering on the pages | web | governance | Andrii Opryshko | L | PD8 | AC-01, AC-02, AC-05, AC-06, AC-09, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-18, AC-20, AC-21, AC-23, AC-25, AC-26 | done |
| [PD10](./PD10-walk-the-flow-in-browser.md) | Walk the whole path in the browser | e2e | governance | Andrii Opryshko | S | PD9 | AC-01, AC-09, AC-12, AC-14, AC-16, AC-18 | done |
| [PD11](./PD11-close-review-leftovers.md) | Close what the review of PR #109 left | web | governance | Andrii Opryshko | M | PD8 | AC-11, AC-21, AC-22 | in_progress |

**Total:** 11 tasks: 10 done with PR #109 (merged 2026-12-28), 1 in progress in PR #114. Sizes come from the size of the diff, not from hours.

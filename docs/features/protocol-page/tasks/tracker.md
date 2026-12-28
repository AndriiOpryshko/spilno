---
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #97"]
---

# Tracker - protocol-page

> Written after the feature shipped, from PR #97, its code and [board-protocol tracker](../../board-protocol/tasks/tracker.md) (T46).

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [PP1](./PP1-decision-text-rules.md) | Add the rules of a decision text on document cards | domain | governance | Andrii Opryshko | M | - | AC-08, AC-10, AC-11, AC-14, AC-15 | done |
| [PP2](./PP2-contract-and-tables.md) | Add the contract and the tables of the page | migration | governance | Andrii Opryshko | M | - | AC-07, AC-16 | done |
| [PP3](./PP3-page-use-cases.md) | Make and edit a protocol through the API | app | governance | Andrii Opryshko | L | PP1, PP2 | AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08, AC-09, AC-10, AC-11, AC-13, AC-14, AC-17, AC-18, AC-20 | done |
| [PP4](./PP4-start-from-protocols.md) | Start the work from the list of protocols | web | governance | Andrii Opryshko | L | PP3 | AC-01, AC-02, AC-16 | done |
| [PP5](./PP5-protocol-page-screen.md) | Show and edit a protocol on one page | web | governance | Andrii Opryshko | L | PP3 | AC-04, AC-05, AC-07, AC-08, AC-09, AC-13, AC-14, AC-18 | done |
| [PP6](./PP6-values-in-the-text.md) | Put values of document cards into the text | web | governance | Andrii Opryshko | L | PP5 | AC-08, AC-10, AC-11, AC-12, AC-15 | done |
| [PP7](./PP7-e2e-through-the-page.md) | Take the browser specs through the page | e2e | governance | Andrii Opryshko | M | PP4, PP6 | AC-01, AC-07, AC-08, AC-10, AC-11, AC-12, AC-13, AC-15, AC-16 | done |
| [PP8](./PP8-current-card-and-deletion.md) | Show the sum of the card at once, delete documents, confirm in one press | web | governance | Andrii Opryshko | L | PP3, PP6 | AC-10, AC-11, AC-12, AC-19 | done |
| [PP9](./PP9-review-fixes.md) | Close the races and the lost input found in review | web | governance | Andrii Opryshko | M | PP8 | AC-04, AC-08, AC-09, AC-10, AC-14 | done |
| [PP10](./PP10-parent-docs.md) | Record the page in the board-protocol documents | docs | governance | Andrii Opryshko | S | PP9 | - | done |

**Total:** 10 tasks, all merged with #97 on main as `4d38b44`.

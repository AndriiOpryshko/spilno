---
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #90", "PR #98", "PR #102"]
---

# Tracker - web-navigation

> Written after the feature shipped, from PR #90, PR #98, PR #102, their code and commits.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [WN1](./WN1-show-a-header-with-links-and-a.md) | Show a header with links and a way back outside an association | web | identity | Andrii Opryshko | M | - | AC-01, AC-02, AC-03 | done |
| [WN2](./WN2-open-the-association-menu-on-a-phone.md) | Open the association menu on a phone and link the brand to the entry page | web | governance | Andrii Opryshko | M | - | AC-04 | done |
| [WN3](./WN3-end-the-session-with-and-leave-nothing.md) | End the session with «Вийти» and leave nothing on the screen | web | identity | Andrii Opryshko | S | WN1, WN2 | AC-05, AC-06 | done |
| [WN4](./WN4-wait-for-fresh-memberships-before-leaving-the.md) | Wait for fresh memberships before leaving the entry page | web | identity | Andrii Opryshko | S | WN1 | AC-07 | done |
| [WN5](./WN5-gather-settings-and-the-s-section-in.md) | Gather settings, заявки and the оператор's section in one frame with tabs | web | identity | Andrii Opryshko | L | WN1, WN3 | AC-03, AC-09, AC-10 | done |
| [WN6](./WN6-keep-only-daily-work-in-the-association.md) | Keep only daily work in the association menu | web | governance | Andrii Opryshko | S | WN2, WN5 | AC-08 | done |
| [WN7](./WN7-close-the-gaps-found-in-the-review.md) | Close the gaps found in the review of the settings area | web | identity | Andrii Opryshko | M | WN4, WN5 | AC-02, AC-07, AC-11 | done |
| [WN8](./WN8-lead-the-e2e-suite-and-the-parent.md) | Lead the e2e suite and the parent test plan through the new places of the links | e2e | identity | Andrii Opryshko | S | WN5, WN6, WN7 | AC-08, AC-10 | done |
| [WN9](./WN9-make-open-pages-protocols-and-documents-and.md) | Make «Пошук і команди» open pages, protocols and documents and start a protocol | web | governance | Andrii Opryshko | M | WN6 | AC-12, AC-13, AC-14, AC-15 | done |

**Total:** 9 tasks (8 web, 1 e2e). Hours were not recorded.

---
retrospective: true
sources: ["PR #100", "PR #101", "PR #103"]
updated_at: "2026-12-28"
---

# Tracker - self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103. Every task is merged to main.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [SH1](./SH1-make-the-author-of-the-protocol-settings-optional.md) | Make the author of the protocol settings optional | migration | governance | Andrii Opryshko | S | - | AC-16 | done |
| [SH2](./SH2-decide-access-for-the-auditor-and-the-admin.md) | Decide access for the ревізор and the адміністратор | domain | identity | Andrii Opryshko | S | - | AC-07, AC-10, AC-13 | done |
| [SH3](./SH3-read-the-one-association-and-open-it-under-a-lock.md) | Read the one association and open it under a lock | sqlc | identity | Andrii Opryshko | M | SH1 | AC-02, AC-06, AC-19 | done |
| [SH4](./SH4-admit-the-roster-check-the-installation-at-start-open-by-the-command.md) | Admit the roster, check the installation at start, open by the command | app | identity | Andrii Opryshko | L | SH2, SH3 | AC-05, AC-08, AC-09, AC-14, AC-19, AC-22 | done |
| [SH5](./SH5-keep-the-auditor-off-the-board-and-save-settings-without-an-author.md) | Keep the ревізор off the board and save settings without an author | app | governance | Andrii Opryshko | M | SH1 | AC-11, AC-12, AC-16, AC-21 | done |
| [SH6](./SH6-expose-the-opening-the-correction-and-the-modes-over-the-api.md) | Expose the opening, the correction and the modes over the API | http | identity | Andrii Opryshko | L | SH4, SH5 | AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-10, AC-13, AC-17, AC-18, AC-20, AC-21 | done |
| [SH7](./SH7-show-one-association-viewonly-access-and-the-hint.md) | Show one ОСББ, view-only access and the hint | web | identity | Andrii Opryshko | L | SH6 | AC-09, AC-10, AC-11, AC-12, AC-13, AC-15, AC-20 | done |
| [SH8](./SH8-open-and-configure-the-association-in-the-browser.md) | Open and configure the ОСББ in the browser | web | identity | Andrii Opryshko | L | SH6, SH7 | AC-01, AC-02, AC-04, AC-06, AC-07, AC-16, AC-17, AC-18, AC-21 | done |
| [SH9](./SH9-run-the-default-mode-end-to-end-in-ci.md) | Run the default mode end to end in CI | e2e | identity | Andrii Opryshko | M | SH8 | AC-01, AC-06, AC-08, AC-09, AC-10, AC-16, AC-20 | done |
| [SH10](./SH10-describe-the-installation-and-record-the-decisions.md) | Describe the installation and record the decisions | docs | identity | Andrii Opryshko | M | SH9 | AC-05, AC-19 | done |

**Total:** 10 tasks, all done. Follow-up outside this folder: [T138](../../association-onboarding/tasks/T138-move-the-storage-to-another-account.md) (moving the storage), todo.

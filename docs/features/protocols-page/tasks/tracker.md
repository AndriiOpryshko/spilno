---
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110", "task-lead log protocols-page"]
---

# Tracker - protocols-page

> Written after the feature shipped, from PR #110. All tasks are merged (`4f8208e`).

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Commits | Status |
|---|---|---|---|---|---|---|---|---|---|
| [PG1](./PG1-search-the-protocol-list.md) | Search the protocol list like the реєстр | http | governance | Andrii Opryshko | L | - | AC-04, AC-05, AC-07, AC-08 | `a88d0a1` | done |
| [PG2](./PG2-one-page-with-two-tabs.md) | Keep protocols and their registry on one page | web | governance | Andrii Opryshko | L | PG1 | AC-01, AC-02, AC-03, AC-08, AC-09 | `640d3cf` | done |
| [PG3](./PG3-no-number-for-withdrawn.md) | Show no number for a withdrawn protocol | http | governance | Andrii Opryshko | M | PG1 | AC-12 | `5f0695a` | done |
| [PG4](./PG4-status-filter.md) | Filter the protocol list by status | web | governance | Andrii Opryshko | S | PG2 | AC-11 | `918863b` | done |
| [PG5](./PG5-compare-and-refuse-text.md) | Compare text in one form and refuse broken text | http | governance | Andrii Opryshko | M | PG1, PG3 | AC-05, AC-07, AC-08, AC-10 | `c96a0e6` | done |
| [PG6](./PG6-check-the-date-on-the-server.md) | Check the date of a new protocol on the server | web | governance | Andrii Opryshko | S | PG2, PG4 | AC-06 | `2a514a1` | done |
| [PG7](./PG7-keep-search-text-out-of-the-proxy-log.md) | Keep search text out of the proxy error log | wiring | infra | Andrii Opryshko | S | - | AC-10 | `2dfe4b4` | done |
| [PG8](./PG8-let-web-tests-end-cleanly.md) | Let web tests end after the last load | tests | web | Andrii Opryshko | S | - | - | `b27a739`, `2a2c695` | done |
| [PG9](./PG9-specify-in-board-protocol.md) | Specify the page in the parent documents | docs | governance | Andrii Opryshko | M | PG1, PG2, PG3, PG4, PG5, PG6, PG7 | AC-01, AC-12 | `26f863c`, `edd40c4`, `a0dae17` | done |

**Total:** 9 tasks. The merge of `main` into the branch (`2a37fb3`) is not a task.

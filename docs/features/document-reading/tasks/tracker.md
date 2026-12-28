---
retrospective: true
sources: ["PR #99"]
updated_at: "2026-12-28"
---

# Tracker - document-reading

> Written after the feature shipped, from PR #99, its code and board-protocol T47, ADR-0021, ADR-0022.

All tasks shipped in PR #99, merged 2026-12-27 (425bc77). Open checks are the unticked boxes of the task files and PRD §8.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| DR1 | [Store readings, their parts and the link from a card](./DR1-reading-tables.md) | migration | governance | Andrii Opryshko | M | - | AC-04, AC-07, AC-11 | done |
| DR2 | [Check what a model says like a hand-typed card](./DR2-proposal-checks.md) | domain | governance | Andrii Opryshko | M | - | AC-05, AC-10, AC-11, AC-12 | done |
| DR3 | [Read a file with Gemini behind a port](./DR3-gemini-adapter.md) | infra | governance | Andrii Opryshko | L | DR2 | AC-01, AC-06, AC-10, AC-11, AC-19 | done |
| DR4 | [Count and cut PDF pages in a bounded child process](./DR4-pdf-pages-adapter.md) | infra | governance | Andrii Opryshko | L | - | AC-12, AC-13 | done |
| DR5 | [Read a document and keep the answer as a proposal](./DR5-read-use-case.md) | app | governance | Andrii Opryshko | L | DR1, DR2 | AC-01, AC-02, AC-04, AC-06, AC-07, AC-08, AC-09, AC-15, AC-19 | done |
| DR6 | [Split a file into separate documents](./DR6-split-use-case.md) | app | governance | Andrii Opryshko | L | DR1, DR2, DR4, DR5 | AC-12, AC-13, AC-14, AC-15, AC-16, AC-19 | done |
| DR7 | [Serve reading and splitting over HTTP](./DR7-contract-and-handlers.md) | http | governance | Andrii Opryshko | M | DR5, DR6 | AC-06, AC-09, AC-13, AC-15, AC-16 | done |
| DR8 | [Fill the card form with a reading](./DR8-web-reading.md) | web | governance | Andrii Opryshko | L | DR7 | AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08 | done |
| DR9 | [Offer the split and confirm all new documents in one window](./DR9-web-split.md) | web | governance | Andrii Opryshko | L | DR7, DR8 | AC-11, AC-12, AC-13, AC-17, AC-18 | done |
| DR10 | [Walk reading and splitting in a browser](./DR10-e2e.md) | e2e | governance | Andrii Opryshko | M | DR8, DR9 | AC-01, AC-03, AC-05, AC-06, AC-08, AC-12, AC-13, AC-17 | done |

**Total:** 10 tasks (1 migration, 1 domain, 2 infra, 2 app, 1 http, 2 web, 1 e2e).

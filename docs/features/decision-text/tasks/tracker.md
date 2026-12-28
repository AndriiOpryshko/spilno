---
retrospective: true
sources: [PR #105, PR #108, PR #111]
updated_at: "2026-12-28"
---

# Tracker - decision-text

> Written after the feature shipped, from PR #105, #108 and #111. All tasks are on `main`; the running tracker was the parent's, [T48](../../board-protocol/tasks/tracker.md).

| # | Task | Layer | Context | Owner | Est | Blocked by | PR | Status |
|---|---|---|---|---|---|---|---|---|
| [DT1](./DT1-contract-and-tables.md) | Add the contract and tables of proposed texts, drop the conversation | migration | governance | Andrii Opryshko | L | - | #105 | done |
| [DT2](./DT2-counterparty-code.md) | Keep the counterparty's ЄДРПОУ on a document card | domain | governance | Andrii Opryshko | S | DT1 | #105 | done |
| [DT3](./DT3-three-texts-and-computed-sums.md) | Store three texts of an item and sums computed from cards | domain | governance | Andrii Opryshko | M | DT1 | #105 | done |
| [DT4](./DT4-decision-templates.md) | Keep decision templates of an association | app | governance | Andrii Opryshko | M | DT1, DT3 | #105 | done |
| [DT5](./DT5-gemini-writer-and-answer-check.md) | Ask Gemini for item texts and check its answer | domain | governance | Andrii Opryshko | L | DT3 | #105 | done |
| [DT6](./DT6-propose-reject-apply.md) | Propose, refine, reject and apply the texts of an item | app | governance | Andrii Opryshko | L | DT4, DT5 | #105 | done |
| [DT7](./DT7-web-three-texts.md) | Edit three texts of an item and the ЄДРПОУ in the web | web | governance | Andrii Opryshko | M | DT2, DT3 | #105 | done |
| [DT8](./DT8-web-templates-and-proposal.md) | Manage templates and show the proposal beside the person's text | web | governance | Andrii Opryshko | L | DT6, DT7 | #105 | done |
| [DT9](./DT9-review-and-first-hand-run.md) | Close what the review and the first hand run found | app | governance | Andrii Opryshko | L | DT6 | #108 | done |
| [DT10](./DT10-references-in-one-string.md) | Write a proposed text as one string with references | app | governance | Andrii Opryshko | L | DT9 | #111 | done |

**Total:** 10 tasks (1 migration, 3 domain, 4 app, 2 web). Person-days: N/A - not recorded.

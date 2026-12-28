---
retrospective: true
sources: ["PR #95", "PR #97"]
updated_at: "2026-12-28"
---

# Tracker - document-library

> Written after the feature shipped, from the commits of PR #95 (merge `1e5f1b1`) and PR #97 (merge `4d38b44`).

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status | Commits |
|---|---|---|---|---|---|---|---|---|---|
| [DL1](./DL1-plan-the-library.md) | Record the decision and the criteria of the document library | docs | governance | Andrii Opryshko | M | - | AC-01, AC-05, AC-10 | done | `247b007`, `4be4753` |
| [DL2](./DL2-migrate-documents-and-cards.md) | Make the справа of a document optional and add card revisions | migration | governance | Andrii Opryshko | M | - | AC-01, AC-04, AC-07 | done | `89ec46f`, `4a7e028` |
| [DL3](./DL3-add-operations-to-the-contract.md) | Add the library operations to the live contract | wiring | governance | Andrii Opryshko | M | - | AC-01, AC-07, AC-10, AC-14, AC-15 | done | `ab19e87` |
| [DL4](./DL4-model-the-card.md) | Model the card, its confirmations and the state of its sums | domain | governance | Andrii Opryshko | M | - | AC-05, AC-08, AC-10, AC-11 | done | `e96b632` |
| [DL5](./DL5-store-and-search-documents.md) | Store versions and cards, list and search the library | sqlc | governance | Andrii Opryshko | M | DL2, DL4 | AC-04, AC-13, AC-15 | done | `e96b632`, `dbfe7cc` |
| [DL6](./DL6-serve-the-library.md) | Serve the library: upload, versions, card and confirmation | app | governance | Andrii Opryshko | L | DL3, DL4, DL5 | AC-01, AC-02, AC-03, AC-05, AC-06, AC-07, AC-08, AC-10, AC-12, AC-13 | done | `e96b632`, `1fa71a0` |
| [DL7](./DL7-keep-the-file-on-an-unknown-commit.md) | Keep the uploaded file when the outcome of the commit is unknown | app | governance | Andrii Opryshko | M | DL6 | AC-20 | done | `e9d62cb` |
| [DL8](./DL8-build-the-library-and-card-screens.md) | Build the library and the card page | web | web | Andrii Opryshko | L | DL6 | AC-01, AC-02, AC-05, AC-07, AC-08, AC-11, AC-12, AC-15 | done | `e5778e2`, `4a7e028`, `b58f043`, `62244bd` |
| [DL9](./DL9-show-the-file-beside-the-card.md) | Show the file beside its card | web | web | Andrii Opryshko | S | DL8 | AC-16 | done | `e5778e2`, `07f656f`, `7702e73`, `0073a63`, `639adb8` |
| [DL10](./DL10-delete-documents-and-confirm-one-sum.md) | Delete a document and confirm the sums with one press | app | governance | Andrii Opryshko | L | DL7 | AC-06, AC-09, AC-10, AC-17, AC-18, AC-19 | done | `4e61e97`, `654abf2`, `f8bbe17` |

**Total:** 10 tasks (1 docs, 1 migration, 1 wiring, 1 domain, 1 sqlc, 3 app, 2 web), all done. Person-days: N/A - not recorded.

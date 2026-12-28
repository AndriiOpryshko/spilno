# Tracker - drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

States: `todo` · `in_progress` · `done`. `done` = marked finished in the task log and its tests exist; nothing is committed yet.

| # | Task | Layer | Context | Owner | Est | Blocked by | ACs | Status |
|---|---|---|---|---|---|---|---|---|
| [DM1](./DM1-specify-the-move.md) | Specify the move of the files to another account | docs | governance | Andrii Opryshko | M | - | AC-01, AC-04, AC-09 | in_progress |
| [DM2](./DM2-add-the-move-tables.md) | Add the tables of a move | migration | governance | Andrii Opryshko | S | - | AC-01, AC-09, AC-16 | done |
| [DM3](./DM3-store-the-copies.md) | Store the copies, the problems and the files left behind | sqlc | governance | Andrii Opryshko | M | DM2 | AC-05, AC-08, AC-09, AC-16 | done |
| [DM4](./DM4-copy-and-check-the-files.md) | Copy every file, check it and swap the ids | app | governance | Andrii Opryshko | L | DM3 | AC-06, AC-07, AC-08, AC-11, AC-15 | done |
| [DM5](./DM5-hold-the-storage.md) | Hold the storage in everything that reads or stores a file | app | governance | Andrii Opryshko | M | DM3 | AC-04, AC-14 | in_progress |
| [DM6](./DM6-run-the-move.md) | Propose, start, cancel and finish a move, and run it in the background | app | identity | Andrii Opryshko | L | DM2, DM4 | AC-01, AC-02, AC-03, AC-06, AC-07, AC-08, AC-10, AC-11, AC-13 | in_progress |
| [DM7](./DM7-serve-and-wire-the-move.md) | Serve the move over HTTP and wire the runner | http | identity | Andrii Opryshko | M | DM5, DM6 | AC-04, AC-05, AC-12 | in_progress |
| [DM8](./DM8-show-the-move.md) | Show the move in «Сховище» and on every page | web | identity | Andrii Opryshko | L | DM7 | AC-01, AC-03, AC-04, AC-05, AC-07, AC-08, AC-09, AC-10, AC-11, AC-12 | in_progress |
| [DM9](./DM9-server-integration-tests.md) | Prove the whole move against a fake Google with two accounts | e2e | identity | Andrii Opryshko | M | DM8 | AC-01, AC-06, AC-07, AC-12, AC-13 | todo |
| [DM10](./DM10-try-it-and-review.md) | Prepare the stand and the guide, and let the owner try real accounts | docs | identity | Andrii Opryshko | M | DM1, DM9 | AC-07, AC-15 | todo |

**Total:** 10 tasks: 3 done, 5 in progress, 2 to do.

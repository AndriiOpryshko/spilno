---
status: Draft
skill: plan-tests
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "12"
---

# Test plan — drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

Paths are on the branch. Tests were read, not run, for this document. «none yet» = no test in the snapshot. Go tests of the files are in
`services/core/internal/governance/file_moves_test.go` (fake storages, a real Postgres) unless another file is named; tests of
the connection are in `services/core/internal/identity/storage_moves_test.go` (over HTTP, the real runner, in-memory storages); web tests are in
`apps/web/src/features/identity/storage/storage-move.test.tsx`.

| AC | Server test | Web test | Gap |
|---|---|---|---|
| AC-01 | `TestStorageMoveProposalIsReplacedAndDropped`; `identity/storage_test.go` `TestStorageConnectionKeepsAnotherAccountAsAProposalWhileFilesExist` | «shows both addresses, the number and size of files, starts with the shown address and offers another account» | the refusal of a personal account as the new one |
| AC-02 | `identity/storage_test.go` `TestStorageConnectionAcceptsTheSameAccountOrAnotherWithoutFiles` | `storage-line.test.tsx`, «reconnecting, where one association is served» | - |
| AC-03 | `TestStorageMoveCopiesSwitchesAndRecords` (another address, a repeated start) | the test of AC-01 | - |
| AC-04 | `TestMovingRefusesWhatAddsOrRemovesAFile`, `TestMovingRefusesEveryProtocolPDF` | «the upload form during a move (AC-62)» | - |
| AC-05 | `TestStorageMoveCopiesSwitchesAndRecords` (the total), `TestMoveCopiesEveryFileIntoTheSameFoldersAndSwitches` (the counts) | «shows the progress on an accessible progressbar, says the page may be closed and offers no other consent»; «reads again every 3 s while running and stops when the move is over» | - |
| AC-06 | `TestMoveGoesOnAfterAFailureWithoutASecondCopy`; `TestStorageMoveSaysWhyItWaitsAndGoesOnAfterAReconnect`; `filestest/contract.go` «upload under a reserved id, and a taken id is refused» | - | a retry by itself after a pause, a restart of the server |
| AC-07 | `TestStorageMoveCopiesSwitchesAndRecords` (one connection, the new key alone), `TestMoveCopiesEveryFileIntoTheSameFoldersAndSwitches`, `TestDownloadResolvesTheStorageUnderTheLock` | «says the old folder may be deleted by hand» | the real Drive adapter between two accounts (`cmd/api`) |
| AC-08 | `TestStorageMoveLeftFilesStayListed`, `TestMoveLeavesUnreadableFilesForAPersonToAccept` | «lists the files with the reason and a link to the document», «checks again», «finishes without exactly the shown files, after a confirmation», «says the state changed and reads again when the list is no longer that one» | - |
| AC-09 | `TestStorageMoveLeftFilesStayListed`, `TestMoveLeavesUnreadableFilesForAPersonToAccept` | «warns not to delete the folder of an account that keeps a left file, letter case ignored», «keeps naming files left in an earlier account» | - |
| AC-10 | `TestStorageMoveCancelWinsOverACopyUnderWay` | «is cancelled by one press (AC-67)», «is cancelled only after a confirmation that names what stays (AC-67)» | - |
| AC-11 | `TestStorageMoveSaysWhyItWaitsAndGoesOnAfterAReconnect`, `TestMoveNamesWhyItStopped`; `gdrive/move_test.go` `TestDriveNamesTheCauseOfAnUnavailableStorage` | `storage-line.test.tsx` «says that only the old or the new account can be connected during a move (AC-68)» | - |
| AC-12 | `TestStorageMoveRightsAndIsolation`, `TestStorageMoveProposalIsReplacedAndDropped` (no move) | «shows a ревізор everything and no action (AC-69)», «shows a ревізор the list and no action» | the адміністратор off the board; the move of a вимкнене ОСББ waits |
| AC-13 | `TestStorageMoveCopiesSwitchesAndRecords`, `TestStorageMoveCancelWinsOverACopyUnderWay`, `TestStorageMoveLeftFilesStayListed` | none yet | the labels in the web history |
| AC-14 | `TestStorageMoveStartedDuringAnUploadRefusesIt`, `TestMoveStartedDuringAnUploadRefusesItAndRemovesTheFile`, `TestMovingRefusesEveryProtocolPDF` | - | - |
| AC-15 | `TestMoveLeavesSignedProtocolsAsTheyAre` | - | - |
| AC-16 | `TestStorageMoveRightsAndIsolation`, `TestMoveRowsAreInvisibleToAnotherAssociation` | - | - |

Also: `gdrive/move_test.go` `TestLocateStopsAtAFolderOfAPerson`; stories of every state in `storage-move.stories.tsx`.

**No browser spec:** the flow needs two Google accounts. **Real Google:** not run; the owner makes the trial by hand (the answer of
2026-12-28) and the log records no result. **Green:** `mise run lint`, `mise run test` and `mise run e2e` are not recorded as run on this branch.

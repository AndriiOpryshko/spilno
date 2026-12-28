---
status: Draft
owner: "Andrii Opryshko"
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #100", "PR #101", "PR #103"]
---

# Test plan — self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103 and the tests on main. The tests were confirmed to exist, not run for this document.

Paths: `api` = `services/core/cmd/api/installation_test.go`; `web` = `apps/web/src/features/identity/shell/self-hosted.test.tsx`; `storage` = `apps/web/src/features/identity/storage/storage-line.test.tsx`; `e2e` = `apps/web/e2e/self-hosted.spec.ts` (one scenario, run in CI against an empty database).

| AC | Go | Web and e2e |
|---|---|---|
| AC-01 | `api` `TestInstallationAdminOpensTheAssociation` | `web` «asks for the three values only, lets one sign out, opens and lands in the settings»; `e2e` |
| AC-02 | `api` `TestConcurrentOpeningsMakeOneAssociation`, `TestOpeningRefusedOverASeededRosterRow`, `TestOpeningRefusedOverSeveralAssociations` | `web` «leads into the association somebody opened meanwhile» |
| AC-03 | `api` `TestInstallationAdminOpensTheAssociation`, `TestHostedInstallationHasNoOpeningAndNoEditing` | `web` «leaves the page on %s» |
| AC-04 | `api` `TestInstallationAdminOpensTheAssociation`, `TestInstallationAssociationIsCorrected` | `web` «puts a 422 (code %s) at the fields» |
| AC-05 | `api` `TestOpenAssociationOfAnInstallation`; `cmd/api/open_association_test.go` `TestOpenAssociationSeatsTheOperatorAsHead`, `TestOpenAssociationLeavesNothingWhenRefused` | - |
| AC-06 | `api` `TestInstallationAssociationIsCorrected` | `web` «corrects the data, says so and renames the association in the header»; `e2e` |
| AC-07 | `api` `TestInstallationAssociationIsCorrected`, `TestHostedInstallationHasNoOpeningAndNoEditing` | `web` «gives the ревізор the same fields off and no button»; `e2e` |
| AC-08 | `api` `TestInstallationSignInAdmitsTheAdminAndTheRoster`, `TestAdmission`; `internal/identity/google_signin_test.go` `TestGoogleSignInAdmitsTheRoster` | `web` «`/` opens the only association»; `e2e` |
| AC-09 | the same tests; `TestGoogleSignInSendsAPersonNotAdmittedToNoAccess` | `web` «`/` sends anybody else without a membership to no-access»; `e2e` |
| AC-10 | `api` `TestInstallationRefusesEveryWriteOfAnAuditorAndTheAdmin`; `internal/identity/domain/access_test.go` `TestDecide_AuditorAndAdmin` | `web` «offers a ревізор none and says the access is view-only, without sending anything», «gives a ревізор the list with nothing to press»; `e2e` |
| AC-11 | `api` `TestInstallationPositionsAndAccess` | `web` «offers no ревізор as головуючий»; `e2e` |
| AC-12 | `api` `TestInstallationChangeOfPosition` | `web` «lets the admin off the board add a person with a position, sends it and words a refusal of it» |
| AC-13 | `api` `TestInstallationAdminOffTheBoard`, `TestInstallationRefusesEveryWriteOfAnAuditorAndTheAdmin`, `TestInstallationAdminOffTheBoardSavesTheSettings` | `web` «gives the board both, the ревізор neither, and the admin off the board everything but protocols and documents» |
| AC-14 | `api` `TestInstallationPositionsAndAccess` | - |
| AC-15 | - | `web` «on %s names their address and leads to the roster», «is not shown to %s» |
| AC-16 | `api` `TestInstallationAdminOffTheBoardSavesTheSettings`; `internal/platform/postgres/settings_author_migration_test.go` `TestSettingsAuthorMigrationKeepsRevisions` | `web` «lets the admin off the board save the protocol settings»; `e2e` |
| AC-17 | `internal/identity/storage_test.go` `TestStorageConnectionAcceptsTheSameAccountOrAnotherWithoutFiles`, `TestStorageConnectionRefusesAMemberSignInAddress`; `internal/platform/google/consent_test.go` `TestConsent_AuthURLOffersTheAccountChoiceWhenAsked` | `storage` «with files: %s offers the same start of the consent»; `e2e` (the same account) |
| AC-18 | `internal/identity/storage_test.go` `TestStorageConnectionRefusesAnotherAccountWhileFilesExist` | `storage` «tells why another account was refused while the files exist: names the connected account, says the files stay, links back to the card (AC-27b)» |
| AC-19 | `api` `TestRunRefusesSeveralAssociations`, `TestCheck`, `TestCheckOfADatabaseWithoutTables` | - |
| AC-20 | `api` `TestInstallationHasNoApplicationsAndNoBackOffice` | `web` «%s goes to no-access without calling its API»; `e2e` |
| AC-21 | `api` `TestHostedInstallationKeepsTheOldRules` | `web` «is only the protocol settings on a hosted installation», «neither shows nor sends a position on a hosted installation» |
| AC-22 | `cmd/api/dev_sign_in_test.go` `TestDevSignInIsRefusedOffLocalhost`; `internal/identity/dev_sign_in_origin_test.go` `TestDevSignInServesOnlyThisMachine` | - |

## Gaps

- The deploy that keeps the old version (AC-19) was tried by hand in PR #100 on a separate compose project; `scripts/deploy-vps.sh` has no test.
- Real Google sign-in, Drive and the account choice in this mode: not tried in PR #100 and #103.
- That `run()` asks for the account choice only in this mode is not tested (task-lead log, installation-setup/review.md).
- The race of an account change with the first upload has no test; the fix is T138.
- «The later save wins» (AC-06) is shown by two saves in a row, not by simultaneous ones.

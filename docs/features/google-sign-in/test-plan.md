---
status: Draft
retrospective: true
sources: ["PR #87", "PR #92", "PR #100"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
---

# Test plan — google-sign-in

> Written after the feature shipped, from PR #87, #92 and #100 and the tests on main. The names were checked with grep; the tests were not run for this document.

> **Inputs:** [PRD](./PRD.md) §5 · [sad.md](./sad.md) §6. The hosted browser specs are in the [parent plan](../association-onboarding/test-plan.md).

## Levels

| Level | How |
|---|---|
| Integration | the identity module over HTTP on a fresh database with the app role; Google is a local issuer that signs tokens (`fakeGoogle`) |
| Unit | settings of the providers, the consent link |
| Component | the password form, the header, the no-access page, with a stubbed `fetch` |
| E2E | the browser with the **development** sign-in; no e2e test goes through Google |

## AC → tests

Go paths are under `services/core/`, web paths under `apps/web/`; `GT` = `internal/identity/google_signin_test.go`,
`PT` = `internal/identity/password_signin_test.go`, `ST` = `internal/identity/signin_test.go`, `IT` = `cmd/api/installation_test.go`.

| AC | Tests |
|---|---|
| AC-01 | GT `TestGoogleSignInOpensASessionForTheAllowedAccount` |
| AC-02 | GT `TestGoogleSignInKeepsThePasswordAccount` |
| AC-03 | GT `TestGoogleSignInAdmitsTheRoster`; IT `TestInstallationSignInAdmitsTheAdminAndTheRoster`; `e2e/self-hosted.spec.ts` |
| AC-03b | IT `TestInstallationSignInAdmitsTheAdminAndTheRoster` (ended term, changed address); `internal/identity/middleware_test.go` `TestGuardRefusesEveryoneOffTheRoster` |
| AC-04 | GT `TestGoogleSignInSendsAPersonNotAdmittedToNoAccess`; `e2e/self-hosted.spec.ts` (a stranger); `src/features/identity/shell/shell.test.tsx` «renders «Немає доступу»…» |
| AC-04b | IT `TestAdmission` |
| AC-05 | GT `TestGoogleSignInRefusesEveryoneElse`; ST `TestUnverifiedAddressGetsNothing` |
| AC-06 | ST `TestSignInCallbackNeedsTheCookieOfItsState`; GT `TestGoogleSignInRefusesEveryoneElse` («another sign-in») |
| AC-07 | PT `TestPasswordSignInOpensAnOperatorSession`; `src/features/identity/shell/password-sign-in-page.test.tsx` |
| AC-08 | PT `TestPasswordSignInRefusesTheSameWay`; `password-sign-in-page.test.tsx` (401) |
| AC-08b | PT `TestPasswordSignInIsOffByDefault`; `password-sign-in-page.test.tsx` (501) |
| AC-09 | PT `TestChangingThePasswordEndsItsSessions` |
| AC-09b | GT `TestAllowingAnotherAccountEndsGoogleSessions` |
| AC-10 | **none** |
| AC-10b | PT `TestPasswordSignInProviderRefusesWeakSettings`, `TestPasswordSignInProviderAcceptsSafeOrigins`; GT `TestGoogleSignInRefusesUnsafeSettings` |
| AC-10c | `cmd/api/dev_sign_in_test.go` `TestDevSignInIsRefusedOffLocalhost`; `internal/identity/dev_sign_in_origin_test.go` `TestDevSignInServesOnlyThisMachine` |
| AC-11 | `internal/identity/storage_test.go` `TestStorageConnectionAcceptsOnlyTheAllowedPersonalAccount` |
| AC-11b | the same test; `TestStorageConnectionRefusesAMemberSignInAddress`; `src/features/identity/shell/page-states.test.tsx` «keeps the personal-account message for that refusal only» |
| AC-12 | `internal/platform/google/consent_test.go` `TestConsent_AC1_AuthURLAsksForOfflineConsentOnItsOwnFilesOnly`, `TestConsent_AC5_CompleteChecksTheGrantedScopes` |
| AC-13 | ST `TestSignInGivesAVerifiedPersonAnAccountAndSession`; `src/features/identity/shell/site-header.test.tsx` «signs out on a %i…» |
| AC-13b | ST `TestNoSessionIsRefused`; `src/features/identity/shell/page-states.test.tsx` «sends a 401 to sign-in» |

## Gaps

- AC-10: the refusals of two способи входу and of Google without its client in `cmd/api/main.go` have no test.
- AC-05: no test reads the log line of a refusal.
- AC-06: no test found for the 10-minute limit at this level; the replay, the foreign and the missing cookie are covered.
- AC-11: that `main.go` hands the адміністратор's address to the storage only with Google sign-in on is not tested.
- A cancelled Google sign-in (an answer without a code) has no test and no page (PRD §8).
- Real Google: by hand by the owner for PR #92; not tried for PR #100.

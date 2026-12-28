---
status: Draft
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
retrospective: true
sources: ["PR #97"]
---

# Test plan — protocol-page

> Written after the feature shipped, from PR #97, its code and [board-protocol test-plan](../board-protocol/test-plan.md). The
> tests below exist on `main`; each name was found by grep. They were not run for this document. PR #97 records a green CI on
> `9945443` (e2e 43 of 43) and local Go, 593 unit and 91 story tests.

Go files are under `services/core/internal/governance/`, web files under `apps/web/src/features/governance/`.

## Levels

| Level | Where |
|---|---|
| Unit (Go) | `domain/decision_text_test.go` |
| Integration (HTTP, real database, app role) | `protocol_page_test.go`, `protocol_concurrency_test.go`, `documents_delete_test.go`, `agenda_documents_migration_test.go` |
| Unit and component (web) | `protocols/tokens.test.ts`, `protocols/protocol-page.test.tsx`, `protocols/protocols.test.tsx` |
| Stories with a11y | `protocols/protocol-page.stories.tsx` |
| E2E through the UI | `apps/web/e2e/protocol-draft.spec.ts`: «US-15: from a new protocol…», «AC-66: a draft started from a справа…» |
| Load | none |

## AC coverage

| AC | Go | Web and e2e |
|---|---|---|
| AC-01 | `TestCreateProtocol` | `protocols.test.tsx` «creates from the date and the chair…», «says with a link that another open protocol has the date…», «says that the date could not be checked…»; e2e US-15 |
| AC-02 | `TestCreateProtocol` | `protocols.test.tsx` «names the missing settings with a link to them» |
| AC-03 | `TestCreateProtocol`, `TestUpdateProtocolMeeting` | `protocol-page.test.tsx` «shows a refused chair at that field and keeps what was chosen» |
| AC-04 | `TestUpdateProtocolMeeting`, `TestUpdateProtocolMeetingWhileACaseIsAdded` | `protocol-page.test.tsx` «keeps the chair who is also on the board of the new date…» |
| AC-05 | `TestAgendaItemsAreAddedAndDeleted` | `protocol-page.test.tsx` «numbers by order, adds an item and deletes one after a confirmation» |
| AC-06 | `TestAgendaItemsAreAddedAndDeleted` (a vote row on the item) | gap: no component test of this refusal was found |
| AC-07 | `TestLinkAgendaItemDocuments`, `TestLinkADocumentDeletedMeanwhile` | `protocol-page.test.tsx` «picks several from «Документи»…», «says that the uploaded document stayed in «Документи»…»; e2e US-15 |
| AC-08 | `TestSaveAgendaItemWording`, `TestCheckWording`, `TestParseFragments` | `tokens.test.ts`; `protocol-page.test.tsx` «inserts at the cursor…», «removes the whole value when an edit cuts into its token…»; e2e US-15 |
| AC-09 | `TestConcurrentProtocolChanges`, `TestProtocolReadWhileItChanges` | `protocol-page.test.tsx` «keeps what was typed when somebody else changed the protocol…», «never writes over somebody else’s wording…» |
| AC-10 | `TestAConfirmedSumFollowsIntoEveryDraft`, `TestCardValueMissing` | `protocol-page.test.tsx` «marks an unconfirmed sum in the text…»; e2e US-15 |
| AC-11 | `TestChangedAmounts`, `TestAConfirmedSumFollowsIntoEveryDraft` | `protocol-page.test.tsx` «says what each sum was and what it is now…»; e2e US-15 |
| AC-12 | `TestConfirmAllDocumentAmounts` | `protocol-page.test.tsx` «warns, says what the text shows…», «saves the whole card, confirms all sums at once…»; e2e US-15 |
| AC-13 | `TestUnlinkAgendaItemDocument`, `TestDocumentValuesInText` | `protocol-page.test.tsx` «refuses to remove a document whose value stands in the text…»; e2e US-15 |
| AC-14 | `TestBeforePDF` (unit and integration), `TestBeforePDFReportsAChairOffTheRoster` | `protocol-page.test.tsx` «words every kind with its item and document…» |
| AC-15 | `TestHasTypedAmount`, `TestBeforePDF` | `tokens.test.ts` «typed sums (AC-65)»; e2e US-15 |
| AC-16 | `TestOpenProtocolsKeepTheirDocuments` | `protocols.test.tsx` «the old addresses of «Справи» lead to «Документи»»; e2e AC-66 |
| AC-17 | `TestProtocolPageIsIsolatedBetweenAssociations`, `TestAdminOffTheBoardOnlyReadsProtocols` (#109); `internal/identity` `TestGuardMakesADisabledAssociationReadOnly` | `protocol-page.test.tsx` «a read refused with …» |
| AC-18 | `TestUpdateProtocolMeeting` (two states) | `protocol-page.test.tsx` «offers no change outside чернетка», «stays on the screen when the protocol leaves чернетка» |
| AC-19 | `TestDeleteDocumentRefusesADocumentInUse`, `TestConcurrentDeleteAndLink` | `documents/documents.test.tsx` «is off with the dates on a document that protocols use…» |
| AC-20 | `TestAddCaseDocumentRefusesAVersionOfAReplacedOne`, `TestLibraryNewVersion`, `TestConcurrentNewVersions` | - |

`TestProtocolPageLogsNoPersonalData` covers the logs (PRD §6.1).

## Gaps

- AC-06: no web test of the refusal was found.
- AC-18: the refusal out of чернетка was found tested only for the meeting; items, links and texts share the same guard (`DraftService.change`).
- Latency targets of PRD §6 have no recorded measurement.
- The «Зберегти» of the date window without a головуючий (PRD §8) has no test that says what is intended.

## Data strategy

A fresh migrated database per test, connected as the app role; two associations for isolation; a fake storage; made-up names
and `example.test` addresses.

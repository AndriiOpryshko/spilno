---
id: T23a
title: "Confirm, correct and add слоти рішення of a draft: rules, endpoints, web components"
layer: "ports"
deps: ["T20", "T22"]
acs: ["AC-21", "AC-22", "AC-28b"]
owner: "Andrii Opryshko"
estimate: "L"
status: "done"
---

# T23a — Confirm, correct and add слоти рішення of a draft

## Why

A draft can be opened (T22), but its слоти рішення cannot be touched: `confirmDecisionSlot`, `correctDecisionSlot` and
`addDecisionSlot` answer 501. Without them no amount, contractor or джерело коштів gets into a protocol. The tables,
the repository and the contract are in place. First slice of [T23](./T23-wording-slot-endpoints.md); wording and
fragments (T17) stay there.

## Behaviour

- **SL-1 confirm.** Any value the slot holds can be confirmed: the current one or an alternative beside it (AC-21,
  AC-22, AC-28b). The slot becomes `confirmed`; the confirmation keeps the person, the time and the revision.
- **SL-2 correct.** A person's own value is stored beside the earlier ones with origin `human` and its author, and is
  confirmed at once. No earlier value is lost.
- **SL-3 add.** A new slot of an agenda item, origin `human`, confirmed at once.
- **SL-4 order.** `values` is newest first in every answer that carries a protocol, as the contract says. Today it is
  oldest first.
- **SL-5 value rules.** Only the fields of the slot's kind are set:

  | Kind | Required | Optional |
  |---|---|---|
  | `amount` | `amount_kopiyky` above 0, `currency` | `source_document_id` |
  | `counterparty`, `funding_source`, `document_ref`, `votes`, `non_participation` | `text_value`, 1-500 characters, not only spaces | `source_document_id` |
  | `date` | `date_value` | `source_document_id` |
  | `term` | `date_value`, `date_end_value` not before it | `source_document_id` |
  | `person` | `person_member_id` | `source_document_id` |

  A `422` carries `governance.slot_value_invalid` and names every broken field at once. `source_document_id` must be a
  document of this protocol, `person_member_id` a roster entry of this association. A refused request writes nothing.
  A text over 500 characters or an unknown currency is refused earlier, by the shared request validator: that `422` has
  no code and names only what the validator found.
- **SL-6 refusals.** A stale `protocol_revision` is `409 governance.draft_revision_conflict`, a signed protocol
  `409 governance.protocol_locked`, any other state than чернетка `409 governance.transition_not_allowed` (returning to
  чернетка by an edit needs T26 and T28, as in `addAgendaItemFromCase`). An unknown protocol, item or slot, or one of
  another association, is `404`. A `slot_value_id` the slot does not hold is `422`. Every accepted change raises the
  revision by one.
- **SL-7 slot card.** Shows the kind, the status, the current value, the document and the quoted fragment. Other values
  are listed, each can be confirmed. Read-only outside чернетка.
- **SL-8 slot form.** One dialog adds a slot or corrects one, with the fields of the kind. Every field named by a `422`
  is marked at once. A revision conflict says the draft was changed and offers to reload it. Server `title` and
  `detail` are not shown, except the reason of a вимкнене ОСББ (`identity.association_disabled`).

Out of scope: wording and fragments, poll rounds, the assistant, documents that change later (AC-09), e2e specs.
No page shows the components yet: the draft page is [T37a](./T37a-ui-open-draft.md), built on another branch. They are
proven by unit tests and stories; mounting them is a follow-up.

## Contracts the owners agree between themselves

The plan fixes who decides, not the shape. The other side asks, nobody guesses.

| Contract | Decides | Consumes |
|---|---|---|
| Go input type and function that check a value for a kind, the error they return | rules-owner | core-owner |
| JSON pointers of the broken fields for each kind (what the form marks) | rules-owner | web-owner, core-owner |
| Which answer the web gets for a foreign document, person or value id | core-owner | web-owner |

## Task plan (file-disjoint)

The prefix of a subject selects the check of the `TaskCompleted` hook (`.claude/hooks/task-gate.sh`), so keep it.

| # | Subject | Owner | Files, nobody else touches them | Blocked by |
|---|---|---|---|---|
| 1 | `[rules] slot value rules per kind` | rules-owner | `services/core/internal/governance/domain/**`, `docs/features/board-protocol/contracts/openapi.yaml` | - |
| 2 | `[core] confirm a slot value` | core-owner | `services/core/internal/governance/**` except `domain/` | - |
| 3 | `[web] slot card` | web-owner | `apps/web/src/features/governance/slots/slot-card{,.test,.stories}.tsx`, `apps/web/src/i18n/uk.ts` | - |
| 4 | `[core] add and correct a slot` | core-owner | the files of task 2 | 1, 2 |
| 5 | `[web] slot form` | web-owner | `apps/web/src/features/governance/slots/slot-form{,.test,.stories}.tsx`, `apps/web/src/i18n/uk.ts` | 1, 3 |

- `domain/errors_test.go` ties every registry code to the feature contract: task 1 adds `governance.slot_value_invalid`
  to both. The live contract `services/core/api/openapi.yaml` already has the operations and is not changed, so nobody
  runs `mise run gen`. The generated hooks `useConfirmDecisionSlot`, `useCorrectDecisionSlot` and `useAddDecisionSlot`
  exist.
- Follow `app/drafts.go` (`AddFromCase`: guard, revision, save), `protocol_drafts_test.go` (test env) and
  `features/governance/roster/roster-form.tsx` (dialog, field errors, refusals).

## Working rules of both runs

- Write the failing test first.
- Commit locally, only the files of your own task, by path (`git add` new files by path, then
  `git commit -m ... -- <paths>`). No push, no pull request.
- Run the check of your own part before closing a task. Do not end a turn with a red check and a task in progress.

## Done

All five tasks are closed; `mise run lint`, `go test ./...` in `services/core`, `pnpm --filter @spilno/web test` and
`pnpm --filter @spilno/web test:stories` (run by the lead, once, it binds a fixed port) are green.

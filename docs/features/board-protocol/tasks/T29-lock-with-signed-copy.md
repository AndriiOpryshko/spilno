---
id: T29
title: "Lock with the signed scan and meeting facts, correct them, renumber signed protocols"
layer: "ports"
deps: ["T19", "T49"]
acs: ["AC-14", "AC-34", "AC-15", "AC-40", "AC-16", "AC-17", "AC-41", "AC-117", "AC-136", "AC-137", "AC-138", "AC-139", "AC-140", "AC-141", "AC-142", "AC-143", "AC-144"]
files_hint:
  - "services/core/migrations/"
  - "services/core/api/openapi.yaml"
  - "services/core/internal/governance/"
  - "apps/web/src/features/governance/protocols/"
  - "apps/web/src/features/governance/registry/"
  - "apps/web/src/features/governance/command-search.tsx"
  - "apps/web/src/i18n/uk.ts"
  - "apps/web/e2e/"
  - "docs/privacy.md"
owner: "Andrii Opryshko"
estimate: "L"
status: "todo"
---

# T29 — Lock with the signed scan and meeting facts, correct them, renumber signed protocols

> **Rewritten 2026-12-28** after the product owner's answers; the design is [ADR-0026](../adr/0026-correct-the-signed-copy-by-a-new-snapshot-and-keep-the-paper-number.md).

**Satisfies:** [PRD §5](../PRD.md) AC-14, AC-34, AC-15, AC-40, AC-16, AC-17, AC-41, AC-117, AC-136, AC-137, AC-138, AC-139, AC-140, AC-141, AC-142, AC-143, AC-144 · **Blocked by:** [T19](./T19-meeting-facts-snapshot-domain.md), [T49](./T49-protocol-number-pdf-and-vote.md)

## Decided by the product owner, 2026-12-28

- With the scan a person enters who was present and the votes for each item, from the paper. Nothing comes from the vote in spilno.
- The scan is one file from a scanner. Several photos put together into one PDF are not part of this.
- A wrong scan or wrong facts can be corrected with a reason; the earlier version stays in the history.
- While the scan is uploaded, the same Gemini model checks that it is of this protocol and warns when something differs.
- Renumbering includes signed protocols; spilno shows the new number and «на папері № …».

Assumptions: the date of a signed protocol does not change; its number changes only through «Перенумерувати за датами»,
not one by one; any current член правління may sign off and correct.

## What

- **Migrations** 46–51 of the [data model](../data-model.md): `replaces_snapshot_id`, its indexes, the old unique key dropped, `signed_copy_checks`.
- **Lock** (`lockProtocolWithSignedCopy`, now a 501 stub): facts and file checked, scan uploaded to the protocol's folder, then one
  transaction with the snapshot, the registry entries and підписаний. The snapshot is `poll_rounds.frozen` with the number
  and date of the current final PDF. The registry entry takes the counterparty and «Сума до сплати» from the card
  revision printed, so signing does not change what the protocol is found by.
- **Check** (`checkSignedCopy`): a new prompt and schema on the existing Gemini reader, the comparison in Go, a fake reader in tests and e2e.
  One trial with the real model on a scan needs the owner's permission.
- **Correction** (`correctSignedCopy`): a new snapshot in the chain; registry entries stay.
- **Reads**: `getSignedProtocol` from the current snapshot with `versions`; the current number from `protocols` in the registry,
  the list and the signed view. The test and e2e seeds write the new payload.
- **Renumbering** includes signed protocols: number and revision only, no PDF; Drive is not needed when only signed ones change.
- **Drive read-only** after the commit, best effort.
- **Web**: «Завантажити підписаний скан» on a protocol готовий до підпису (file, present, votes per item, corrections note), then the
  signed page; there «Виправити скан чи дані» and «Історія виправлень»; both numbers; the warning in the renumbering list.
- `docs/privacy.md`: what the scan and the facts hold and where they are kept, and that a chosen scan goes to Gemini.

## Not in this task

Withdrawal (T30), the nightly check (T32), reading votes and people from the scan by a model, checks of quorum or majority, notifications.

## Definition of Done

- [ ] Every AC has a test; the lock and a correction are all or nothing and one per version under concurrent requests; the fingerprint recomputed from the row equals the stored one; an earlier version is never changed; the current number and the paper number are both right after a renumbering; the facts are never pre-filled from the poll; the check of the scan warns about a wrong protocol, never blocks and stores no answer; only a board member acts; a second association sees nothing; no name, text, reason or note in the log; e2e covers finish, sign, correct, renumber.
- [ ] Migrations rehearsed on a copy of a database at the version of `main`
- [ ] `mise run lint`, `mise run test` and `mise run e2e` green

## Overlap with open work

#113 (T51) and #116 (T138) change the same contract, renumbering code and migrations: whoever merges second merges `main`
in and renumbers. After #116 an upload during a move answers `governance.storage_moving`, and moved copies are no longer read-only on Drive.

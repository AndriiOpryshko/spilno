---
id: T29
title: "Lock with the signed scan and meeting facts, and apply Drive restrictions"
layer: "ports"
deps: ["T19", "T49"]
acs: ["AC-14", "AC-34", "AC-15", "AC-40", "AC-16", "AC-17", "AC-41"]
files_hint:
  - "services/core/internal/governance/app/signing.go"
  - "services/core/internal/governance/adapters/postgres/meeting_facts.go"
  - "services/core/internal/governance/adapters/postgres/snapshots.go"
  - "services/core/internal/governance/adapters/postgres/queries/meeting_facts.sql"
  - "services/core/internal/governance/adapters/postgres/queries/snapshots.sql"
  - "services/core/internal/governance/adapters/http/signed_copy.go"
  - "services/core/internal/governance/jobs/apply_drive_restrictions.go"
owner: "Andrii Opryshko"
estimate: "L"
status: "todo"
---

# T29 — Lock with the signed scan and meeting facts, and apply Drive restrictions

> **Amended 2026-12-28** by [ADR-0024](../adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md): the scan is taken from готовий до підпису against the current `print_copies` row (the final PDF; its round is already closed). The snapshot is built from `poll_rounds.frozen` (requisites and texts as voted) with the protocol's number and the meeting date of the final PDF, which may have changed after the vote.
>
> **Open design point (2026-12-28):** the product owner was asked about renumbering a signed protocol and answered «ні, відмови не буде» (relayed). The signed snapshot and its fingerprint are append-only ([ADR-0007](../adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md)), so T29 has to decide how a signed number could change, or take the question back to the owner. Until then renumbering skips signed protocols.

## Why

[ADR-0018](../adr/0018-enter-meeting-facts-with-the-signed-scan-and-refuse-lock-without-them.md), [ADR-0007](../adr/0007-lock-protocols-as-fingerprinted-immutable-snapshots.md), [sad §6](../sad.md) Flows 5 and 6; meeting facts never pre-filled from the poll (AC-41).

**Satisfies:** [PRD §5](../PRD.md) AC-14, AC-34, AC-15, AC-40, AC-16, AC-17, AC-41 · **Blocked by:** [T19](./T19-meeting-facts-snapshot-domain.md), [T49](./T49-protocol-number-pdf-and-vote.md)

## What

- multipart scan + facts in one request; snapshot + registry entry insert; job sets Drive read-only.
- Ended term is refused by T11 middleware (AC-16) — covered by a test here.
- Added 2026-12-27 ([repo ADR 0009](../../../adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md)): the signed snapshot holds the association's name, ЄДРПОУ, address, phone, mail and bank account as printed on the signed copy, not as they are at the lock.
- Added 2026-12-28 ([T50](./T50-one-protocols-page.md)): a `registry_entries` row takes its amount from the card's «Сума до сплати» and its counterparty from the card, so signing does not change what the protocol is found by.

## Definition of Done

- [ ] The signed snapshot holds the association's name, ЄДРПОУ, address, phone, mail and bank account as printed on the signed copy.
- [ ] Acceptance: Handler tests show lockProtocolWithSignedCopy locks only from готовий до підпису (AC-40), refuses missing facts naming all (AC-34) or corrections without a note (AC-15), records author and time, writes one `signed` snapshot with fingerprint in the same tx and enqueues apply_drive_restrictions; any later change gets 409 `governance.protocol_locked` (AC-17).
- [ ] test: snapshot fingerprint recomputed from the row equals the stored one
- [ ] job test with fake Files: read-only set, idempotent
- [ ] `mise run lint` and `mise run test` green
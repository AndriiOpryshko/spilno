---
id: T20
title: "Persist the protocol aggregate with a revision guard"
layer: "infra"
deps: ["T03", "T16"]
acs: ["AC-29", "AC-05d", "AC-03"]
files_hint:
  - "services/core/internal/governance/adapters/postgres/protocols.go"
  - "services/core/internal/governance/adapters/postgres/queries/protocols.sql"
  - "services/core/internal/governance/adapters/postgres/queries/agenda_items.sql"
  - "services/core/internal/governance/adapters/postgres/queries/slots.sql"
  - "services/core/internal/governance/ports/protocols.go"
owner: "Andrii Opryshko"
estimate: "L"
status: "done"
---

# T20 — Persist the protocol aggregate with a revision guard

## Why

[ADR-0009](../adr/0009-track-draft-lifecycle-with-states-and-revision-numbers.md) (revision guard), [ADR-0015](../adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) (explicit association filter), [data-model.md](../data-model.md) §protocol aggregate and §Indexes.

**Satisfies:** [PRD §5](../PRD.md) AC-29, AC-05d, AC-03 · **Blocked by:** [T03](./T03-stage-case-protocol-migrations.md), [T16](./T16-agenda-slots-domain.md)

## What

- Repository port + Postgres adapter; `UPDATE … WHERE revision = $n` guard.
- Load query feeds getProtocol (meeting date, roster in force on that date, case documents — AC-03).

## Done as

- `ports.ProtocolRepository` stores `ports.ProtocolRecord` (the root, transitions, items → wordings, slots →
  values, confirmations), every row with its app-generated id. `Save` runs `UPDATE … WHERE revision = $expected`
  first and writes nothing on a miss (`governance.draft_revision_conflict`); then it inserts the rows not stored
  yet (`ON CONFLICT (id) DO NOTHING`, append-only) and sets every slot's status. `OpenForMeeting` serves AC-03c.
- Every query filters by `association_id` besides RLS (ADR-0015); the isolation test also runs as the owner,
  whom RLS does not cover. getProtocol's meeting date, roster in force and case documents come from the
  existing meeting, roster and case repositories in T22.

## Definition of Done

- [x] Acceptance: Integration tests on `testdb.New(t)` save and load a protocol with agenda items, slots, values and confirmations, reject a write with a stale revision as `governance.draft_revision_conflict`, record each transition and never return another association's rows.
- [x] integration tests incl. stale revision and second-association isolation
- [x] each sqlc query is served by an index named in [data-model.md](../data-model.md)
- [x] `mise run lint` and `mise run test` green

AC coverage: this task delivers the revision guard and the transitions behind AC-05d and AC-29; the observable
AC-05d (round closed, votes kept) is carried by T26, AC-29 rewording by T23, AC-03 reading by T22.

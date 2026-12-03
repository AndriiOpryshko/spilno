---
id: T10
title: "Serve settings and roster: use cases, Postgres repositories, handlers and CurrentMember"
layer: "ports"
deps: ["T02", "T06", "T07", "T09"]
acs: ["AC-42", "AC-02"]
files_hint:
  - "services/core/internal/governance/app/settings.go"
  - "services/core/internal/governance/app/roster.go"
  - "services/core/internal/governance/adapters/postgres/settings.go"
  - "services/core/internal/governance/adapters/postgres/board_members.go"
  - "services/core/internal/governance/adapters/postgres/queries/settings.sql"
  - "services/core/internal/governance/adapters/postgres/queries/board_members.sql"
  - "services/core/internal/governance/adapters/http/settings.go"
  - "services/core/internal/governance/adapters/http/board_members.go"
  - "services/core/internal/governance/module.go"
owner: "Andrii Opryshko"
estimate: "L"
status: "done"
---

# T10 — Serve settings and roster: use cases, Postgres repositories, handlers and CurrentMember

## Why

[sad §6 Flow 12](../sad.md); [ADR-0015](../adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md) (every query filters by `association_id`); `CurrentMember(ctx, email, date)` is what identity asks ([sad §5](../sad.md) context interactions).

**Satisfies:** [PRD §5](../PRD.md) AC-42, AC-02 · **Blocked by:** [T02](./T02-stage-roster-settings-migrations.md), [T06](./T06-problem-codes-registry.md), [T07](./T07-merge-contract-identity-skeleton.md), [T09](./T09-settings-roster-domain.md)

## What

- Use cases, sqlc queries and repositories for settings revisions and roster entries (+ `board_member_revisions`).
- Handlers replacing the T07 stubs; `module.go` exposes `CurrentMember`.

## Definition of Done

- [x] Acceptance: Handler tests show getAssociationSettings / saveAssociationSettings / list/create/updateBoardMember return the contract shapes, 422 `governance.settings_invalid` / `governance.roster_entry_invalid` name every field (AC-02), and 409 `governance.register_start_locked` after the first number.
- [x] integration tests on `testdb.New(t)` for each operation incl. AC-02 and AC-42 errors
- [x] isolation test: rows of a second association are never returned ([ADR-0015](../adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md))
- [x] `CurrentMember` returns the person only when a term covers the date
- [x] `mise run lint` and `mise run test` green

## Status (2026-11-17)

The roster half is done by association-onboarding [T62](../../association-onboarding/tasks/T62-serve-roster-endpoints.md) (commit `8feed5e`):
`listBoardMembers`, `createBoardMember` and `updateBoardMember` with their handler and integration tests
(`services/core/internal/governance/roster_endpoints_test.go`: contract shapes, every broken field named with
`governance.roster_entry_invalid`, a person off the roster, a вимкнене ОСББ, a second association), and
`CurrentMember` in `module.go`.

Left here: `getAssociationSettings` and `saveAssociationSettings` (still 501 stubs in `adapters/http/stubs.go`),
their repository and queries, 422 `governance.settings_invalid`, and 409 `governance.register_start_locked`
after the first number (AC-42).


## Status (2026-12-01)

Done. `getAssociationSettings` and `saveAssociationSettings` (`app/settings.go`, `adapters/http/settings.go`,
`adapters/postgres/settings.go`, `queries/settings.sql`) replace the 501 stubs. A save validates every setting at
once (blank or zero is `governance.settings_invalid` too), takes the `protocol_registers` row lock, and refuses a
new start number with 409 `governance.register_start_locked` once `next_number` has moved from the start (ADR-0017);
while no number is issued the register follows the start. Reading before any save answers 409
`governance.settings_missing` naming every setting. Handler tests: `settings_endpoints_test.go` (AC-42, the lock,
a second association).

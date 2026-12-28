---
id: PD5
title: "Store rounds, votes, copies and numbers"
layer: infra
ao_layer: sqlc
context: governance
deps: [PD2]
acs: [AC-05, AC-10, AC-13, AC-24, AC-25]
errors: [governance.draft_revision_conflict, governance.protocol_number_taken]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD5 - Store rounds, votes, copies and numbers

**Why.** The tables existed without a writer. [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md), [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** Inserts and lists of rounds, votes and copies; holding, locking and guarded update of a protocol; the largest held number; clearing numbers before new ones are set.

**Files.** `services/core/internal/governance/adapters/postgres/polls.go`, `services/core/internal/governance/adapters/postgres/queries/polls.sql`, `services/core/internal/governance/adapters/postgres/queries/protocols.sql`, `services/core/internal/governance/adapters/postgres/queries/settings.sql`

**Commits.** `299c329`, `8b70d43`, `e0992a6`, `1e439e4` (PR #109)

## Definition of Done

- [x] Every query filters by `association_id`; another association sees nothing: `TestPollIsIsolatedBetweenAssociations`, `TestNumbersAreEachAssociationsOwn`
- [x] A draft writer that waited for the vote loses: `TestAWriterOfTheDraftLosesToTheVote`

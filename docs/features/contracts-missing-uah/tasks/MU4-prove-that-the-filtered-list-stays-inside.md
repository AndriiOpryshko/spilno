---
id: MU4
title: "Prove that the filtered list stays inside its association"
layer: tests
ao_layer: e2e
context: finance
deps: [MU3]
acs: [AC-04]
adrs: ["association-onboarding/0002", "association-onboarding/0003"]
errors: [identity.not_current_member, identity.association_disabled]
files_hint: ["services/core/internal/finance/list_missing_uah_isolation_test.go"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #71"]
---

# MU4 - Prove that the filtered list stays inside its association

> Written after the feature shipped, from PR #71. Commits: `0f347b3`, `1359725`.

## Why

The first version of the test passed on the query's own filter alone, so a dropped database policy would go unnoticed (review finding). [PRD](../PRD.md) AC-04; [SAD](../sad.md) §6. [association-onboarding ADR-0002](../../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md), [association-onboarding ADR-0003](../../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md).

## What

An integration test over `testdb.NewTwoAssociations`; the last check reads with no association filter.

## Definition of Done

- [x] `TestListContractsMissingUahEquivalentIsScopedToTheAssociation`: A sees only its own, B answers `identity.not_current_member`, the policy hides B's row on its own.

## Notes

The layer is `tests`; `e2e` is only the nearest `ao_layer` the checker knows. It is a Go integration test. `identity.association_disabled` comes from the shared guard and has no test with this filter.

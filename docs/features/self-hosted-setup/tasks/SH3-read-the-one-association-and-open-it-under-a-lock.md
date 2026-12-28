---
id: SH3
title: "Read the one association and open it under a lock"
layer: infra
ao_layer: sqlc
context: identity
deps: [SH1]
acs: [AC-02, AC-06, AC-19]
adrs: ["0007", "0008"]
errors: [identity.association_already_connected]
files_hint: [services/core/internal/identity/adapters/postgres/queries/associations.sql, services/core/internal/identity/adapters/postgres/open_association.go, services/core/internal/identity/open_association.go, services/core/internal/identity/installation.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #103"]
updated_at: "2026-12-28"
---

# SH3 - Read the one association and open it under a lock

> Written after the work, from PR #100, #103. Commits: `5fe061a`, `b1d5c94`, `17ad188`.

## Why

Two simultaneous openings could make two associations, which PR #100 had left as a known limit. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-02, AC-06, AC-19 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

`SoleAssociationCandidates`, `LockOpening`, `AssociationExists` and `UpdateAssociation`; `Associations.Open` locks and checks again; one error now means «an association exists».

## Definition of Done

- [x] One of four simultaneous openings succeeds: `TestConcurrentOpeningsMakeOneAssociation`.
- [x] The seeded row with board members counts: `TestOpeningRefusedOverASeededRosterRow`.
- [x] A correction touches no other row: `TestInstallationAssociationIsCorrected`.

## Notes

The dependency on SH1 is only the layer order of the checker; the queries do not use that column.

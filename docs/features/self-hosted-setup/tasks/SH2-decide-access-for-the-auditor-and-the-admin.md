---
id: SH2
title: "Decide access for the ревізор and the адміністратор"
layer: domain
ao_layer: domain
context: identity
deps: []
acs: [AC-07, AC-10, AC-13]
adrs: ["0007", "0008"]
errors: [identity.board_only, identity.not_current_member, identity.association_disabled]
files_hint: [services/core/internal/identity/domain/access.go, services/core/internal/identity/domain/access_test.go, services/core/internal/identity/domain/errors.go]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #103"]
updated_at: "2026-12-28"
---

# SH2 - Decide access for the ревізор and the адміністратор

> Written after the work, from PR #100, #103. Commits: `5fe061a`, `b1d5c94`.

## Why

One place must say who may change what ([SAD §4](../sad.md), pillar 2). **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-07, AC-10, AC-13 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

`domain.Decide` takes the посада and the адміністратор: the ревізор reads, the адміністратор off the board runs only named operations. PR #103 added the settings and the association's data to them.

## Definition of Done

- [x] Each role has its verdict: `TestDecide_AuditorAndAdmin`.
- [x] A вимкнене ОСББ refuses the адміністратор too: the last row of the same test.

## Notes

PR #106 added the requisites and the fund to the list.

---
id: SH10
title: "Describe the installation and record the decisions"
layer: docs
ao_layer: docs
context: identity
deps: [SH9]
acs: [AC-05, AC-19]
adrs: ["0007", "0008"]
errors: []
files_hint: [docs/self-hosting.md, docs/adr/0007-one-association-per-installation-by-default.md, docs/adr/0008-the-admin-configures-the-installation-in-the-browser.md, infra/vps/.env.example, scripts/deploy-vps.sh]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #103"]
updated_at: "2026-12-28"
---

# SH10 - Describe the installation and record the decisions

> Written after the work, from PR #100, #103. Commits: `3dc906b`, `f12fd23`, `f483d98`, `1452c30`, `1f81eb4`.

## Why

A person from an ОСББ installs spilno by the guide alone. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-05, AC-19 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

`docs/self-hosting.md`, repo ADR 0007 and 0008, notes in the parents' documents, the settings file example; the deploy script asks `api check` first.

## Definition of Done

- [x] A first install, a refused second association, a refused upgrade and the way back were run on a separate compose project (PR #100, Checks).
- [x] Both ADRs are accepted and linked from the parents.

## Notes

PR #101 also changed one step of the guide (afbc26f).

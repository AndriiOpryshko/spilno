---
id: AR10
title: "Record the decision and update the docs"
layer: docs
ao_layer: docs
context: identity
deps: [AR8, AR9]
acs: []
adrs: ["0009"]
errors: []
files_hint: ["docs/adr/0009-keep-the-associations-requisites-in-identity-and-its-fund-in-finance.md", "docs/features/association-onboarding/", "docs/features/contract-uah-equivalent/", "docs/features/board-protocol/", "docs/privacy.md", "docs/self-hosting.md"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["5203fa1", "0d23ba6", "a9edbc8", "f6bb358", "41fc2aa", "1c84c06"]
---

# AR10 - Record the decision and update the docs

## Why

The parent features hold the running record. Satisfies no AC of its own of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- Repo ADR 0009; US-11 with AC-34..AC-49; AC-12 of contract-uah-equivalent; AC-98 of board-protocol.
- The print requirement in the Definition of Done of board-protocol T27–T29.
- Privacy and self-hosting pages.

Commits: `5203fa1`, `0d23ba6`, `a9edbc8`, `f6bb358`, `41fc2aa`, `1c84c06`.

## Definition of Done

- [x] The named documents are on main (the commits).
- [x] `mise run lint` ticked in PR #106 and #107.

---
id: DT9
title: "Close what the review and the first hand run found"
layer: app
ao_layer: app
context: governance
deps: [DT6]
acs: [AC-01, AC-02, AC-04, AC-06, AC-20]
adrs: ["0021", "0023"]
errors: []
files_hint: [services/core/internal/governance/domain/proposal_tidy.go, services/core/internal/governance/domain/proposal.go, services/core/internal/governance/domain/typed_facts.go, services/core/internal/governance/app/proposals.go, apps/web/src/features/governance/protocols/agenda-item.tsx, apps/web/src/features/governance/protocols/proposal.tsx, services/core/internal/platform/config/config.go]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #108, a4dee3e, 541fa38, 22beb23, 80e6ae3, 94da201, c7ea1cc, 0412563, da28204]
updated_at: "2026-12-28"
---

# DT9 - Close what the review and the first hand run found

> Written after the feature shipped, from PR #108, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-01, AC-02, AC-04, AC-06, AC-20 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
Review after #105: a multiplier beside a sum and money counted twice passed unnoticed; a refinement could change the template; the person's own text and answers could be lost; several питання listed no documents. Hand run: badly joined texts, now mended in code. The default model becomes `gemini-3.8-flash`.
Commits: `a4dee3e`, `541fa38`, `22beb23`, `80e6ae3`, `94da201`, `c7ea1cc`, `0412563`, `da28204`.

## Definition of Done
- [x] `TestCheckAnswerBesideASum`, `TestCheckAnswerSumCountsOnce`, `TestCheckAnswerTidies`.
- [x] The template is kept - `TestRefinementKeepsTheTemplate`.
- [x] A database error is not «deleted» - `TestProposalDocumentErrors`.
- [x] The own text comes back - `proposal.test.tsx` «Повернути мій текст».
- [x] CI green on da28204 (PR #108).
- [ ] Reading a document on `gemini-3.8-flash`: not measured (PR #108).

## Notes
The web part followed DT8 in time; the edge is left out because the checker allows no app task after a web one.

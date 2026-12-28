---
id: DT10
title: "Write a proposed text as one string with references"
layer: app
ao_layer: app
context: governance
deps: [DT9]
acs: [AC-03, AC-06, AC-13, AC-21]
adrs: ["0021", "0023"]
errors: [governance.reading_timeout]
files_hint: [services/core/internal/governance/adapters/gemini/notation.go, services/core/internal/governance/adapters/gemini/reader.go, services/core/internal/governance/adapters/gemini/writer_prompt.go, services/core/internal/governance/domain/proposal_tidy.go, services/core/internal/governance/domain/typed_facts.go, services/core/internal/governance/app/proposals.go, apps/web/src/features/governance/protocols/agenda-item.tsx]
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #111, 4370015, aa1d765, bc11a05, fab0b6a, 764cc2e, 82a00fa]
updated_at: "2026-12-28"
---

# DT10 - Write a proposed text as one string with references

> Written after the feature shipped, from PR #111, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-03, AC-06, AC-13, AC-21 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0021](../../board-protocol/adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md), [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md).

## What
In 2 of 10 answers value pieces came without document and field, so a text is now one string with `{D1.total}` and a strict parser. A time-out has its own code. Eight reviewers of #108 and #111 found no blocker; the important findings are fixed here.
Commits: `4370015`, `aa1d765`, `bc11a05`, `fab0b6a`, `764cc2e`, `82a00fa`.

## Definition of Done
- [x] Notation - `TestParseText`, `TestFormatText`, `TestLostReferencesInTheNotation`, `TestBracesInTheDataStayData`.
- [x] Hidden characters and long answers - `TestCheckAnswerInvisibleCharacters`, `TestLongAnswers`.
- [x] No other building's share - `TestRefinementKeepsTheTemplate`.
- [x] Hand run 8 of 10, both misses of the check itself - ADR-0023; the answers are kept in `TestProposeFlashRunAnswers`.
- [x] Lint, test and CI with e2e green on 82a00fa (PR #111).
- [ ] Seven minor points of the second review round, listed in PR #111.

## Notes
`a4bdf0a` of the same PR mends an unrelated test of the entry page.

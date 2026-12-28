---
id: PD1
title: "Record the rules of the number, the PDF and the vote"
layer: docs
ao_layer: docs
context: governance
deps: []
acs: [AC-01, AC-09, AC-10, AC-18]
errors: []
est: L
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD1 - Record the rules of the number, the PDF and the vote

**Why.** The rules had to be agreed before the code and changed once after the owner tried the first build. [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** ADR-0024 with amendments of 0009, 0011, 0013, 0017, 0020 and 0023; parent US-18 with AC-100–AC-106, then AC-115–AC-118 for the second round; T49; the PDF in `privacy.md`.

**Files.** `docs/features/board-protocol/PRD.md`, `docs/features/board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md`, `docs/features/board-protocol/tasks/T49-protocol-number-pdf-and-vote.md`, `docs/privacy.md`

**Commits.** `96e1685`, `89fe968`, `6e0779b` (PR #109)

## Definition of Done

- [x] The number rule, the two PDFs, the date and the renumbering are in the parent PRD and ADR-0024 (`6e0779b`)
- [x] The personal data in the PDF is named in `docs/privacy.md`

## Notes

The spec of the first build (number at creation, one PDF) was replaced by `6e0779b`.

---
id: PD10
title: "Walk the whole path in the browser"
layer: tests
ao_layer: e2e
context: governance
deps: [PD9]
acs: [AC-01, AC-09, AC-12, AC-14, AC-16, AC-18]
errors: []
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
updated_at: "2026-12-28"
---

# PD10 - Walk the whole path in the browser

**Why.** The states meet only in the running system. [ADR-0024](../../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md).

**What.** Two specs with fake storage: preview, vote, finish, number, date, return, second preview; and renumbering.

**Files.** `apps/web/e2e/protocol-draft.spec.ts`

**Commits.** `ea13aec`, `2770b6b` (PR #109)

## Definition of Done

- [x] «AC-100–AC-103, AC-115, AC-116: preview and vote without a number…»
- [x] «AC-117: protocols numbered against their dates are renumbered…»
- [x] CI e2e passed on `017ce49` (PR #109, Checks)

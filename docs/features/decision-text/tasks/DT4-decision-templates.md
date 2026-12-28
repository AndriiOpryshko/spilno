---
id: DT4
title: "Keep decision templates of an association"
layer: app
ao_layer: app
context: governance
deps: [DT1, DT3]
acs: [AC-09, AC-10, AC-16]
adrs: ["0023", "0015"]
errors: [governance.template_conflict, governance.template_limit_reached, governance.document_in_use, identity.board_only, identity.not_current_member]
files_hint: [services/core/internal/governance/app/templates.go, services/core/internal/governance/domain/decision_template.go, services/core/internal/governance/ports/templates.go, services/core/internal/governance/adapters/postgres/templates.go, services/core/internal/governance/adapters/postgres/queries/decision_templates.sql, services/core/internal/governance/adapters/http/templates.go]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: [PR #105, d16caa0]
updated_at: "2026-12-28"
---

# DT4 - Keep decision templates of an association

> Written after the feature shipped, from PR #105, its code and [T48](../../board-protocol/tasks/T48-gemini-proposes-the-item-texts.md).

## Why
AC-09, AC-10, AC-16 of the [PRD](../PRD.md#5-acceptance-criteria); [ADR-0023](../../board-protocol/adr/0023-propose-the-item-texts-from-documents-comment-and-template.md), [ADR-0015](../../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md).

## What
Four operations, a revision guard, at most 20 under a lock; the basis document cannot be deleted or split while a template names it.

Commits: `d16caa0`.

## Definition of Done
- [x] Limit of 20, also when created at once - `TestDecisionTemplateLimit`.
- [x] Stale change refused - `TestDecisionTemplates`, `TestConcurrentDecisionTemplateSaves`.
- [x] Basis document held - `TestDecisionTemplateBasisDocument`, `TestDecisionTemplateBasisIsNotSplit`, `TestConcurrentDeleteAndTemplate`.
- [x] Isolation and roles - `TestDecisionTemplatesAreIsolatedBetweenAssociations`, `TestDecisionTemplateRoles`.

## Notes
PR #112 later records each change of a template in the history.

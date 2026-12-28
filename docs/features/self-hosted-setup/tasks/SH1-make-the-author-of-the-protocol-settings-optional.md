---
id: SH1
title: "Make the author of the protocol settings optional"
layer: migration
ao_layer: migration
context: governance
deps: []
acs: [AC-16]
adrs: ["0008"]
errors: []
files_hint: [services/core/migrations/00063_make_association_settings_author_optional.sql, services/core/internal/platform/postgres/settings_author_migration_test.go]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #103"]
updated_at: "2026-12-28"
---

# SH1 - Make the author of the protocol settings optional

> Written after the work, from PR #103. Commits: `b1d5c94`.

## Why

The адміністратор off the board has no roster entry to sign a settings revision with. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-16 · [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

Migration 00063 drops NOT NULL of `association_settings.created_by_member_id`; its Down refuses while a revision without an author exists.

## Definition of Done

- [x] Existing revisions keep their author and Down refuses to lose one without: `TestSettingsAuthorMigrationKeepsRevisions`.
- [x] `mise run lint` and `mise run test` green (PR #103, Checks).

## Notes

Numbered after 00059–00062 of PR #99, which had to merge first.

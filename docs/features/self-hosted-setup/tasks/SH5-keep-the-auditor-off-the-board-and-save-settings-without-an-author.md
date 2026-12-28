---
id: SH5
title: "Keep the ревізор off the board and save settings without an author"
layer: app
ao_layer: app
context: governance
deps: [SH1]
acs: [AC-11, AC-12, AC-16, AC-21]
adrs: ["0007", "0008"]
errors: [governance.roster_entry_invalid]
files_hint: [services/core/internal/governance/app/roster.go, services/core/internal/governance/app/settings.go, services/core/internal/governance/domain/board_member.go, services/core/internal/governance/adapters/postgres/queries/roster.sql]
est: M
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #100", "PR #103"]
updated_at: "2026-12-28"
---

# SH5 - Keep the ревізор off the board and save settings without an author

> Written after the work, from PR #100, #103. Commits: `5fe061a`, `0945590`, `b1d5c94`.

## Why

The ревізор checks the board, so they may not appear as part of it; the latest посада applies to the whole term. **Satisfies:** [PRD §5](../PRD.md#5-acceptance-criteria) AC-11, AC-12, AC-16, AC-21 · [repo ADR 0007](../../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)

## What

The roster form takes a посада; the board of a protocol, its головуючий and the person of a decision leave the ревізор out; a change between the board and the ревізор is refused; `SettingsService.Save` accepts a missing author.

## Definition of Done

- [x] The ревізор is in no board role: `TestInstallationPositionsAndAccess`.
- [x] No move between the board and the ревізор: `TestInstallationChangeOfPosition`.
- [x] The author is empty for the адміністратор and named for the голова: `TestInstallationAdminOffTheBoardSavesTheSettings`.

## Notes

The refusal of the move was found by the reviews of PR #100 (0945590).

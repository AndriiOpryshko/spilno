---
id: GS4
title: "Pass the sign-in settings to the server safely"
layer: wiring
ao_layer: wiring
context: identity
deps: []
acs: [AC-07]
adrs: ["0005"]
errors: []
files_hint: [infra/vps/compose.yaml, infra/vps/.env.example, infra/vps/Caddyfile, scripts/deploy-vps.sh]
est: S
owner: "Andrii Opryshko"
status: done
retrospective: true
sources: ["PR #87"]
updated_at: "2026-12-28"
---

# GS4 - Pass the sign-in settings to the server safely

> Written after the feature shipped, from PR #87, its code and the ADR below. Commits: `f5793b2`, `8f58558`, `8641e34`.

## Why

The password comes from the server's env file and must not reach git, an image or a public log.
Acceptance criteria: [PRD §5](../PRD.md#5-acceptance-criteria) AC-07.

## What

- `OPERATOR_PASSWORD` goes to the core service.
- The deploy script names only line numbers of a malformed settings file.
- The site is published on the machine itself by default; HTTPS sites send HSTS.

## Definition of Done

- [x] PR #87 reports a manual run of the production images: the right password signs in, the wrong one is refused, the password is not in the core logs
- [ ] No automated test of the deploy script was found

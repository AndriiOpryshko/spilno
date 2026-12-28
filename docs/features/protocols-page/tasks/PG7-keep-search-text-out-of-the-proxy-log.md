---
id: PG7
title: "Keep search text out of the proxy error log"
layer: wiring
ao_layer: wiring
context: infra
deps: []
acs: ["AC-10"]
adrs: []
errors: []
files_hint: ["infra/vps/Caddyfile"]
est: S
owner: "Andrii Opryshko"
status: done
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #110"]
---

# PG7 - Keep search text out of the proxy error log

> Written after the feature shipped, from PR #110 and its code. Commits: `2dfe4b4`.

## Why

Review finding 3 (task-lead log, review.md): with the API down, Caddy logged the full address, search text and the sign-in code included ([AC-10](../PRD.md)).

## What

- A log filter cuts the query string and deletes `Referer`.

## Definition of Done

- [x] `caddy validate` and a proxy run with the API down: 3 log lines with the text before, 0 after (by hand, PR #110)
- [ ] An automated test: none exists

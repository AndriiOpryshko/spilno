---
skill: ao-break-tasks
slug: "google-sign-in"
prd: "PRD.md"
sad: "sad.md"
contract: "contracts/"
feature_size: "M"
retrospective: true
sources: ["PR #87", "PR #92", "PR #100"]
updated_at: "2026-12-28"
---

# Epic - google-sign-in

> Written after the feature shipped, from PR #87, #92 and #100: the tasks group the commits that were really made; no such plan existed then.

> **PRD:** [PRD](../PRD.md) · **Design:** [sad](../sad.md) · **ADRs:** [repo ADRs](../../../adr/) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT](../CONTEXT.md) · **Tests:** [test-plan](../test-plan.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker](./tracker.md)

## Goal

The адміністратор, the board and the ревізор enter a real server through Google, nobody else does, and one person can run
the installation with the files on their own Drive (PRD §2).

## Scope

- **In:** US-01..US-07; context `identity` with `platform/google` and `cmd/api`; the pages of the sign-in.
- **Out:** the other work of the same PRs: opening an association (`cf08cdc`, `d4ede03`), deleting a справа or a draft, Drive folders, hints, the ревізор's rights. PR #93 changed the entry page only and has no task here.

## Task map

```mermaid
flowchart LR
    subgraph wiring
        GS4["GS4 server-settings"]
    end
    subgraph app
        GS1["GS1 password-sign-in"]
        GS2["GS2 harden-password"]
        GS5["GS5 google-provider"]
        GS6["GS6 storage-consent"]
        GS8["GS8 admit-roster"]
        GS9["GS9 dev-sign-in-origin"]
    end
    subgraph web
        GS3["GS3 password-form"]
    end
    subgraph docs
        GS7["GS7 privacy-policy"]
    end
    GS1 --> GS2
    GS1 --> GS3
    GS1 --> GS5
    GS2 --> GS5
    GS5 --> GS6
    GS6 --> GS7
    GS5 --> GS8
    GS8 --> GS9
```

## Tasks

| # | Task | Layer | Blocked by | ACs | Est | PR and commits |
|---|---|---|---|---|---|---|
| [GS1](./GS1-password-sign-in.md) | Sign the оператор in with a configured password | app | - | AC-07, AC-08, AC-08b | L | #87: `8538cb1` |
| [GS2](./GS2-harden-password.md) | Harden the password sign-in | app | GS1 | AC-09, AC-10b, AC-13, AC-13b | M | #87: `ea62a25`, `8f8dfe8` |
| [GS3](./GS3-password-form.md) | Add the password form | web | GS1 | AC-07, AC-08, AC-08b | M | #87: `0f2e549` |
| [GS4](./GS4-server-settings.md) | Pass the sign-in settings to the server safely | wiring | - | AC-07 | S | #87: `f5793b2`, `8f58558`, `8641e34` |
| [GS5](./GS5-google-provider.md) | Sign in with one allowed Google account | app | GS1, GS2 | AC-01, AC-02, AC-05, AC-06, AC-09b, AC-10, AC-10b | L | #92: `c863f5a`, `53e08cb` |
| [GS6](./GS6-storage-consent.md) | Let the allowed account hold the files under drive.file only | app | GS5 | AC-11, AC-11b, AC-12 | S | #92: `8e796ba`, `c863f5a` |
| [GS7](./GS7-privacy-policy.md) | Publish the privacy policy Google asks for | docs | GS6 | AC-12 | S | #92: `997cc61` |
| [GS8](./GS8-admit-roster.md) | Admit the адміністратор and the roster, show «Немає доступу» to others | app | GS5 | AC-03, AC-03b, AC-04, AC-04b | L | #100: `5fe061a`, `855c81e`, `bd7129d` |
| [GS9](./GS9-dev-sign-in-origin.md) | Refuse the development sign-in off the same machine | app | GS8 | AC-10c | M | #100: `8778e66`, `b70347f` |

## Notes

- `est` is derived from the size of the commits, generated code included: S up to about 100 changed lines, M up to about 500, L above; for GS8 only part of the commits is this feature. No hours were recorded.
- `deps` follow the layers; GS4 was merged together with GS1-GS3.
- GS1 and GS5 cross layers (provider, query, operation, start): they were made as one commit each, so they are not split here.
- No migration: PR #92's `00052` belongs to deleting drafts.

## Self-check

`node petforge/.claude/skills/ao-break-tasks/scripts/check-tasks.mjs docs/features/google-sign-in`: 0 ERROR on 2026-12-28; 21 of 21 criteria and 3 of 3 codes covered.

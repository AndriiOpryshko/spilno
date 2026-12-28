---
skill: ao-break-tasks
slug: "drive-account-move"
prd: "PRD.md"
sad: "sad.md"
adr_dir: "docs/adr/ (0011 on the branch)"
contract: "contracts/"
retrospective: false
state: in progress
snapshot: "85c4fe3a132aa7c4db8c9820c445daa95a4cc803 + uncommitted changes, 2026-12-28 18:05 +0200"
sources: ["branch feat/drive-account-move (no PR, no commits yet)", "repo ADR 0011 on that branch", "association-onboarding T138, PRD US-13", "the owner's prompts and answers, 2026-12-27 and 2026-12-28"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
---

# Epic - drive-account-move

> Snapshot of work in progress on branch `feat/drive-account-move`, not on main yet; association-onboarding (US-13, T138) and `docs/adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md` on that branch hold the running record.

> **PRD:** [PRD.md](../PRD.md) · **Design:** [sad.md](../sad.md) · **Data model:** [data-model.md](../data-model.md) · **Contract delta:** [openapi.yaml](../contracts/openapi.yaml) · **Context:** [CONTEXT.md](../CONTEXT.md) · **Tests:** [test-plan.md](../test-plan.md) · **Machine plan:** [tasks.json](./tasks.json) · **Status:** [tracker.md](./tracker.md)

## Goal

The Google Drive account of an association changes with files in it: every file is copied, checked and switched at once (PRD §2).
On the branch this is one task, T138 of association-onboarding (`docs/features/association-onboarding/tasks/T138-move-the-storage-to-another-account.md`).

## Scope

- **In:** US-01..US-05; contexts `identity`, `governance`; the API process; the web app.
- **Out:** deleting anything in the old account, a worker (PRD §3).

## Task map

```mermaid
flowchart LR
    subgraph migration
        DM2["DM2 add the move tables"]
    end
    subgraph sqlc
        DM3["DM3 store the copies"]
    end
    subgraph app
        DM4["DM4 copy and check the files"]
        DM5["DM5 hold the storage"]
        DM6["DM6 run the move"]
    end
    subgraph http
        DM7["DM7 serve and wire the move"]
    end
    subgraph web
        DM8["DM8 show the move"]
    end
    subgraph e2e
        DM9["DM9 server integration tests"]
    end
    subgraph docs
        DM1["DM1 specify the move"]
        DM10["DM10 try it and review"]
    end
    DM2 --> DM3
    DM3 --> DM4
    DM3 --> DM5
    DM2 --> DM6
    DM4 --> DM6
    DM5 --> DM7
    DM6 --> DM7
    DM7 --> DM8
    DM8 --> DM9
    DM1 --> DM10
    DM9 --> DM10
```

## Tasks

See [tracker.md](./tracker.md). The tasks are the logical parts of the change found in the diff, not a plan written beforehand. `est`
is derived from the size of the diff without generated code (S up to about 100 lines, M up to about 400, L above; DM9 and DM10 are guesses by
scope), not from hours spent. T138 itself is estimated L.

## Risks / hard rules

- One association never sees another's move; every use of the storage takes the hold before other locks.
- A signed protocol's snapshot is never touched; nothing in the old account is deleted.
- Logs carry ids, codes and counts only.

## Notes

- The task log marks copying and documents as done; accounts with the runner and PDFs, the web and the stand are open. The code of all but the stand is in the snapshot.
- Open contradictions are in [PRD §8](../PRD.md#8-open-questions).

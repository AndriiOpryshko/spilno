# Features

One folder per feature. `board-protocol` and `association-onboarding` hold the running record (PRD, SAD, ADRs, tasks) of
everything built inside them; the folders marked «retrospective» were written on 2026-12-28 from the merged PRs, the code
and those records, so that every shipped feature has its own set. Their brief and PRD are `Draft` until the owner approves
them. ADRs are not copied: each `sad.md` §9 links to the originals. The live API contract is `services/core/api/openapi.yaml`;
a feature's `contracts/openapi.yaml` is a cut of it. A shipped feature has a `CHANGELOG.md`; release notes are in
[docs/releases](../releases/).

| Feature | PRs | Parent | State |
|---|---|---|---|
| [board-protocol](./board-protocol/PRD.md) | #8–#110 | — | in progress |
| [association-onboarding](./association-onboarding/PRD.md) | #31–#112 | — | in progress |
| [contract-uah-equivalent](./contract-uah-equivalent/PRD.md) | #58 | — | shipped |
| [contracts-missing-uah](./contracts-missing-uah/PRD.md) | #71 | contract-uah-equivalent | shipped, retrospective |
| [google-sign-in](./google-sign-in/PRD.md) | #87, #92 | repo ADR 0005, 0006 | shipped, retrospective |
| [web-navigation](./web-navigation/PRD.md) | #90, #98, #102 | — | shipped, retrospective |
| [document-library](./document-library/PRD.md) | #95 | board-protocol T45 | shipped, retrospective |
| [protocol-page](./protocol-page/PRD.md) | #97 | board-protocol T46 | shipped, retrospective |
| [document-reading](./document-reading/PRD.md) | #99 | board-protocol T47 | shipped, retrospective |
| [self-hosted-setup](./self-hosted-setup/PRD.md) | #100, #101, #103 | association-onboarding T136 | shipped, retrospective |
| [decision-text](./decision-text/PRD.md) | #105, #108, #111 | board-protocol T48 | shipped, retrospective |
| [association-requisites](./association-requisites/PRD.md) | #106, #107 | association-onboarding T137, T139 | shipped, retrospective |
| [protocol-pdf](./protocol-pdf/PRD.md) | #109, #114 | board-protocol T49 | shipped, retrospective |
| [protocols-page](./protocols-page/PRD.md) | #110 | board-protocol T50 | shipped, retrospective |
| [change-history](./change-history/PRD.md) | #112 | association-onboarding T140 | shipped, retrospective |
| [protocol-sample](./protocol-sample/PRD.md) | #113 (open) | board-protocol T51 | in progress, snapshot of 2026-12-28 |
| [drive-account-move](./drive-account-move/PRD.md) | #116 (open) | association-onboarding T138 | in progress, snapshot of 2026-12-28 |

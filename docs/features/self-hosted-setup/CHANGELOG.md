# Changelog — self-hosted-setup

> Written after the feature shipped, from PR #100, #101, #103 and the documents of this folder.

## self-hosted-setup — one installation serves one association

**PRs:** #100, #101, #103. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** an ОСББ runs spilno for itself: on the first run the адміністратор opens the association in the browser and configures it in «Налаштування». Members of the board work, the ревізор only reads.

**Why:** an ОСББ that does not want a third party to hold its records must be able to run spilno alone ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md), [0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /identity/sign-in` (`startSignIn`)
- `GET /identity/sign-in/callback` (`completeSignIn`)
- `GET /identity/session` (`getSession`)
- `GET /identity/memberships` (`listMemberships`)
- `POST /identity/associations` (`openAssociation`)
- `PUT /identity/associations/{association_id}` (`updateAssociation`)
- `GET /identity/associations/{association_id}/storage-connection` (`getStorageConnection`)
- `POST /identity/associations/{association_id}/storage-connection` (`completeStorageConnection`)
- `GET /identity/associations/{association_id}/storage-connection/authorization` (`startStorageConnection`)
- `GET /governance/associations/{association_id}/settings` (`getAssociationSettings`)
- `PUT /governance/associations/{association_id}/settings` (`saveAssociationSettings`)
- `POST /governance/associations/{association_id}/board-members` (`createBoardMember`)
- `PUT /governance/associations/{association_id}/board-members/{board_member_id}` (`updateBoardMember`)

**Operational notes:**

- **Check before an update:** an installation that serves several associations must set `SPILNO_HOSTED=true` (`HOSTED=true` in the file of `deploy-vps.sh`). `api check` stops the deploy otherwise; the data stays.
- Migration: `00063`, applied at start. Its rollback fails while settings saved by an адміністратор off the board exist, on purpose.
- `api open-association` opens the association from the server instead of the browser.

**Acceptance criteria:** 22, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).

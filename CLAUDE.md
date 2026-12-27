# spilno

## Purpose

HOA (condo association, ОСББ) management app: contracts, invoices, board meetings and signed protocols. The
protocols are legal records and hold co-owners' personal data, so a wrong sum or a leak has consequences outside
the app.

## Stack

Monorepo: `services/core` (Go modular monolith: chi, pgx + sqlc, goose, Postgres 18), `apps/web` (React 19,
TypeScript, TanStack, shadcn), `infra/` (local dependencies). Decisions live in `docs/adr/`; read them before
changing structure or adding a dependency.

## Critical rules

- **Never log personal data**: no names, email addresses, РНОКПП, apartment numbers, payment details, document or
  conversation text, tokens; no typed ЄДРПОУ either, people enter a personal tax number there by mistake. Log ids
  (`application_id`, `account_id`, `protocol_id`) and error codes; whoever investigates looks the person up by id.
  The same goes for the text of unexpected errors, span attributes and metric labels.
- **Money is an integer in minor units** (`amount_cents`, `amount_kopiyky`) plus a currency. Never a float, in Go,
  SQL or TypeScript; format only for display.
- **One association never sees another's data**: scoped reads and writes go through `db.InAssociation`, never
  around the RLS policies.

## Commands

All tasks run from the repo root through mise (`mise tasks` lists them):

- `mise run gen` - regenerate Go server, sqlc code and TS client. Run after editing
  `services/core/api/openapi.yaml`, any `queries/*.sql` or a migration.
- `mise run test` - Go unit + integration (needs Docker for testcontainers) and Vitest.
- `mise run lint` - golangci-lint (includes the depguard context boundaries), eslint, tsc.
- `mise run e2e` - Playwright; the core API must be running (`mise run dev`).
- `mise run storybook` - component workshop on :6006. Stories live next to components
  (`*.stories.tsx`), mirror the Figma component variants and run as tests in Chromium with
  a11y checks (`pnpm --filter @spilno/web test:stories`, part of `mise run test`).
- `mise run migrate:new <name>` - new goose migration.
- `mise run eval:lint` - agent configuration (`.claude/`) against its contract; part of `mise run lint`. A new or
  changed agent needs its entry in `eval/lint.py`. `mise run eval` runs the agents for real and costs tokens.

"Green" means `mise run lint`, `mise run test` and `mise run e2e` all pass.

## Layout rules

- One OpenAPI contract: `services/core/api/openapi.yaml` (3.1). Every operation has exactly one
  tag, the name of its bounded context. Paths start with `/<context>/`; an association's own data
  lives under `/<context>/associations/{association_id}/...`.
- A bounded context is `services/core/internal/<bc>/`:
  `domain/` (stdlib only), `app/` (use cases), `ports/` (interfaces app needs),
  `adapters/http/` (implements the generated `StrictServerInterface`),
  `adapters/http/gen/` (oapi-codegen config + output), `adapters/postgres/` (ports on Postgres),
  `adapters/postgres/queries/` (sqlc input), `adapters/postgres/sqlcgen/` (sqlc output),
  `module.go` (the only package anything outside the context may import).
- A new context needs: its tag in the spec, `adapters/http/gen/oapi-codegen.yaml`, an entry in
  `sqlc.yaml`, a `<bc>-private` depguard rule in `.golangci.yml`, and a line in `cmd/api/main.go`.
- Errors on the wire are RFC 9457 `application/problem+json` (`internal/platform/httpapi`).
- Two database roles: the API migrates over `MIGRATIONS_DATABASE_URL` as the owner and serves over
  `DATABASE_URL` as `spilno_app_login` (group role `spilno_app`, no `BYPASSRLS`). Association-scoped reads
  and writes run inside `platform/db.InAssociation`, which sets the association the RLS policies read.
- Integration tests use `internal/platform/testdb.New(t)`: a fresh migrated database per test. Tests of
  scoped data use `testdb.NewApp(t)` / `testdb.NewTwoAssociations(t)`, which connect as the app role.
- Web: generated hooks from `@/api/gen/endpoints/<bc>/<bc>`; pages under `src/routes/`,
  feature components under `src/features/<bc>/`; UI primitives from shadcn (`src/components/ui`).

## Related services

- `mcp/nbu-rates` (this repo, own Go module): official NBU rates for finance; optional at runtime.
- Google Drive: stores case documents and signed copies. A database rollback does not undo a Drive call.
- Google sign-in: lets in the admin `SPILNO_OPERATOR_EMAIL` and the current roster (see Gotchas).

## Do NOT

- Do not edit generated files (`*.gen.go`, `sqlcgen/`, `apps/web/src/api/gen/`, `routeTree.gen.ts`): change the
  source and run `mise run gen`.
- Do not edit a migration that is already on `main`; add a new one.
- Do not weaken or skip a test, a lint rule or a hook to get to green.
- Do not import another context's packages; only its `module.go` is public.

## Gotchas

- goose splits statements on `;`. Wrap functions and `DO` blocks in
  `-- +goose StatementBegin` / `-- +goose StatementEnd`.
- Do not use `r.Mount` for a context: generated handlers register absolute paths. Use the
  `r.Group` pattern from `internal/system/module.go`.
- An existing local Postgres volume needs `infra/postgres-init/01-app-role.sql` run once (or the volume
  recreated), otherwise `spilno_app_login` does not exist.
- Sign-in has three exclusive modes: the development shim (`SPILNO_DEV_SIGN_IN=true`, never on a server: the API and `api check` refuse it unless `SPILNO_WEB_ORIGIN` is localhost;
  `GET /identity/sign-in?as=<email>` signs in as any address there only), Google (`SPILNO_GOOGLE_SIGN_IN=true`), or
  the temporary password of `SPILNO_OPERATOR_EMAIL` (`SPILNO_OPERATOR_PASSWORD`, ADR 0005).
- One installation serves one association (repo ADR 0007): the admin `SPILNO_OPERATOR_EMAIL` and the current roster
  sign in, the ревізор changes nothing, and the admin opens the association in the browser on the first run, or on the
  server with `api open-association`.
  Applications, the оператор's section and the picker exist only with `SPILNO_HOSTED=true`; the e2e specs of that
  flow run with it, signing in through the development shim; `E2E_SELF_HOSTED=1` runs only the default mode's spec,
  against an API without `SPILNO_HOSTED`, on an empty database, where the browser opens the association, or on one
  opened before.
- The e2e suite seeds a signed protocol with `psql` over `E2E_OWNER_DATABASE_URL` (`apps/web/e2e/seed/`). The seed
  refuses a database not marked `ALTER DATABASE <name> SET spilno.e2e = 'on'` (undo: `RESET spilno.e2e`): mark only a
  throwaway database, seeded protocols cannot be deleted. Run the suite on a fresh database: the specs read only the
  first page of the оператор's queue (20 rows; they do not press «Показати ще»). AC-16c and AC-26 no longer
  need a fresh one: they pass twice on one database (T127, T133).
- Visual baselines live in `apps/web/src/features/identity/__screenshots__` per platform and architecture.
  Update them deliberately with `pnpm --filter @spilno/web test:stories -u` on the matching platform; the
  linux-x64 ones come from the CI Playwright image.
- The web dev server runs on :5180 and proxies `/api/*` to the core API on :8080.
- The finance context reads the official NBU rate through the `mcp/nbu-rates` MCP server (`mise run mcp:nbu`,
  `NBU_RATES_MCP_URL`). The server is optional: without it a foreign-currency contract is saved with
  `uah_equivalent: null` and the «get it later» operation answers `503 finance.rate_unavailable`. Tests never
  call the NBU: they use a fake rate port, a stub MCP server, or the real binary in front of an `httptest` NBU.
- `mcp/nbu-rates` is its own Go module; `mise run lint` and `mise run test` cover it.

## Git

- Trunk-based: short-lived branches off a fresh `main` (`git fetch` first), merged through a PR.
  Never commit to `main` directly. The user merges; do not merge, close or retarget PRs yourself.
- Branch names: `<type>/<kebab-topic>` with `feat/`, `fix/`, `docs/`, `chore/`, `ci/`, `refactor/`
  (e.g. `fix/web-favicon`, `docs/board-protocol-sad`). `feature-1/*` and `feature-2/*` are
  reserved for the capstone runs measured in `LOG.md`; never create them for ordinary work.
- Commits follow Conventional Commits: `type(scope): imperative summary`, at most ~72 chars,
  English, no trailing period. Types: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`,
  `build`, `perf`. Scope is the bounded context (`board-protocol`, `governance`, `system`) or the
  area (`web`, `core`, `api`, `db`, `design`, `claude`, `infra`). Pick the type from the diff, not
  from the task wording. The body says why; end it with the trailer
  `Co-Authored-By: Claude <model> <noreply@anthropic.com>`.
- Atomic commits: one logical change each, every commit builds and passes its tests (so
  `git bisect` lands on the real culprit). Split unrelated hunks with `git add -p`; a contract
  change and its generated code land together.
- Before every commit read `git diff --cached` (or `/diff`) and check that only the intended
  files are staged: no secrets, no stray generated or local files. Never `git add -A` blindly.
- Commit only when the user asks. Open the PR early: the first commit on a branch is followed in
  the same step by `git push -u` and `gh pr create --draft` (a request to commit covers this);
  later commits are pushed to the same PR. Mark it ready only when green and the user agrees.
- Push only to an explicitly named branch: `git push -u origin <branch>`. Never push to `main`,
  and never run a bare `git push` while on `main`. `.claude/hooks/block-main-push.sh` blocks a
  push command that names `main`.
- Never `git reset --hard`, never force-push (`--force`, `-f`, `--force-with-lease`), never
  rewrite pushed history. Undo with `git revert` or a new commit; a session slip with `/rewind`.
  Both are denied in `.claude/settings.json`.
- Secrets never enter git: `.env`, `.env.*` (except `.env.example`), `*.pem`, `*.key`, `id_rsa*`
  are ignored and `.claude/hooks/block-secrets.sh` blocks staging or committing them. On a block,
  unstage the file; do not retry with `-f` or another path.

## Pull requests

- Platform: GitHub, `gh` only. Open a PR with `gh pr create --draft --base main`; the body follows
  `.github/pull_request_template.md` (`gh pr create --fill` does not read it: pass `--body-file`).
- Title = the commit format: `type(scope): imperative summary`. For a one-commit PR it is that commit's subject.
- Body sections, all filled from the diff, never from the task wording: **Why**, **What** (one bullet per
  logical change, naming files or packages), **Checks** (commands actually run and their result; say what was
  not run), **Links** (`Closes #<issue>` when an issue exists, the feature's `docs/features/<slug>/` artifacts).
- A PR stays draft until `mise run lint`, `mise run test` and `mise run e2e` are green, the review
  (`/code-review`, `/security-review`, and `/sdlc:review-feature <slug>` for a feature) is addressed, and the
  user agrees. Then `gh pr ready`.
- Creating a PR is allowed; `gh pr merge` always asks (`.claude/settings.json`), and the answer is no unless the
  user says so in this turn. `main` is branch-protected: merging happens on GitHub, by the user.
- Review findings and their fixes go into the PR as new commits (persist the review, fix in a fresh session);
  never rewrite a pushed branch to hide them.

## Releases

- `VERSION` holds the semver; `mise run version:next` derives the next one from the Conventional Commits
  since the last `v*` tag (`scripts/next-version.sh`: breaking → MAJOR, `feat` → MINOR, only `fix` → PATCH).
  Never pick the number by hand.
- A release is one PR `chore(release): release <version>` on a `chore/release-<version>` branch: it bumps
  `VERSION` and may add user-facing notes in Ukrainian at `docs/releases/v<version>.md`. Merging it runs
  `.github/workflows/release.yml`, which checks the bump, builds the changelog with git-cliff (`cliff.toml`),
  tags the merge commit and publishes the GitHub Release. Do not tag or publish releases by hand.
- `mise run changelog:preview` shows the section the workflow will publish.

## Metrics log

This repo is a capstone measured in `LOG.md` (raw) and `CAPSTONE_LOG.md` (summary).
On branches `feature-1/*` and `feature-2/*`:

- After every user prompt, append `- <ISO timestamp> | <F1|F2> | prompt | "<prompt verbatim>"`.
- After every manual check (tests, lint, migration, browser), append `... | check | <what> -> <result>`.
- When something goes wrong and is redone, append `... | stumble | <what happened>`.
- After every commit, append `... | commit | <short hash> <subject> | <metric: files changed, tests>`.
- Timer marks come from `mise run log:start <F>` and `mise run log:stop <F>`; do not write them by hand.
- Timestamps come from `date +%Y-%m-%dT%H:%M:%S%z`, never from memory.

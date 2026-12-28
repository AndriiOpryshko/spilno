# spilno

Management app for an HOA (in Ukrainian, ОСББ): contracts, invoices, board meetings and the
documents that connect them.

The repo is also the proving ground for [petforge](https://github.com/AndriiOpryshko/petforge),
a Claude Code plugin that adds a vertical slice (migration, endpoint, tests, UI) in a few commands.
`LOG.md` and `CAPSTONE_LOG.md` record how long a feature takes by hand and with the plugin.

## Layout

```
services/core/   Go modular monolith: one bounded context per internal/<bc>/
apps/web/        React app (Vite, Tailwind, shadcn/ui, TanStack Router + Query)
infra/           docker compose: Postgres, grafana/otel-lgtm
docs/adr/        architecture decisions
```

## Getting started

Requirements: [mise](https://mise.jdx.dev) and Docker.

```sh
mise install          # Go, Node, pnpm, mprocs
mise run setup        # JS dependencies and the Playwright browser
mise run dev          # infra + core API (hot reload) + nbu-rates MCP server + web, in mprocs panes
```

- Web: http://localhost:5180
- Core API: http://localhost:8080 (try `GET /system/health`, or the Bruno collection in
  `services/core/api/bruno`)
- Grafana: http://localhost:3000 (traces in Tempo, logs in Loki, metrics in Prometheus)

## Environment

| Variable | Meaning |
| --- | --- |
| `DATABASE_URL` | The API's connection, as `spilno_app_login` (no `BYPASSRLS`); required, no default, the API refuses a superuser or `BYPASSRLS` role |
| `MIGRATIONS_DATABASE_URL` | Migrations, as the database owner; required, no default |
| `SPILNO_DEV_SIGN_IN` | `true` turns on the development sign-in shim; never on a server, refused unless `SPILNO_WEB_ORIGIN` is set to a localhost address (`mise.toml` sets it) |
| `SPILNO_GOOGLE_SIGN_IN` | `true` turns Google sign-in on: the admin and the current roster sign in (hosted: the one account `SPILNO_OPERATOR_EMAIL`); needs `GOOGLE_*`, see [ADR 0007](docs/adr/0007-one-association-per-installation-by-default.md) |
| `SPILNO_HOSTED` | Unset: one installation serves one association. `true`: many associations, through applications an оператор reviews; kept, not developed |
| `SPILNO_OPERATOR_PASSWORD` | Turns on password sign-in for `SPILNO_OPERATOR_EMAIL`, at least 20 characters; temporary, see [ADR 0005](docs/adr/0005-temporary-operator-password-sign-in.md) |
| `SPILNO_OPERATOR_EMAIL` | The admin of the installation; hosted: the оператор who reviews applications |
| `SPILNO_WEB_ORIGIN` | Where the web app is served (default `http://localhost:5180`); the storage connection returns to `<origin>/storage/callback`, register that address with the Google OAuth client |
| `GOOGLE_OAUTH_CLIENT_ID`, `GOOGLE_OAUTH_CLIENT_SECRET`, `GOOGLE_TOKEN_KEY_ID`, `GOOGLE_TOKEN_KEY` | Set all four to turn the storage connection on; without them it answers 501 |
| `NBU_RATES_MCP_URL` | Endpoint of the [`nbu-rates`](mcp/nbu-rates/README.md) MCP server (`http://127.0.0.1:3336/mcp` from `mise.toml`); the finance context reads the official NBU rate through it. Unset or unreachable: contracts are still saved, without a hryvnia equivalent |
| `GEMINI_API_KEY` | Gemini API key of a paid project; set, on a button press the model fills a document card or proposes an item's texts (files and texts are sent to Google, [privacy](docs/privacy.md)). Empty: both are off |
| `GEMINI_MODEL` | The model that reads documents and proposes texts, default `gemini-3.8-flash`; it has to accept a thinking level, or proposals are refused |
| `SPILNO_DEV_READER` | `true` swaps in a reader and a writer that call no model, for development and e2e only; refused together with `GEMINI_API_KEY` |
| `VITE_OPERATOR_CONTACT_EMAIL` | Web build: the address an applicant is told to write to |

An existing local Postgres volume needs `infra/postgres-init/01-app-role.sql` run once (or recreate the
volume) so that `spilno_app_login` exists. The оператор's procedure (hosted mode) is in
[the runbook](docs/runbooks/operator-extract-check.md).

## Deploy to one server

An association that runs spilno itself follows [docs/self-hosting.md](docs/self-hosting.md) (in Ukrainian).

`infra/vps/compose.yaml` runs Postgres, the core API and caddy (web bundle, `/api/*` proxy, HTTPS) on one VM.
Settings and secrets live on that VM in `~/.config/spilno/vps.env` (`chmod 600`), copied from
`infra/vps/.env.example`; they never enter git, an image or GitHub.

```sh
scripts/deploy-vps.sh   # build, start, exit 1 unless the API and its database answer
```

`.github/workflows/deploy-vps.yml` runs the same script on a self-hosted runner on the VM, only for `main` and only
when the repository variable `DEPLOY_ENABLED` is `true`. Never run `docker compose down -v` there: `-v` deletes the
database. Known gaps: files and sign-in depend on Google (no local file storage), co-owners have no access, and there
are no automatic backups (board-protocol ADR-0016 is not built).

## Tasks

| Task | What it does |
| --- | --- |
| `mise run gen` | Regenerate Go server, sqlc code and TS client from the contract |
| `mise run lint` | golangci-lint with bounded-context rules, eslint, tsc |
| `mise run test` | Go unit + integration (testcontainers) and Vitest |
| `mise run e2e` | Playwright against the running stack |
| `mise run migrate:new <name>` | New goose migration |

## License

MIT, see [LICENSE](LICENSE).

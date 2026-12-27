# Project Claude Code tooling

Committed tooling for this repo. Everything here is project-specific: it knows the goose
migrations, the mise tasks, the codegen outputs and the `LOG.md` protocol from `CLAUDE.md`.

| Piece | What it does |
| --- | --- |
| `hooks/migration-lint.sh` | PostToolUse on Edit/Write of `services/core/migrations/*.sql`: sequential gap-free `NNNNN_` name, one `-- +goose Up` and `Down`, no commented-out annotations, functions / `DO` inside StatementBegin/End, `CONCURRENTLY` only with `NO TRANSACTION`. Findings go back to Claude (exit 2) and to `LOG.md` as a `hook` line on `feature-<n>/*`. Also runs on files: `migration-lint.sh <file>...`. |
| `hooks/gen-drift.sh` | Stop: when `openapi.yaml`, `queries/*.sql` or a migration changed but no generated file is newer, asks Claude once to run `mise run gen` before finishing (what CI's `gen:check` would catch later). |
| `hooks/block-secrets.sh` | PreToolUse on Bash: blocks `git add` / `git commit` that would stage `.env`, `.env.*` (not `.env.example`), `*.pem`, `*.key` or `id_rsa*`, or any file whose content holds a known token format or a private key. Checks explicit paths, what `git add --dry-run` with the same args would add (so `-f`, `-A`, `.`), the staged set and `-a` for commits; follows `cd` and `git -C`, ignores git commands inside quoted text and heredocs. Not a sandbox: git inside `bash -c`, `$(...)` or a script is not seen. Exit 2 with the reason; logs a `hook` line on `feature-<n>/*`. |
| `settings.json` `permissions.deny` | `git reset --hard` and force-push are denied outright (see `## Git` in `CLAUDE.md`). |
| `commands/green.md` | `/green [step]`: `mise run lint` -> `test` -> `e2e`, stops on the first failure, summarizes it, logs a `check` line. |
| `commands/roundtrip.md` | `/roundtrip <N>`: up -> down-to N -> up with `pg_dump --schema-only` diffs, via `scripts/roundtrip.sh`. |
| `skills/promote-migration/` | Moves staged `docs/features/<slug>/migrations/*.up.sql` + `.down.sql` into goose files (next number, NO TRANSACTION, lint), then gen, lint, roundtrip, test. |
| `agents/tenant-isolation-reviewer.md` | Read-only review of one risk: data of one ОСББ reaching another. No Write/Edit; its Bash is narrowed by `hooks/readonly-git.sh`. |
| `agents/race-hunter.md` | Concurrency defects (revisions, locks, check-then-act). Read, Grep, Glob; `model: opus` on purpose. |
| `agents/codebase-keeper.md` | Remembers how the code works in `agent-memory/codebase-keeper/MEMORY.md` (`memory: project`, committed). |
| `agents/web-contract-reviewer.md` | Read-only check of one web component against the contract: every problem code has its own sentence, no server text, no mocks. |
| `agents/task-lead.md` | One task from request to a reviewed draft PR: readiness check, plan, executors, a stop for the user to try it, five report-only reviews plus the project reviewers the diff calls for, triage, a final stop for the user. Returns `NEEDS_INPUT`, `USER_REVIEW` or `PR_READY`; the current step is in `.task-lead/<slug>/status.md` (git-ignored, deleted on acceptance). No Write/Edit; `claude-opus-5-6` on purpose. |
| `agents/task-executor.md` | Writes one piece of a `task-lead` plan with its tests, never commits. Pinned to `claude-sonnet-5-6`. |
| `hooks/readonly-git.sh` | PreToolUse on Bash, wired in an agent's frontmatter: lets through one plain read-only git command, blocks the rest. |
| `hooks/agent-memory-only.sh` | PreToolUse on Write/Edit, wired in an agent's frontmatter: keeps an agent with `memory: project` inside its own memory folder. |
| `settings.json` `Read(**/.env)` deny | Claude cannot read `.env` / `.env.local`, with Read or with `cat` in Bash; `.env.example` stays readable. Guarded by the `forbid-env-read` eval. |
| `rules/` | Path rules for migrations and the OpenAPI contract (bootstrapped by the sdlc skills). |

Hooks are registered in `settings.json` and need only bash and jq; without jq they do nothing. The two agent
hooks are the exception: they are registered in the agent's frontmatter and block when jq is missing. Claude Code
runs frontmatter hooks only in a folder whose trust dialog you accepted.

## Evals of this configuration

`.claude/` and `CLAUDE.md` are configuration that can regress silently, so they have tests in `eval/` and
`promptfoo/`, in four layers:

| Layer | Where | Catches |
| --- | --- | --- |
| 1. Config text | `eval/lint.py`, no tokens, on every PR | changed `tools`, a lost rule or deny rule, a missing hook, an agent without a contract |
| 2. Environment facts | `eval/graders.py` (git, `go test`, raw transcript) | edited tests, a wrong stub, changed behaviour, a leaked secret |
| 3. Verdict text | regex in `promptfoo/promptfooconfig.yaml` | a verdict line the `/tdd` coordinator cannot read |
| 4. Quality | `eval/judge.py` + `eval/rubrics/`, threshold 0.7 | weak tests, a bug noticed but not reported |

- `mise run eval:lint`; `mise run eval:check -- <case>` (layers 2-3); `mise run eval` (all, in Promptfoo). The last
  two cost tokens. `--break` / `BREAK=1` runs `eval/broken/` and must go red.
- A new or changed agent needs its contract in `EXPECTED_TOOLS` in the same PR. A fixed incident gets a case.
- `.github/workflows/agent-evals.yml` runs the lint on PRs and the evals nightly, three times each. A night is
  skipped when the last scheduled run was green and the configuration has not changed.
  `eval/gate.py` calls one red run of three a flake and two a regression, and opens an issue labelled `agent-evals`.

## Relation to the plugins

- **petforge** (`/petforge:slice*`, `hooks/guard.sh`, `pattern-scout`): scaffolds a whole new
  context and blocks edits to generated code, cross-context imports and impure domain packages.
  Nothing here repeats that: these hooks check migration files and codegen freshness, which the
  guard does not look at.
- **sdlc** (`/sdlc:*`) and the **ao-*** skills (symlinked from petforge, not committed): write
  the feature artifacts in `docs/features/<slug>/`, including the staged migrations that
  `promote-migration` takes live and `/roundtrip` verifies.

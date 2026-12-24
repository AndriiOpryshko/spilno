#!/usr/bin/env bash
# TaskCompleted hook: a task of an agent team closes only when its own part is green (exit 2 keeps it open).
# The part comes from the prefix of the task subject: [rules], [core] or [web]. A task without one of these
# prefixes is not a team task and closes without a check.
# Every verdict is one line in .claude/logs/team-events.jsonl. TEAM_EVENTS_LOG overrides the path (tests).
set -uo pipefail
root="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"
log="${TEAM_EVENTS_LOG:-$root/.claude/logs/team-events.jsonl}"
command -v jq > /dev/null || { echo "task-gate: jq is missing, the task stays open." >&2; exit 2; }
input="$(cat)"
subject="$(jq -r '.task_subject // ""' <<< "$input")" || { echo "task-gate: unreadable hook input." >&2; exit 2; }
cd "$root" || exit 2

rules() { (cd services/core && go vet ./internal/governance/domain/... && go test ./internal/governance/domain/...); }
# The domain tests are the check of [rules]: a red one there must not hold a [core] task.
core() {
  (cd services/core && go build ./... &&
    pkgs="$(go list ./internal/governance/... | grep -v '/governance/domain')" &&
    go vet $pkgs && go test $pkgs)
}
web() { pnpm --filter @spilno/web typecheck && pnpm --filter @spilno/web test; }

case "$subject" in
  "[rules]"*) check=rules ;;
  "[core]"*) check=core ;;
  "[web]"*) check=web ;;
  *) exit 0 ;;
esac

verdict=passed
out="$("$check" 2>&1)" || verdict=blocked

mkdir -p "$(dirname "$log")"
jq -c --arg v "$verdict" --arg c "$check" --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  '{hook_event: "TaskCompleted.gate", verdict: $v, check: $c, ts: $ts, task_id, task_subject, teammate_name}' <<< "$input" >> "$log"

[ "$verdict" = passed ] && exit 0
{
  echo "Перевірка [$check] червона, задача «$subject» не закривається. Хвіст виводу:"
  tail -n 25 <<< "$out"
} >&2
exit 2

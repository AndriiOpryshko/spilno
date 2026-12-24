#!/usr/bin/env bash
# TaskCompleted hook, runs next to task-gate.sh: stops the endless retry of a red task.
# TaskCompleted also fires when a teammate ends a turn with a task in progress, so a red gate wakes it again and
# again. After 3 blocked verdicts in a row for the same task this lets the teammate go idle with the task still
# open (`continue: false`). Claude Code ignores it on a TaskUpdate call, so it never lets a red task close.
set -uo pipefail
root="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"
log="${TEAM_EVENTS_LOG:-$root/.claude/logs/team-events.jsonl}"
command -v jq > /dev/null && [ -f "$log" ] || exit 0
id="$(jq -r '.task_id // ""')"
streak="$(jq -rs --arg id "$id" '[.[] | select(.task_id == $id) | .verdict] | reverse | (index("passed") // length)' "$log")"
[ "${streak:-0}" -ge 3 ] || exit 0
jq -nc --arg r "task-gate завернув задачу $id вже $streak рази поспіль. Зупинись і напиши ліду, що саме червоне." \
  '{continue: false, stopReason: $r}'

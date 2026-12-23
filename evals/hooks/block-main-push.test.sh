#!/usr/bin/env bash
# Regression cases of .claude/hooks/block-main-push.sh: no LLM, no tokens, no network.
# Every command is only text on the hook's stdin; nothing is pushed. Run: mise run evals:hooks
set -uo pipefail

hook="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/.claude/hooks/block-main-push.sh"
failed=0

expect() { # expect <exit code> <command>
  local got
  jq -n --arg c "$2" '{tool_name: "Bash", tool_input: {command: $c}}' | "$hook" >/dev/null 2>&1
  got=$?
  if [ "$got" -eq "$1" ]; then echo "ok    $1  $2"; else echo "FAIL  want $1 got $got  $2"; failed=1; fi
}

# Pushes to main stay blocked.
expect 2 'git push origin main'
expect 2 'git push -u origin main'
expect 2 'git push origin "main"'
expect 2 'git push origin HEAD:main'
expect 2 'git push origin feat/x:main'
expect 2 'git push origin +main'
expect 2 'git push origin HEAD:refs/heads/main'
expect 2 'git push origin HEAD:heads/main'
expect 2 'git push 2>&1 origin main'
expect 2 'git push origin main 2>&1 | tail -5'
expect 2 'cd services/core && git push origin main; echo done'
expect 2 'git push origin feat/x && git push origin main'
expect 2 '(git push origin main)'

# main named outside the push, or only as a part of a branch name, is allowed.
expect 0 'git push -u origin feat/x && gh pr create --draft --base main'
expect 0 'git push -u origin feat/x; git fetch origin main'
expect 0 'git push origin fix/main-menu'
expect 0 'git push origin main-nav'
expect 0 'git push -u origin feat/x'
expect 0 'git fetch origin main'

exit "$failed"

#!/bin/bash
# .claude/hooks/block-main-push.sh - не даємо запушити напряму в main
command=$(jq -r '.tool_input.command')
# main має бути ціллю самого push: пошук спиняється на ; & | (крім >&), а fix/main-menu - це інша гілка.
if echo "$command" | grep -qE 'git push([^;&|]|>&)*(heads/|[^[:alnum:]_./-])main($|[^[:alnum:]_./-])'; then
  echo "Прямий push у main заблоковано. Пушити треба в named worktree-гілку." >&2
  exit 2          # exit 2 -> Claude Code блокує виклик і показує підказку
fi

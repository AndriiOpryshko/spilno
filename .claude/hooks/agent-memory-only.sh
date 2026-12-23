#!/bin/bash
# .claude/hooks/agent-memory-only.sh - PreToolUse on Write|Edit for a subagent with `memory: project` (wired in
# the agent's frontmatter). Such an agent needs Write and Edit for its memory, but they work on the whole repo:
# this keeps them inside .claude/agent-memory/<agent>/. Every failure path exits 2, which blocks the call.
block() {
  echo "Blocked by agent-memory-only.sh: $1" >&2
  exit 2
}

command -v jq >/dev/null || block "jq is missing, the path cannot be checked"
input=$(cat)
agent=$(jq -er '.agent_type' <<<"$input") || block "no agent_type in the hook input"
file=$(jq -er '.tool_input.file_path' <<<"$input") || block "no file_path in the hook input"
[[ $agent =~ ^[a-z0-9-]+$ ]] || block "unexpected agent name"
[ -n "$CLAUDE_PROJECT_DIR" ] || block "CLAUDE_PROJECT_DIR is not set"

# realpath resolves .. and symlinks; -m accepts a file that does not exist yet.
root=$(realpath -m -- "$CLAUDE_PROJECT_DIR") || block "cannot resolve the project directory"
target=$(cd "$root" && realpath -m -- "$file") || block "cannot resolve $file"
case "$target" in
  "$root/.claude/agent-memory/$agent/"*) exit 0 ;;
esac
block "$agent may write only under .claude/agent-memory/$agent/, not $file. Describe the change in your answer instead."

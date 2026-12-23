#!/bin/bash
# .claude/hooks/readonly-git.sh - PreToolUse on Bash for read-only subagents (wired in the agent's frontmatter).
# Allows one plain read-only git command and blocks everything else. An allowlist: a new way to write a file is
# blocked by default. Exit 2 blocks the call; every failure path exits 2 as well.
block() {
  echo "Blocked by readonly-git.sh: $1. Allowed: one plain git diff|log|show|status|blame|ls-files|merge-base|rev-parse, no pipes, quotes or redirects. Use Read, Grep or Glob for the rest." >&2
  exit 2
}

command -v jq >/dev/null || block "jq is missing, the command cannot be checked"
command=$(jq -er '.tool_input.command') || block "no command in the hook input"

# No shell syntax at all: ; & | < > $ ` ( ) { } quotes, backslash, glob, newline.
plain='^[A-Za-z0-9 _./:=@^~,+-]+$'
[[ $command =~ $plain ]] || block "shell syntax in the command"

# The subcommand comes right after git, so `git -c key=value` cannot turn a read into a program launch.
readonly_git='^git (diff|log|show|status|blame|ls-files|merge-base|rev-parse)( |$)'
[[ $command =~ $readonly_git ]] || block "not a read-only git command"

# git diff/log/show write a file with --output (also abbreviated) and run programs with --ext-diff / --textconv.
writes=' --(ou|ext|textc)'
[[ $command =~ $writes ]] && block "this git option writes a file or runs a program"
exit 0

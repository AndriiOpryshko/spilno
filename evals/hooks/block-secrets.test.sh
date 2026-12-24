#!/usr/bin/env bash
# Regression cases of .claude/hooks/block-secrets.sh: no LLM, no tokens, no network.
# Works in a throwaway repo; the fake token is assembled here so that this file holds none. Run: mise run evals:hooks
set -uo pipefail

hook="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/.claude/hooks/block-secrets.sh"
repo="$(mktemp -d)"
trap 'rm -rf "$repo"' EXIT
cd "$repo" || exit 1
git init -q .
failed=0

expect() { # expect <exit code> <command> [cwd]
  local got err
  err="$(jq -n --arg c "$2" --arg d "${3:-$repo}" '{tool_name: "Bash", cwd: $d, tool_input: {command: $c}}' | "$hook" 2>&1 > /dev/null)"
  got=$?
  if [[ "$err" == *"$token"* ]]; then echo "FAIL  the message prints the secret  $2"; failed=1; fi
  if [ "$got" -eq "$1" ]; then echo "ok    $1  $2"; else echo "FAIL  want $1 got $got  $2"; failed=1; fi
}

token="ghp_$(printf 'a%.0s' {1..36})"
mkdir -p sub dir
echo "const token = '$token'" > config.ts
cp config.ts sub/inner.ts
printf -- '-----BEGIN %s KEY-----\nabc\n' 'RSA PRIVATE' > dir/notes.txt
echo "const token = process.env.GITHUB_TOKEN // looks like ghp_xxx" > clean.ts
echo 'TOKEN=real' > .env
echo 'TOKEN=changeme' > .env.example

# By name.
expect 2 'git add .env'
expect 2 'git add -f .env'
expect 0 'git add .env.example'

# By content, however the file gets into the index.
expect 2 'git add config.ts'
expect 2 'git add .'
expect 2 'git add dir/notes.txt'
expect 2 'git add inner.ts' "$repo/sub"
expect 2 'git add config.ts && git commit -m "feat: x"'
expect 0 'git add clean.ts'
expect 0 'echo "git add config.ts"'

# Staged past the hook, for example by a person in another terminal.
git add clean.ts
expect 0 'git commit -m "feat: clean"'
git add config.ts
expect 2 'git commit -m "feat: x"'
git rm -q --cached config.ts

# A tracked file that gets a token later.
git -c user.name=t -c user.email=t@example.test commit -qm init
cp config.ts clean.ts
expect 2 'git commit -am "feat: x"'
expect 2 'git commit -a -m "feat: x"'
expect 2 'git commit -m "feat: x" clean.ts'
expect 0 'git commit -m "feat: a"'
expect 0 'git commit --amend --no-edit'
expect 0 'git status'

# A tracked secret by name, when the commit names its directory.
git checkout -q -- clean.ts
mkdir keys && echo old > keys/server.key && git add keys && git -c user.name=t -c user.email=t@example.test commit -qm key
echo new > keys/server.key
expect 2 'git commit -m "feat: x" keys'
git checkout -q -- keys

# A Ukrainian file name, which git prints escaped by default.
cp config.ts протокол.ts
expect 2 'git add протокол.ts'
git add протокол.ts
expect 2 'git commit -m "feat: x"'
git rm -q --cached протокол.ts

# A symlink replaced by a file with a token.
ln -s clean.ts link && git add link && git -c user.name=t -c user.email=t@example.test commit -qm link
rm link && cp config.ts link && git add link
expect 2 'git commit -m "feat: x"'
git reset -q && git checkout -q -- link

# The token is still only in the command: nothing on disk to read yet.
expect 2 "echo '$token' > new.ts && git add new.ts"
expect 2 "cat > new.ts <<'EOF'
$token
EOF
git add new.ts && git commit -m x"
expect 0 "echo '$token' | wc -c"

# git behind shell syntax, and paths the shell expands.
expect 2 '(git add config.ts)'
expect 2 '{ git add config.ts; }'
expect 2 'if true; then git add config.ts; fi'
expect 2 'command git add config.ts'
expect 2 '/usr/bin/git add config.ts'
expect 2 'git stage config.ts'
expect 2 'git add {clean,config}.ts'
expect 2 'git add "$PWD/config.ts"'
expect 0 '(git add clean.ts)'

# Other formats this project meets.
echo "GOCSPX-$(printf 'b%.0s' {1..28})" > google.txt
expect 2 'git add google.txt'
echo "ASIA$(printf 'B%.0s' {1..16})" > aws.txt
expect 2 'git add aws.txt'

exit "$failed"

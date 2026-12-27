#!/usr/bin/env bash
# Builds and starts spilno on this machine, then proves it: exits 1 unless the API and its database answer
# through the public entry point. Runs on the VM itself (the runner or a person), so nobody needs its address or key.
#
#   SPILNO_ENV_FILE  settings and secrets, default ~/.config/spilno/vps.env (outside the checkout)
#   RELEASE_SHA      image tag, default the checked-out commit
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

env_file="${SPILNO_ENV_FILE:-$HOME/.config/spilno/vps.env}"
[ -f "$env_file" ] || { echo "deploy: no $env_file; copy infra/vps/.env.example there and fill it in" >&2; exit 1; }
if [ -n "$(find "$env_file" -perm /077)" ]; then
  echo "deploy: $env_file is readable by others; run chmod 600 on it" >&2; exit 1
fi
if grep -q 'replace-me' "$env_file"; then
  echo "deploy: $env_file still has placeholder values" >&2; exit 1
fi
# docker compose quotes a line it cannot parse, and expands `$`, in its messages; workflow logs are public.
# So name only the line numbers, before compose reads the file.
bad_lines="$(LC_ALL=C grep -nvE '^(#.*|[A-Z0-9_]+=[A-Za-z0-9._:/@+=-]*)?$' "$env_file" | cut -d: -f1 | paste -sd, - || true)"
if [ -n "$bad_lines" ]; then
  echo "deploy: $env_file: line $bad_lines is not NAME=value with only letters, digits and . _ : / @ + = -" >&2; exit 1
fi

RELEASE_SHA="${RELEASE_SHA:-$(git rev-parse HEAD)}"
export RELEASE_SHA
compose() { docker compose --env-file "$env_file" -f infra/vps/compose.yaml "$@"; }

fail() {
  echo "deploy: FAILED: $1" >&2
  compose ps >&2
  # Workflow logs of a public repository are public, and service logs can hold personal data.
  if [ -n "${GITHUB_ACTIONS:-}" ]; then
    echo "deploy: read the service logs on the server: docker logs spilno-prod-core-1" >&2
  else
    compose logs --tail=50 core web >&2
  fi
  exit 1
}

compose build
# The new image checks the database before it replaces anything: on a refusal the old version keeps running.
compose run --rm -T core api check </dev/null || {
  echo "deploy: FAILED: the new version refused to start (see above); the running one was not replaced (SPILNO_HOSTED is called HOSTED in $env_file)" >&2; exit 1
}
compose up -d --remove-orphans --wait --wait-timeout 180 || fail "a container did not become healthy"

# Asked inside the network, so it works for ":80" and for a domain whose certificate is still being issued.
health="$(compose exec -T core wget -q -O - http://127.0.0.1:8080/system/health)" || fail "health is not 200"
echo "health: $health"
port="$(compose port web 80 | sed 's/.*://')" || fail "web has no published port (is HTTP_PORT taken?)"
code="$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 --retry 10 --retry-connrefused --retry-delay 1 "http://127.0.0.1:$port/api/system/health")" || fail "web does not answer"
case "$code" in
  200 | 308) ;; # 308: caddy redirects a domain's plain HTTP to HTTPS
  *) fail "the public entry point answered $code" ;;
esac
running="$(docker inspect --format '{{.Config.Image}}' "$(compose ps -q core)")"
[ "$running" = "spilno-core:$RELEASE_SHA" ] || fail "running $running, expected $RELEASE_SHA"
compose ps
echo "deploy: OK $RELEASE_SHA"

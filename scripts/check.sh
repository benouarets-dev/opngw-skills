#!/usr/bin/env bash
# Checks the agent skills end to end: the installer package, and every starter of the skill
# `opngw-app` against a real gateway set up by the skill's own setup.sh, then a secret scan. The
# texts are checked against the code by `cargo test -p opngw-control --test api skills` in a
# checkout of opngw next to this one (it reads ../opngw-skills). There is deliberately no CI: run
# this before every push.
#
#   OPNGW_GATEWAY=path/to/opngw-gateway scripts/check.sh   # default: ../opngw/target/debug/opngw-gateway
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
"$ROOT/scripts/lengths.sh"
GATEWAY="${OPNGW_GATEWAY:-$ROOT/../opngw/target/debug/opngw-gateway}"
APP="$ROOT/opngw-app"
[ -x "$GATEWAY" ] || { echo "missing: $GATEWAY (cargo build -p opngw-gateway in opngw)" >&2; exit 1; }

WORK="$(mktemp -d)"
PIDS=()
stop() {
  for pid in ${PIDS[@]+"${PIDS[@]}"}; do pkill -TERM -P "$pid" 2>/dev/null || true; kill "$pid" 2>/dev/null || true; done
  for pid in ${PIDS[@]+"${PIDS[@]}"}; do wait "$pid" 2>/dev/null || true; done
  PIDS=()
}
trap 'stop; rm -rf "$WORK"' EXIT

if [ -f "$ROOT/pyproject.toml" ]; then
  echo "installer package"
  (cd "$ROOT" && PYTHONDONTWRITEBYTECODE=1 uv run --no-project --python '>=3.11' python -m unittest discover -q -s tests)
  # The wheel uvx runs contains every skill.
  uv build -q --wheel --out-dir "$WORK/dist" "$ROOT"
  installed="$(cd "$WORK" && uvx -q --from "$WORK"/dist/*.whl opngw-skills list | cut -d' ' -f1 | LC_ALL=C sort)"
  expected="$(cd "$ROOT" && ls -d */SKILL.md | cut -d/ -f1 | LC_ALL=C sort)"
  [ "$installed" = "$expected" ] || { echo "the wheel lacks skills: $installed" >&2; exit 1; }
fi

# Ports of their own, so a running development gateway is not in the way.
free_port() { python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'; }
wait_for() { # command…
  for _ in $(seq 150); do "$@" >/dev/null 2>&1 && return 0; sleep 0.2; done
  echo "timeout: $*" >&2
  return 1
}
expect() { # description, expected status, curl arguments…
  local what=$1 expected=$2 status; shift 2
  status="$(curl -s -o "$WORK/body" -w '%{http_code}' "$@")"
  [ "$status" = "$expected" ] || { echo "$starter: $what: $status instead of $expected: $(cat "$WORK/body")" >&2; exit 1; }
}

smoke() { # starter, command…
  starter=$1; shift
  echo "starter: $starter"
  local project="$WORK/$starter" listen admin key gateway
  listen="$(free_port)" admin="$(free_port)" PORT="$(free_port)"
  export PORT
  cp -R "$APP/assets/$starter" "$project"
  cd "$project"
  cp -R "$APP/assets/local" opngw-local
  sh opngw-local/setup.sh >/dev/null
  sed -i.bak "s/127.0.0.1:8443/127.0.0.1:$listen/; s/127.0.0.1:9090/127.0.0.1:$admin/" .opngw/gateway.toml
  "$GATEWAY" --check --config .opngw/gateway.toml >/dev/null
  "$GATEWAY" --config .opngw/gateway.toml >gateway.log 2>&1 &
  PIDS+=($!)
  gateway="https://localhost:$listen"
  export OPNGW_JWKS_URL="$gateway/.well-known/opngw/jwks.json" OPNGW_POOL_ID=app OPNGW_CA_FILE="$project/.opngw/ca.pem"
  "$@" >app.log 2>&1 &
  PIDS+=($!)
  key="X-Api-Key: $(cat .opngw/api-key)"
  if ! wait_for curl -sf "http://127.0.0.1:$PORT/healthz"; then cat app.log >&2; exit 1; fi
  wait_for curl -sf --cacert .opngw/ca.pem -H "$key" "$gateway/api/me" || { cat app.log gateway.log >&2; exit 1; }

  expect "no key" 401 --cacert .opngw/ca.pem "$gateway/api/me"
  expect "identity" 200 --cacert .opngw/ca.pem -H "$key" "$gateway/api/me"
  grep -q '"key:localdev0001"' "$WORK/body" || { echo "$starter: $(cat "$WORK/body")" >&2; exit 1; }
  expect "read scope" 200 --cacert .opngw/ca.pem -H "$key" "$gateway/api/items"
  expect "missing write scope" 403 --cacert .opngw/ca.pem -H "$key" -H 'content-type: application/json' -d '{"name":"x"}' "$gateway/api/items"
  grep -q insufficient_scope "$WORK/body" || { echo "$starter: $(cat "$WORK/body")" >&2; exit 1; }
  local app="http://127.0.0.1:$PORT"
  expect "no header" 401 "$app/api/me"
  expect "forged header" 401 -H 'X-Opngw-Identity: e30.e30.e30' "$app/api/me"
  # A header of another pool: same gateway key, other audience.
  OPNGW_POOL_ID=other
  stop_app_and_restart "$@"
  expect "wrong audience" 401 --cacert .opngw/ca.pem -H "$key" "$gateway/api/me"
  stop
  cd "$ROOT"
}

stop_app_and_restart() {
  local app=${PIDS[1]}
  pkill -TERM -P "$app" 2>/dev/null || true
  kill "$app" 2>/dev/null || true
  wait "$app" 2>/dev/null || true
  "$@" >app.log 2>&1 &
  PIDS[1]=$!
  wait_for curl -sf "http://127.0.0.1:$PORT/healthz"
  # The pool's health check may have missed the restart.
  wait_for sh -c "curl -s --cacert .opngw/ca.pem -H '$key' '$gateway/api/me' | grep -q unauthorized"
}

node_app() { pnpm install --silent --ignore-workspace --frozen-lockfile && exec node server.mjs; }
python_app() { exec uv run --locked -q server.py; }
go_app() { go build -o app . && exec ./app; }

smoke node node_app
smoke python python_app
smoke go go_app
# The sign-in starters of `opngw-auth` need a user directory and a browser; here they are built.
echo "sign-in starter: nextjs"
cp -R "$ROOT/opngw-auth/assets/nextjs" "$WORK/sign-in-nextjs"
(cd "$WORK/sign-in-nextjs" && pnpm install --silent --ignore-workspace --frozen-lockfile && pnpm exec next typegen >/dev/null \
  && pnpm exec tsc --noEmit && NEXT_TELEMETRY_DISABLED=1 pnpm -s build >build.log 2>&1) || { cat "$WORK/sign-in-nextjs/build.log" >&2; exit 1; }
echo "sign-in starter: go"
cp -R "$ROOT/opngw-auth/assets/go" "$WORK/sign-in-go"
(cd "$WORK/sign-in-go" && [ -z "$(gofmt -l .)" ] && go vet ./... && go build -o app .)

echo "agent skills: all starters work"
gitleaks dir --no-banner --redact "$ROOT"
printf '\n\033[1;32mAll gates green.\033[0m\n'

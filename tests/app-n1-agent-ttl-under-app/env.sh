#!/usr/bin/env bash
# Environment and small helpers for the NEW-APP-N1 acceptance stories ("an agent's token never
# lasts longer than its app's token_ttl").
#
# Source it once per shell, from the repo root:
#   source tests/app-n1-agent-ttl-under-app/env.sh
# Everything that must survive between commands lives in files under $AN1_WORK, never in shell
# variables (a fresh shell per command is normal for agents).
#
# Deliberately NOT here: any secret. A random admin secret is generated on first use into
# $AN1_WORK/admin-secret (mode 600) and read back on every later source. Start a new work folder
# (export AN1_WORK=... before sourcing) to start clean; nothing is deleted.
#
# Isolation (owner rule): our own broker only. Container mode uses compose project "an1test" on
# host port 18080 and never touches another project or volume; VPS mode runs ./bin/broker on
# 127.0.0.1:18080 with its own database and key under $AN1_WORK/vps.
#
# Personas: helpers only do plumbing (send one request, keep a token in a file, register an
# agent). Each story says who acts. Operator steps run ./bin/awrit in the story text; App and
# Developer steps use curl through these helpers. Python appears only in AN1-S6, as software
# outside the broker.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:18080}"
export AN1_WORK="${AN1_WORK:-${TMPDIR:-/tmp}/app-n1-agent-ttl-under-app-work}"
export AN1_VPS_DB="$AN1_WORK/vps/agentwrit.db"
export AN1_VPS_KEY="$AN1_WORK/vps/signing.key"
export EVIDENCE_DIR="${EVIDENCE_DIR:-tests/app-n1-agent-ttl-under-app/evidence}"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"
# Container isolation: every `docker compose` in this shell talks to project an1test on 18080.
export COMPOSE_PROJECT_NAME=an1test
export AA_HOST_PORT=18080

( umask 077; mkdir -p "$AN1_WORK/vps" "$AN1_WORK/apps" "$AN1_WORK/tokens" "$AN1_WORK/agents" "$AN1_WORK/py" )
if [ ! -s "$AN1_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$AN1_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$AN1_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# ---------------------------------------------------------------- broker

# an1_wait_health [SECONDS] - waits (default 30 s) for the broker to answer health.
an1_wait_health() {
  local i code limit="${1:-30}"
  for i in $(seq 1 "$limit"); do
    code="$(curl -s -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within $limit seconds (last HTTP $code)"
  return 1
}

# an1_vps_start - VPS mode: starts ./bin/broker on 127.0.0.1:18080 with this run's own database,
# key and admin secret, in the background (log in $AN1_WORK/vps/broker.log), then waits for
# health. AA_MAX_SESSION_TTL is left unset on purpose: the shipped default (3600) is what AN1-S7
# checks. A sandboxed command cannot leave a server running; run this outside the sandbox.
an1_vps_start() {
  : > "$AN1_WORK/vps/broker.log"
  env -u AA_MAX_SESSION_TTL AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$AN1_VPS_DB" \
    AA_SIGNING_KEY_PATH="$AN1_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 \
    nohup ./bin/broker >> "$AN1_WORK/vps/broker.log" 2>&1 &
  echo $! > "$AN1_WORK/vps/broker.pid"
  an1_wait_health 15
}

# an1_vps_stop - stops the bare broker started by an1_vps_start (only that process).
an1_vps_stop() {
  if [ -s "$AN1_WORK/vps/broker.pid" ]; then
    kill "$(cat "$AN1_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$AN1_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}

# ---------------------------------------------------------------- requests and tokens

# an1_show FILE - a JSON body with every credential replaced, so evidence never holds a secret.
an1_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token|secret)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# an1_app_login APP - App: signs in with the credentials the operator saved in
# $AN1_WORK/apps/APP.json (written by: ./bin/awrit --json app register ... > "$AN1_WORK/apps/APP.json").
# Keeps the app token in $AN1_WORK/tokens/APP.app.token and prints expires_in (the app's token_ttl).
an1_app_login() {
  local code
  code="$(curl -s --max-time 30 -o "$AN1_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$AN1_WORK/apps/$1.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$AN1_WORK/last.body" > "$AN1_WORK/tokens/$1.app.token"
  echo "App $1: POST /v1/app/auth -> HTTP $code (app token kept, expires_in=$(jq -r '.expires_in // "?"' "$AN1_WORK/last.body"))"
}

# an1_launch APP JSON_BODY - App: asks POST /v1/app/launch-tokens with the app token kept by
# an1_app_login, prints the status, the time sent (UTC) and the redacted answer. On 201 keeps the
# launch token in $AN1_WORK/launch.token for an1_register; on anything else empties that file, so
# a refused request can never be followed by a registration with an older launch token.
an1_launch() {
  local code sent
  sent="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  code="$(curl -s --max-time 30 -o "$AN1_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/launch-tokens" \
    -H "Authorization: Bearer $(cat "$AN1_WORK/tokens/$1.app.token")" -H "Content-Type: application/json" -d "$2")"
  echo "App $1: POST /v1/app/launch-tokens $2 -> HTTP $code (sent $sent)"
  an1_show "$AN1_WORK/last.body"
  if [ "$code" = "201" ]; then
    jq -r '.launch_token // empty' "$AN1_WORK/last.body" > "$AN1_WORK/launch.token"
  else
    : > "$AN1_WORK/launch.token"
  fi
}

# an1_register NAME - emulates what an agent does in production with the launch token kept by
# an1_launch: fetch a challenge, sign it with a fresh Ed25519 key (./bin/edsign, Go stdlib),
# present launch token + proof at POST /v1/register (scope read:data:*). Keeps the answer in
# agents/NAME.json and the token in tokens/NAME.token. Prints expires_in and, read from the token
# for display only, its lifetime (exp - iat). A launch token lives at most 30 s: run this right
# after an1_launch.
an1_register() {
  local name="$1" lt nonce sig code
  lt="$(cat "$AN1_WORK/launch.token")"
  if [ -z "$lt" ]; then echo "no launch token kept (the last an1_launch was not 201)"; return 1; fi
  nonce="$(curl -s --max-time 30 "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s --max-time 30 -o "$AN1_WORK/agents/$name.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "an1-task-$name" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"an1-orch", task_id:$t, requested_scope:["read:data:*"]}')")"
  jq -r '.access_token // empty' "$AN1_WORK/agents/$name.json" > "$AN1_WORK/tokens/$name.token"
  echo "Agent $name: POST /v1/register -> HTTP $code (expires_in=$(jq -r '.expires_in // "?"' "$AN1_WORK/agents/$name.json"))"
  an1_show "$AN1_WORK/agents/$name.json"
  if [ -s "$AN1_WORK/tokens/$name.token" ]; then
    jq -R -r 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson
      | "  token lifetime (exp - iat) = \(.exp - .iat) s, session_exp - iat = \(if .session_exp then "\(.session_exp - .iat) s" else "(none)" end)"' \
      < "$AN1_WORK/tokens/$name.token"
  fi
}

# an1_valid NAME - what a resource server is told about agent NAME's token
# (POST /v1/token/validate): valid true/false only.
an1_valid() {
  local out
  out="$(curl -s --max-time 30 -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$(cat "$AN1_WORK/tokens/$1.token")" '{token:$t}')" | jq -r '.valid')"
  echo "agent $1 token: valid=$out"
}

# an1_app_id APP - the app id the operator got for APP (for awrit app update).
an1_app_id() { jq -r '.app_id // empty' "$AN1_WORK/apps/$1.json"; }

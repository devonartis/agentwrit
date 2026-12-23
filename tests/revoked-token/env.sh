#!/usr/bin/env bash
# Environment and helpers for the FIX-1 (#97) acceptance stories.
#
# Source once per shell, from the repo root:
#     source tests/revoked-token/env.sh
#
# Needs ./bin/broker, ./bin/awrit and ./bin/edsign (story RT-PC1), curl, jq, uv.
# No secret is in this file: a random admin secret is generated into $RT_WORK (mode 600).
# Personas: Operator steps run ./bin/awrit in the story; App steps use these curl helpers, or the
# P0-2 client where a live token needs a signed proof of the agent's key.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export RT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
export RT_WORK="${RT_WORK:-${TMPDIR:-/tmp}/fix1-revoked-token-work}"
export RT_CLIENT="tests/p0-2-key-bound-tokens/client/p02_client.py"

( umask 077; mkdir -p "$RT_WORK/client" "$RT_WORK/vps" )
[ -s "$RT_WORK/admin-secret" ] || ( umask 077; openssl rand -base64 32 > "$RT_WORK/admin-secret" )
AA_ADMIN_SECRET="$(cat "$RT_WORK/admin-secret")"
export AA_ADMIN_SECRET AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET" AACTL_BROKER_URL="$BROKER_URL"
export P02_CLIENT_WORK="$RT_WORK/client"

# rt_wait - wait up to 30 s for the broker.
rt_wait() {
  local i
  for i in $(seq 1 30); do
    curl -sf "$BROKER_URL/v1/health" >/dev/null 2>&1 && { echo "broker healthy"; return 0; }
    sleep 1
  done
  echo "broker did NOT become healthy"; return 1
}

# rt_vps_start [NAME=VALUE ...] / rt_vps_stop - the compiled broker on this host (bare mode).
rt_vps_stop() {
  [ -s "$RT_WORK/vps/pid" ] && kill "$(cat "$RT_WORK/vps/pid")" 2>/dev/null
  : > "$RT_WORK/vps/pid"; sleep 1
}
rt_vps_start() {
  rt_vps_stop
  env AA_DB_PATH="$RT_WORK/vps/data.db" AA_SIGNING_KEY_PATH="$RT_WORK/vps/signing.key" \
    AA_BIND_ADDRESS=127.0.0.1 "$@" ./bin/broker >> "$RT_WORK/vps/broker.log" 2>&1 &
  echo $! > "$RT_WORK/vps/pid"
  rt_wait
}

# rt_app NAME [awrit flags] - the Operator registers a test app; then rt_login signs the app in.
rt_app() {
  ./bin/awrit app register --name "$1" --scopes "read:data:*" --json "${@:2}" > "$RT_WORK/app.json"
  export P02_CLIENT_ID="$(jq -r .client_id "$RT_WORK/app.json")"
  export P02_CLIENT_SECRET="$(jq -r .client_secret "$RT_WORK/app.json")"
  echo "app registered: $P02_CLIENT_ID"
}
rt_login() {
  APP_TOKEN="$(curl -s -X POST "$BROKER_URL/v1/app/auth" -H 'Content-Type: application/json' \
    -d "$(jq -nc --arg i "$P02_CLIENT_ID" --arg s "$P02_CLIENT_SECRET" '{client_id:$i,client_secret:$s}')" | jq -r .access_token)"
  echo "app signed in"
}

# rt_agent NAME ORCH TASK [MAX_TTL] - a bearer-only agent (its key is thrown away). Sets TOKEN, ID.
rt_agent() {
  local lt nonce sig resp
  lt="$(curl -s -X POST "$BROKER_URL/v1/app/launch-tokens" -H "Authorization: Bearer $APP_TOKEN" \
    -H 'Content-Type: application/json' \
    -d "$(jq -nc --arg n "$1" --arg o "$2" --arg t "$3" --argjson m "${4:-300}" '{agent_name:$n,orch_id:$o,task_id:$t,allowed_scope:["read:data:*"],max_ttl:$m}')" | jq -r .launch_token)"
  nonce="$(curl -s "$BROKER_URL/v1/challenge" | jq -r .nonce)"
  sig="$(./bin/edsign "$nonce")"
  resp="$(curl -s -X POST "$BROKER_URL/v1/register" -H 'Content-Type: application/json' \
    -d "$(jq -nc --arg l "$lt" --arg n "$nonce" --arg o "$2" --arg t "$3" --argjson k "$sig" \
      '{launch_token:$l,nonce:$n,public_key:$k.public_key,signature:$k.signature,orch_id:$o,task_id:$t,requested_scope:["read:data:*"]}')")"
  TOKEN="$(jq -r '.access_token // empty' <<<"$resp")"
  ID="$(jq -r '.agent_id // empty' <<<"$resp")"
  [ -n "$TOKEN" ] && echo "agent $1 registered" || echo "agent $1 FAILED: $resp"
}

# rt_client ... - the P0-2 client (keeps the agent's key and signs proofs).
rt_client() { uv run --no-project "$RT_CLIENT" "$@"; }
# rt_held NAME - token and agent id the client holds for NAME. Sets TOKEN, ID.
rt_held() {
  TOKEN="$(jq -r .token "$P02_CLIENT_WORK/holdings/$1.json")"
  ID="$(jq -r .agent_id "$P02_CLIENT_WORK/holdings/$1.json")"
}

# rt_call PATH TOKEN [JSON] - one POST; prints status and body (access tokens hidden).
rt_call() {
  local args=(-s -o "$RT_WORK/body" -w '%{http_code}' -X POST "$BROKER_URL$1")
  [ -n "$2" ] && args+=(-H "Authorization: Bearer $2")
  [ -n "${3:-}" ] && args+=(-H 'Content-Type: application/json' -d "$3")
  echo "POST $1 -> HTTP $(curl "${args[@]}")"
  jq -c 'if .access_token then .access_token="<hidden>" else . end' "$RT_WORK/body" 2>/dev/null || cat "$RT_WORK/body"
}

# rt_claim TOKEN FIELD - read one claim (no signature check).
rt_claim() {
  jq -rR --arg f "$2" 'split(".")[1]|gsub("-";"+")|gsub("_";"/")|@base64d|fromjson|.[$f]' <<<"$1"
}

# rt_events TYPE [awrit filters] - Operator view: one line per event of TYPE.
rt_events() {
  ./bin/awrit audit events --event-type "$1" --limit 1000 --json "${@:2}" |
    jq -r '(.events // [])[] | "\(.event_type) agent=\(.agent_id//"") task=\(.task_id//"") orch=\(.orch_id//"") outcome=\(.outcome//"") resource=\(.resource//"") detail=\(.detail)"'
}
rt_count() { ./bin/awrit audit events --event-type "$1" --limit 1 --json "${@:2}" | jq -r .total; }

# rt_tamper TOKEN - same token with one signature character changed.
rt_tamper() {
  local head="${1%.*}" s="${1##*.}" n=A
  [ "${s:0:1}" = A ] && n=B
  printf '%s.%s%s' "$head" "$n" "${s:1}"
}
echo "fix1 env loaded: broker=$BROKER_URL work=$RT_WORK"

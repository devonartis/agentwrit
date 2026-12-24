#!/usr/bin/env bash
# Environment and helpers for the FIX-1 (#97) acceptance stories.
#
# Source once per shell, from the repo root:
#     source tests/revoked-token/env.sh
#
# Needs ./bin/broker, ./bin/awrit and ./bin/edsign (story RT-PC1), curl, jq, uv.
# No secret is in this file: a random admin secret is generated into $RT_WORK (mode 600).
# Personas: Operator steps run ./bin/awrit in the story; App steps use these curl helpers, which
# sign a proof of the agent's key with ./bin/edsign, or the P0-2 client.

# The test stack has its own project and port, so a restart (S9) never touches the default stack.
# The project name is always this one, whatever the shell has set: "live.sh container down" deletes
# that project's data, so it must never be somebody else's.
export BROKER_URL="${BROKER_URL:-http://127.0.0.1:18294}"
export COMPOSE_PROJECT_NAME=revokedtoken AA_HOST_PORT="${BROKER_URL##*:}"
export AA_PUBLIC_URL="$BROKER_URL"  # a proof names this address; the port inside a container differs
export RT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
export RT_WORK="${RT_WORK:-${TMPDIR:-/tmp}/fix1-revoked-token-work}"
export RT_CLIENT="tests/p0-2-key-bound-tokens/client/p02_client.py"

# The marker says this test made the folder; rt_work_remove deletes no folder without it.
( umask 077; mkdir -p "$(dirname "$RT_WORK")"; mkdir "$RT_WORK" 2>/dev/null && : > "$RT_WORK/.made-by-revoked-token-test" )
( umask 077; mkdir -p "$RT_WORK/client" "$RT_WORK/vps" "$RT_WORK/keys" )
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

# rt_work_remove - deletes the work folder (admin secret, passes, keys) if this test made it.
rt_work_remove() {
  if [ -f "$RT_WORK/.made-by-revoked-token-test" ] && [ ! -L "$RT_WORK" ]; then
    rm -r -- "$RT_WORK" && echo "work folder removed"
  else
    echo "work folder kept, this test did not make it: $RT_WORK"
  fi
}

# rt_vps_start [NAME=VALUE ...] / rt_vps_stop - the compiled broker on this host (bare mode).
# rt_vps_running - is the broker we started still there? The start time is compared too, because
# the system gives an old process number to a new program.
rt_vps_running() {
  local pid; pid="$(cat "$RT_WORK/vps/pid" 2>/dev/null)"
  [ -n "$pid" ] && [ -s "$RT_WORK/vps/started" ] &&
    [ "$(ps -p "$pid" -o lstart=)" = "$(cat "$RT_WORK/vps/started")" ]
}
rt_vps_stop() {
  rt_vps_running && kill "$(cat "$RT_WORK/vps/pid")"
  : > "$RT_WORK/vps/pid"; sleep 1
}
rt_vps_start() {
  rt_vps_stop
  env AA_DB_PATH="$RT_WORK/vps/data.db" AA_SIGNING_KEY_PATH="$RT_WORK/vps/signing.key" \
    AA_BIND_ADDRESS=127.0.0.1 "$@" ./bin/broker >> "$RT_WORK/vps/broker.log" 2>&1 &
  echo $! > "$RT_WORK/vps/pid"
  ps -p $! -o lstart= > "$RT_WORK/vps/started"
  rt_wait || return 1
  rt_vps_running || { echo "our broker stopped; is something else using $BROKER_URL?"; return 1; }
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

# rt_agent NAME ORCH TASK [MAX_TTL] - registers an agent. Sets TOKEN, ID and KEY (its key file).
rt_agent() {
  KEY="$RT_WORK/keys/$1-$(openssl rand -hex 4)"
  local lt nonce sig resp
  lt="$(curl -s -X POST "$BROKER_URL/v1/app/launch-tokens" -H "Authorization: Bearer $APP_TOKEN" \
    -H 'Content-Type: application/json' \
    -d "$(jq -nc --arg n "$1" --arg o "$2" --arg t "$3" --argjson m "${4:-300}" '{agent_name:$n,orch_id:$o,task_id:$t,allowed_scope:["read:data:*"],max_ttl:$m}')" | jq -r .launch_token)"
  nonce="$(curl -s "$BROKER_URL/v1/challenge" | jq -r .nonce)"
  sig="$(./bin/edsign -key "$KEY" "$nonce")"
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

# rt_proof METHOD URL TOKEN KEY - a fresh proof that the caller holds the agent's key.
rt_proof() {
  ( umask 077; printf '%s' "$3" > "$RT_WORK/token" )
  ./bin/edsign -key "$4" -proof "$1" "$2" "$RT_WORK/token"
}
# rt_validate TOKEN [KEY] - what an outside service is told; with KEY it passes on the agent's proof.
rt_validate() {
  local url=https://service.test/data proof=""
  [ -n "${2:-}" ] && proof="$(rt_proof GET "$url" "$1" "$2")"
  curl -s -X POST "$BROKER_URL/v1/token/validate" -H 'Content-Type: application/json' \
    -d "$(jq -nc --arg t "$1" --arg p "$proof" --arg u "$url" '{token:$t} + if $p == "" then {} else {proof:$p,method:"GET",url:$u} end')"
}

# rt_call_proved PATH TOKEN KEY - one POST as the agent itself makes it: token as DPoP, with a proof.
rt_call_proved() {
  rt_send "$1" -H "Authorization: DPoP $2" -H "DPoP: $(rt_proof POST "$BROKER_URL$1" "$2" "$3")"
}
# rt_call PATH TOKEN [JSON] - one POST with the token as Bearer and no proof.
rt_call() {
  local args=()
  [ -n "$2" ] && args+=(-H "Authorization: Bearer $2")
  [ -n "${3:-}" ] && args+=(-H 'Content-Type: application/json' -d "$3")
  rt_send "$1" ${args[@]+"${args[@]}"}
}
# rt_send PATH [curl args] - sends it; prints status and body (access tokens hidden), and keeps
# both in $RT_WORK/status and $RT_WORK/body for the checks.
rt_send() {
  curl -s -o "$RT_WORK/body" -w '%{http_code}' -X POST "$BROKER_URL$1" "${@:2}" > "$RT_WORK/status"
  echo "POST $1 -> HTTP $(cat "$RT_WORK/status")"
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

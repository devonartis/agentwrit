#!/usr/bin/env bash
# Environment and small helpers for the P0-1 "a cancelled token stays cancelled" acceptance stories.
#
# Source it once per shell, from the repo root:   source tests/p0-1-cancelled-token/env.sh
# (A fresh shell per command is normal for agents, so it is cheap to source again; everything
# that must survive between commands lives in files under $CT_WORK, never in shell variables.)
#
# What is deliberately NOT here:
#   - No admin secret. A random one is generated on first use into $CT_WORK/admin-secret
#     (mode 600) and read back on every later source, so the same broker keeps the same secret.
#     Delete $CT_WORK to start clean.
#   - No AA_DB_PATH / AA_BIND_ADDRESS exports. docker-compose.yml substitutes those from the
#     shell, so exporting them here would silently change Container mode. VPS mode passes them
#     inline inside ct_vps_start.
#
# Personas: helpers only do plumbing (send one request, register an agent, hold the database
# locked). Each story says which persona is acting. Operator steps run ./bin/awrit in the
# story text itself; App and Developer steps use curl, directly or through ct_call.
#
# Two modes. Tell the helpers which one is running with:   ct_mode container    or    ct_mode vps
# Container mode must be started from the repo root (the helpers call `docker compose`).

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export CT_WORK="${CT_WORK:-${TMPDIR:-/tmp}/p0-1-cancelled-token-work}"
export CT_VPS_DB="$CT_WORK/vps/agentwrit.db"
export CT_VPS_KEY="$CT_WORK/vps/signing.key"
export EVIDENCE_DIR="tests/p0-1-cancelled-token/evidence"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

( umask 077; mkdir -p "$CT_WORK/vps" "$CT_WORK/agents" )
if [ ! -s "$CT_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$CT_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$CT_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# ---------------------------------------------------------------- mode, log, restart, lock

# ct_mode container|vps  - remembers which broker the helpers talk to, in a file.
ct_mode() {
  case "$1" in
    container|vps) echo "$1" > "$CT_WORK/mode"; echo "mode: $1" ;;
    *) echo "usage: ct_mode container|vps"; return 1 ;;
  esac
}

# ct_wait_health - waits up to 30 seconds for the broker to answer health.
ct_wait_health() {
  local i code
  for i in $(seq 1 30); do
    code="$(curl -s -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within 30 seconds (last HTTP $code)"
  return 1
}

# ct_vps_start / ct_vps_stop - the compiled broker on the host, same database and signing key
# on every start, so a restart keeps everything that was saved.
ct_vps_start() {
  env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$CT_VPS_DB" AA_SIGNING_KEY_PATH="$CT_VPS_KEY" \
    AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker >> "$CT_WORK/vps/broker.log" 2>&1 &
  echo $! > "$CT_WORK/vps/broker.pid"
  ct_wait_health
}
ct_vps_stop() {
  if [ -s "$CT_WORK/vps/broker.pid" ]; then
    kill "$(cat "$CT_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$CT_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}

# ct_restart - what a deploy or a crash does to the broker: stop it and start it again.
ct_restart() {
  if [ "$(cat "$CT_WORK/mode")" = "container" ]; then
    docker compose restart broker >/dev/null 2>&1
  else
    ct_vps_stop
    ct_vps_start >/dev/null
  fi
  ct_wait_health
}

# ct_log - the broker's own log (container: docker logs; vps: the log file).
ct_log() {
  if [ "$(cat "$CT_WORK/mode")" = "container" ]; then
    docker compose logs --no-log-prefix broker 2>&1
  else
    cat "$CT_WORK/vps/broker.log"
  fi
}

# ct_log_count PATTERN - how many broker log lines match (grep -E, case-insensitive).
ct_log_count() {
  ct_log | grep -c -i -E "$1"
}

# ct_log_show PATTERN - the matching log lines, long ids shortened so evidence holds no full id.
ct_log_show() {
  ct_log | grep -i -E "$1" | sed -E 's/(target|jti|id)=[0-9A-Za-z:_./-]{12,}/\1=<id>/g' | cut -c1-220
}

# ct_lock_db - from a second program, holds an exclusive lock on the broker's database until
# ct_unlock_db is called (or 300 seconds pass, so a forgotten lock cannot strand a broker).
# This is what a busy disk or a long backup looks like to the broker. Same method as the
# 11 Nov check c06. Container: the sqlite3 tool inside the broker image. VPS: sqlite3 on the host.
ct_lock_db() {
  if [ "$(cat "$CT_WORK/mode")" = "container" ]; then
    docker compose exec -T broker rm -f /tmp/ct-lock-release
    docker compose exec -T -d broker sh -c 'i=0; (echo "BEGIN EXCLUSIVE;"; while [ ! -e /tmp/ct-lock-release ] && [ $i -lt 300 ]; do sleep 1; i=$((i+1)); done; echo "COMMIT;") | sqlite3 /data/data.db'
  else
    rm -f "$CT_WORK/vps/lock-release"
    nohup sh -c 'i=0; (echo "BEGIN EXCLUSIVE;"; while [ ! -e "$1" ] && [ $i -lt 300 ]; do sleep 1; i=$((i+1)); done; echo "COMMIT;") | sqlite3 "$2"' _ "$CT_WORK/vps/lock-release" "$CT_VPS_DB" >/dev/null 2>&1 &
  fi
  sleep 2
  echo "database lock: HELD"
}
ct_unlock_db() {
  if [ "$(cat "$CT_WORK/mode")" = "container" ]; then
    docker compose exec -T broker touch /tmp/ct-lock-release
  else
    touch "$CT_WORK/vps/lock-release"
  fi
  sleep 2
  echo "database lock: RELEASED"
}

# ---------------------------------------------------------------- requests

# Shows a JSON file with every credential value replaced, so evidence never holds a live
# secret. Non-JSON bodies are shown as they are.
ct_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# ct_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]
# Sends exactly one request (30 second limit, so a hung broker shows up as a failure rather
# than a frozen test) and prints "METHOD PATH -> HTTP code" and the redacted body. The raw
# body is kept in $CT_WORK/last.body, the code in $CT_LAST_CODE.
ct_call() {
  local method="$1" path="$2" tokfile="${3:-none}" body="${4:-}"
  local out="$CT_WORK/last.body"
  local args=(-s --max-time 30 -o "$out" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  if [ "$tokfile" != "none" ]; then
    args+=(-H "Authorization: Bearer $(cat "$tokfile")")
  fi
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  CT_LAST_CODE="$(curl "${args[@]}")"
  echo "$method $path -> HTTP $CT_LAST_CODE"
  ct_show "$out"
}

# ct_exit COMMAND... - runs a command, shows its output (stdout and stderr together, kept in
# $CT_WORK/last.out) and then its exit code on its own line: "exit code: N".
ct_exit() {
  "$@" > "$CT_WORK/last.out" 2>&1
  local rc=$?
  cat "$CT_WORK/last.out"
  echo "exit code: $rc"
}

# ct_metric_release - the broker's count of releases recorded as done (or "absent" before the first).
ct_metric_release() {
  local line
  line="$(curl -s --max-time 15 "$BROKER_URL/v1/metrics" | grep 'agentwrit_tokens_revoked_total{level="release"}')"
  echo "releases counted: ${line##* }"
}

# ---------------------------------------------------------------- agents and tokens

# ct_jti_of TOKEN - the token's own id (the "jti" claim), read from the token's middle part.
ct_jti_of() {
  jq -r -R 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson | .jti' <<<"$1"
}

# ct_register_agent NAME SCOPE_JSON_ARRAY
# Emulates a production app and agent. The app (credentials saved by the operator step in
# $CT_WORK/app.json, written with: ./bin/awrit --json app register ... > "$CT_WORK/app.json")
# signs in, asks for a launch token (POST /v1/app/launch-tokens), and the agent proves its
# identity with a fresh Ed25519 key (./bin/edsign) at POST /v1/register. Run it straight away:
# the challenge lives 30 seconds. Files written under $CT_WORK/agents/:
#   NAME.json (registration answer) NAME.token NAME.jti NAME.task
# Prints expires_in so a tester can see how long the token will last. Agent tokens expire; an
# expired token looks exactly like a cancelled one, so stories must finish inside that time.
ct_register_agent() {
  local name="$1" scope="$2" task="p01-task-$1" code lt nonce sig d="$CT_WORK/agents"
  code="$(curl -s --max-time 30 -o "$CT_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$CT_WORK/app.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$CT_WORK/last.body" > "$CT_WORK/app.token"
  echo "POST /v1/app/auth -> HTTP $code"
  code="$(curl -s --max-time 30 -o "$CT_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/launch-tokens" \
    -H "Authorization: Bearer $(cat "$CT_WORK/app.token")" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg n "p01-$name" --argjson sc "$scope" '{agent_name:$n, allowed_scope:$sc, max_ttl:900, ttl:60}')")"
  lt="$(jq -r '.launch_token // empty' "$CT_WORK/last.body")"
  echo "POST /v1/app/launch-tokens -> HTTP $code"
  nonce="$(curl -s --max-time 30 "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s --max-time 30 -o "$d/$name.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "$task" --argjson sc "$scope" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"p01-orch", task_id:$t, requested_scope:$sc}')")"
  jq -r '.access_token // empty' "$d/$name.json" > "$d/$name.token"
  ct_jti_of "$(cat "$d/$name.token")" > "$d/$name.jti"
  echo "$task" > "$d/$name.task"
  echo "POST /v1/register -> HTTP $code (agent $name, token lasts $(jq -r .expires_in "$d/$name.json") seconds)"
}

# ct_delegate FROM_NAME TO_NAME NEW_NAME SCOPE_JSON_ARRAY
# Agent FROM hands a narrower token to agent TO (POST /v1/delegate). The delegated token is
# saved as NEW_NAME (.token and .jti). Used to build a delegation chain for the "chain" cancel.
ct_delegate() {
  local d="$CT_WORK/agents" code
  code="$(curl -s --max-time 30 -o "$d/$3.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/delegate" \
    -H "Authorization: Bearer $(cat "$d/$1.token")" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg to "$(jq -r .agent_id "$d/$2.json")" --argjson sc "$4" '{delegate_to:$to, scope:$sc, ttl:600}')")"
  jq -r '.access_token // empty' "$d/$3.json" > "$d/$3.token"
  ct_jti_of "$(cat "$d/$3.token")" > "$d/$3.jti"
  echo "POST /v1/delegate -> HTTP $code (delegated token saved as $3)"
}

# ct_val KIND NAME - one stored value for a story's command line: jti | agent | task.
ct_val() {
  case "$1" in
    jti)   cat "$CT_WORK/agents/$2.jti" ;;
    agent) jq -r .agent_id "$CT_WORK/agents/$2.json" ;;
    task)  cat "$CT_WORK/agents/$2.task" ;;
    *) echo "usage: ct_val jti|agent|task NAME"; return 1 ;;
  esac
}

# ct_valid NAME - what a resource server would be told: asks the broker (POST /v1/token/validate,
# no sign-in needed) about $CT_WORK/agents/NAME.token and prints only "NAME: valid=true|false".
ct_valid() {
  local out
  out="$(curl -s --max-time 30 -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$(cat "$CT_WORK/agents/$1.token")" '{token:$t}')" | jq -r '.valid')"
  echo "$1: valid=$out"
}

# ct_keep_new_token NAME - after a renew answer is in $CT_WORK/last.body, saves the new token
# as NAME.new (.token and .jti). Prints whether a new token was present.
ct_keep_new_token() {
  local d="$CT_WORK/agents" t
  t="$(jq -r '.access_token // empty' "$CT_WORK/last.body")"
  if [ -z "$t" ]; then
    echo "no new token in the answer"
    : > "$d/$1.new.token"
    return 0
  fi
  echo "$t" > "$d/$1.new.token"
  ct_jti_of "$t" > "$d/$1.new.jti"
  echo "new token saved as $1.new"
}

# ct_audit EVENT_TYPE jti|agent NAME - Operator view: the audit trail for one event type and
# one token (cancel entries are filed under the token id or the agent id that was cancelled;
# release and renew entries under the agent id). Uses ./bin/awrit, so output is the operator's.
ct_audit() {
  local key
  if [ "$2" = "jti" ]; then key="$(ct_val jti "$3")"; else key="$(ct_val agent "$3")"; fi
  ./bin/awrit audit events --event-type "$1" --agent-id "$key" 2>&1
}

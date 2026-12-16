#!/usr/bin/env bash
# Environment and small helpers for the P0-4 "only agent tokens can be renewed" acceptance stories.
#
# Source it once per shell, from the repo root:   source tests/p0-4-admin-app-renewal/env.sh
# (A fresh shell per command is normal for agents, so it is cheap to source again; everything
# that must survive between commands lives in files under $P4_WORK, never in shell variables.)
#
# What is deliberately NOT here:
#   - No admin secret. A random one is generated on first use into $P4_WORK/admin-secret
#     (mode 600) and read back on every later source, so the same broker keeps the same secret.
#     Delete $P4_WORK to start clean.
#   - No AA_ADMIN_TOKEN_TTL, AA_SEED_TOKENS, AA_DB_PATH or AA_BIND_ADDRESS exports. Those are
#     broker settings that change per story group; p4_broker passes them to one broker start
#     only, so a forgotten export can never leak into a later story.
#
# Personas: helpers only do plumbing (send one request, sign an app in, start the broker with
# one setting). Each story says which persona is acting. Operator steps run ./bin/awrit in the
# story text itself; App, Developer and Security Reviewer steps use curl through these helpers.
#
# Two modes. Tell the helpers which one is running with:   p4_mode container    or    p4_mode vps
# Container mode must be started from the repo root (the helpers call `docker compose`).
#
# Three broker settings (p4_broker default | short-ttl | seed):
#   default    - as shipped.
#   short-ttl  - operator (admin) tokens live 15 seconds: AA_ADMIN_TOKEN_TTL=15 (AC-03, AC-06).
#                docker-compose.yml does not pass AA_ADMIN_TOKEN_TTL into the container, so in
#                container mode the helper writes a small compose override file in $P4_WORK
#                that adds it, and points COMPOSE_FILE at both files. The repo is not edited.
#   seed       - development seed tokens on: AA_SEED_TOKENS=true (AC-04). docker-compose.yml
#                already passes AA_SEED_TOKENS from the shell, so the helper sets it for that
#                one start only.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export P4_WORK="${P4_WORK:-${TMPDIR:-/tmp}/p0-4-admin-app-renewal-work}"
export P4_VPS_DB="$P4_WORK/vps/agentwrit.db"
export P4_VPS_KEY="$P4_WORK/vps/signing.key"
export EVIDENCE_DIR="tests/p0-4-admin-app-renewal/evidence"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

( umask 077; mkdir -p "$P4_WORK/vps" "$P4_WORK/tokens" "$P4_WORK/apps" "$P4_WORK/agents" )
if [ ! -s "$P4_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$P4_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$P4_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# ---------------------------------------------------------------- mode and broker

# p4_mode container|vps - remembers which broker the helpers talk to, in a file.
p4_mode() {
  case "$1" in
    container|vps) echo "$1" > "$P4_WORK/mode"; echo "mode: $1" ;;
    *) echo "usage: p4_mode container|vps"; return 1 ;;
  esac
}

# p4_wait_health - waits up to 30 seconds for the broker to answer health.
p4_wait_health() {
  local i code
  for i in $(seq 1 30); do
    code="$(curl -s -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within 30 seconds (last HTTP $code)"
  return 1
}

# p4_vps_stop - stops the compiled broker started by p4_broker (bare-binary mode).
p4_vps_stop() {
  if [ -s "$P4_WORK/vps/broker.pid" ]; then
    kill "$(cat "$P4_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$P4_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}

# p4_broker default|short-ttl|seed - (re)starts the broker in the current mode with exactly one
# of the three settings, keeping the same database, signing key and admin secret, then waits
# for health and prints the setting it used.
#   container: `docker compose up -d --force-recreate broker` on the image already built by
#              ./scripts/stack_up.sh (no rebuild). short-ttl adds an override file via
#              COMPOSE_FILE; seed sets AA_SEED_TOKENS=true for this command only.
#   vps:       ./bin/broker on the host with the setting passed inline to this start only.
p4_broker() {
  local setting="$1" extra=()
  case "$setting" in
    default)   ;;
    short-ttl) extra=(AA_ADMIN_TOKEN_TTL=15) ;;
    seed)      extra=(AA_SEED_TOKENS=true) ;;
    *) echo "usage: p4_broker default|short-ttl|seed"; return 1 ;;
  esac
  if [ "$(cat "$P4_WORK/mode")" = "container" ]; then
    if [ "$setting" = "short-ttl" ]; then
      printf 'services:\n  broker:\n    environment:\n      - AA_ADMIN_TOKEN_TTL=15\n' > "$P4_WORK/admin-ttl-15.override.yml"
      env COMPOSE_FILE="docker-compose.yml:$P4_WORK/admin-ttl-15.override.yml" \
        docker compose up -d --force-recreate broker >/dev/null 2>&1
    else
      env "${extra[@]}" docker compose up -d --force-recreate broker >/dev/null 2>&1
    fi
  else
    p4_vps_stop >/dev/null
    : > "$P4_WORK/vps/broker.log"
    env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P4_VPS_DB" AA_SIGNING_KEY_PATH="$P4_VPS_KEY" \
      AA_BIND_ADDRESS=127.0.0.1 "${extra[@]}" nohup ./bin/broker >> "$P4_WORK/vps/broker.log" 2>&1 &
    echo $! > "$P4_WORK/vps/broker.pid"
  fi
  echo "$setting" > "$P4_WORK/setting"
  echo "broker setting: $setting (mode: $(cat "$P4_WORK/mode"))"
  p4_wait_health
}

# p4_log - the broker's own log (container: docker logs; vps: the log file of the last start).
p4_log() {
  if [ "$(cat "$P4_WORK/mode")" = "container" ]; then
    docker compose logs --no-log-prefix broker 2>&1
  else
    cat "$P4_WORK/vps/broker.log"
  fi
}

# p4_capture_seed - reads the development seed operator token the broker printed at startup
# (line SEED_ADMIN_TOKEN=...) into $P4_WORK/tokens/seed.token. Never prints the token itself.
p4_capture_seed() {
  p4_log | grep '^SEED_ADMIN_TOKEN=' | tail -1 | cut -d= -f2- > "$P4_WORK/tokens/seed.token"
  if [ -s "$P4_WORK/tokens/seed.token" ]; then
    echo "seed operator token captured ($(tr -d '\n' < "$P4_WORK/tokens/seed.token" | wc -c | tr -d ' ') characters, not shown)"
    date +%s > "$P4_WORK/tokens/seed.issued"
  else
    echo "NO seed operator token found in the broker log"
    return 1
  fi
}

# p4_log_has NAME - how many broker log lines contain the text of token NAME (expected 0).
p4_log_has() {
  p4_log | grep -c -F -f "$P4_WORK/tokens/$1.token"
}

# ---------------------------------------------------------------- requests

# p4_show FILE - a JSON body with every credential value replaced, so evidence never holds a
# live secret. Non-JSON bodies are shown as they are.
p4_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token|secret)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# p4_call METHOD PATH [TOKEN_NAME|none] [JSON_BODY]
# Sends exactly one request (30 second limit) with the token in $P4_WORK/tokens/TOKEN_NAME.token
# as the Bearer token, and prints "METHOD PATH -> HTTP code" and the redacted body. The raw body
# is kept in $P4_WORK/last.body and the code in $P4_WORK/last.code.
p4_call() {
  local method="$1" path="$2" tok="${3:-none}" body="${4:-}"
  local args=(-s --max-time 30 -o "$P4_WORK/last.body" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  if [ "$tok" != "none" ]; then
    args+=(-H "Authorization: Bearer $(cat "$P4_WORK/tokens/$tok.token")")
  fi
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  curl "${args[@]}" > "$P4_WORK/last.code"
  echo "$method $path -> HTTP $(cat "$P4_WORK/last.code")"
  p4_show "$P4_WORK/last.body"
}

# p4_claims TOKEN_NAME - who owns a token and how long it lives, read from the token's middle
# part (no signature check; display only): sub, scope, and exp minus iat in seconds.
p4_claims() {
  jq -r -R 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson
    | "owner (sub): \(.sub)\nscope: \(.scope|tostring)\nlifetime (exp - iat): \(.exp - .iat) seconds"' \
    < "$P4_WORK/tokens/$1.token"
}

# p4_admin_token NAME - Security Reviewer: obtains a live operator token the way a thief would
# see one in transit (the same POST /v1/admin/auth the operator tool sends) and keeps it in
# $P4_WORK/tokens/NAME.token with the time it was issued. Prints status and expires_in only.
p4_admin_token() {
  local code
  code="$(curl -s --max-time 30 -o "$P4_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/admin/auth" \
    -H "Content-Type: application/json" -d "$(jq -nc --arg s "$AA_ADMIN_SECRET" '{secret:$s}')")"
  jq -r '.access_token // empty' "$P4_WORK/last.body" > "$P4_WORK/tokens/$1.token"
  date +%s > "$P4_WORK/tokens/$1.issued"
  echo "POST /v1/admin/auth -> HTTP $code (operator token saved as $1, expires_in=$(jq -r '.expires_in // "?"' "$P4_WORK/last.body"))"
}

# p4_app_token APP NAME - App: signs in with the client id and secret the operator saved in
# $P4_WORK/apps/APP.json (POST /v1/app/auth) and keeps the token as NAME. Prints status,
# expires_in and scopes only.
p4_app_token() {
  local code
  code="$(curl -s --max-time 30 -o "$P4_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$P4_WORK/apps/$1.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$P4_WORK/last.body" > "$P4_WORK/tokens/$2.token"
  date +%s > "$P4_WORK/tokens/$2.issued"
  echo "POST /v1/app/auth -> HTTP $code (app token saved as $2, expires_in=$(jq -r '.expires_in // "?"' "$P4_WORK/last.body"), scopes=$(jq -c '.scopes // []' "$P4_WORK/last.body"))"
}

# p4_launch TOKEN_NAME - App: asks for a launch token for one "read data" agent with its own
# token (POST /v1/app/launch-tokens). This is the app token's own everyday route.
p4_launch() {
  # No max_ttl: P04-S7 uses an app with token_ttl 60, which may not ask for 300
  # (NEW-APP-N1). The default is cut to the app's limit; 1800 s apps still get 300.
  p4_call POST /v1/app/launch-tokens "$1" '{"agent_name":"p04-agent","allowed_scope":["read:data:*"],"ttl":30}'
}

# p4_audit_route TOKEN_NAME - the operator token's own route (GET /v1/audit/events), one event.
p4_audit_route() {
  local code
  code="$(curl -s --max-time 30 -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/audit/events?limit=1" \
    -H "Authorization: Bearer $(cat "$P4_WORK/tokens/$1.token")")"
  echo "GET /v1/audit/events with $1 -> HTTP $code"
}

# p4_renew TOKEN_NAME - asks the broker to renew token NAME (POST /v1/token/renew), prints the
# status and the redacted answer, then says whether a new token came back. A new token, if
# any, is saved as NAME.new.
p4_renew() {
  local t
  p4_call POST /v1/token/renew "$1"
  t="$(jq -r '.access_token // empty' "$P4_WORK/last.body" 2>/dev/null)"
  if [ -n "$t" ]; then
    echo "$t" > "$P4_WORK/tokens/$1.new.token"
    echo "new token in the answer: YES (saved as $1.new)"
  else
    echo "new token in the answer: no"
  fi
}

# p4_thief_loop TOKEN_NAME - AC-03. A thief holding a copy of operator token NAME tries to renew
# it every 5 seconds for 30 seconds (7 attempts). After each attempt the same token is also
# tried on the operator's own route (audit). One line per attempt, timed from when the token
# was issued: "t+Ns renew -> HTTP x (new token: yes|no) | audit route -> HTTP y".
p4_thief_loop() {
  local name="$1" issued i rc ac newtok
  issued="$(cat "$P4_WORK/tokens/$name.issued")"
  for i in 1 2 3 4 5 6 7; do
    rc="$(curl -s --max-time 10 -o "$P4_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/token/renew" \
      -H "Authorization: Bearer $(cat "$P4_WORK/tokens/$name.token")")"
    if jq -e '.access_token' "$P4_WORK/last.body" >/dev/null 2>&1; then newtok=YES; else newtok=no; fi
    ac="$(curl -s --max-time 10 -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/audit/events?limit=1" \
      -H "Authorization: Bearer $(cat "$P4_WORK/tokens/$name.token")")"
    echo "t+$(( $(date +%s) - issued ))s  renew -> HTTP $rc (new token: $newtok) | audit route -> HTTP $ac | detail: $(jq -r '.detail // "-"' "$P4_WORK/last.body" 2>/dev/null)"
    if [ "$i" -lt 7 ]; then sleep 5; fi
  done
}

# p4_exit COMMAND... - runs a command, shows its output (kept in $P4_WORK/last.out) and then its
# exit code on its own line: "exit code: N".
p4_exit() {
  "$@" > "$P4_WORK/last.out" 2>&1
  local rc=$?
  cat "$P4_WORK/last.out"
  echo "exit code: $rc"
}

# p4_count_text FILE TOKEN_NAME - how many lines of FILE contain the text of token NAME
# (used to prove an audit listing holds no token). Prints a number.
p4_count_text() {
  grep -c -F -f "$P4_WORK/tokens/$2.token" "$1"
}

# ---------------------------------------------------------------- agents (S9 only)

# p4_register_agent APP NAME SCOPE_JSON_ARRAY
# Emulates a production app and agent: the app (credentials in $P4_WORK/apps/APP.json) signs in,
# asks for a launch token, and the agent proves its identity with a fresh Ed25519 key
# (./bin/edsign) at POST /v1/register. Files: $P4_WORK/agents/NAME.json and tokens/NAME.token.
p4_register_agent() {
  local app="$1" name="$2" scope="$3" code lt nonce sig
  p4_app_token "$app" "$app-for-$name" >/dev/null
  code="$(curl -s --max-time 30 -o "$P4_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/launch-tokens" \
    -H "Authorization: Bearer $(cat "$P4_WORK/tokens/$app-for-$name.token")" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg n "p04-$name" --argjson sc "$scope" '{agent_name:$n, allowed_scope:$sc, max_ttl:900, ttl:30}')")"
  lt="$(jq -r '.launch_token // empty' "$P4_WORK/last.body")"
  echo "POST /v1/app/launch-tokens -> HTTP $code"
  nonce="$(curl -s --max-time 30 "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s --max-time 30 -o "$P4_WORK/agents/$name.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "p04-task-$name" --argjson sc "$scope" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"p04-orch", task_id:$t, requested_scope:$sc}')")"
  jq -r '.access_token // empty' "$P4_WORK/agents/$name.json" > "$P4_WORK/tokens/$name.token"
  echo "POST /v1/register -> HTTP $code (agent $name, token lasts $(jq -r '.expires_in // "?"' "$P4_WORK/agents/$name.json") seconds)"
}

# p4_delegate FROM TO NEW SCOPE_JSON_ARRAY - agent FROM hands a narrower token to agent TO
# (POST /v1/delegate). The delegated token is saved as tokens/NEW.token.
p4_delegate() {
  local code
  code="$(curl -s --max-time 30 -o "$P4_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/delegate" \
    -H "Authorization: Bearer $(cat "$P4_WORK/tokens/$1.token")" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg to "$(jq -r .agent_id "$P4_WORK/agents/$2.json")" --argjson sc "$4" '{delegate_to:$to, scope:$sc, ttl:600}')")"
  jq -r '.access_token // empty' "$P4_WORK/last.body" > "$P4_WORK/tokens/$3.token"
  echo "POST /v1/delegate -> HTTP $code (delegated token saved as $3)"
}

# p4_valid TOKEN_NAME - what a resource server would be told (POST /v1/token/validate, no
# sign-in needed). Prints only "NAME: valid=true|false".
p4_valid() {
  local out
  out="$(curl -s --max-time 30 -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$(cat "$P4_WORK/tokens/$1.token")" '{token:$t}')" | jq -r '.valid')"
  echo "$1: valid=$out"
}

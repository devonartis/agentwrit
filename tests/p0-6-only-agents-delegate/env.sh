#!/usr/bin/env bash
# Environment and small helpers for the P0-6 acceptance stories:
# "only agents delegate; agents never hold operator or app permissions; operator and app
# routes check who is asking".
#
# Source it once per shell, from the repo root:   source tests/p0-6-only-agents-delegate/env.sh
# Everything that must survive between commands lives in files under $P6_WORK, never in
# shell variables.
#
# Deliberately NOT here: any secret. A random admin secret is generated on first use into
# $P6_WORK/admin-secret (mode 600) and read back on every later source. Delete $P6_WORK to
# start clean.
#
# Personas: helpers only do plumbing (send one request, sign an app in, start a broker).
# Each story says which persona is acting. Operator steps run ./bin/awrit in the story text
# itself; App, Developer and Security Reviewer steps use curl through these helpers.
#
# Two modes:   p6_mode container   or   p6_mode vps   (container commands run from the repo root)
#
# Two broker versions (p6_broker new|prev), always on the SAME database and signing key, which
# is what "upgrade in place" means:
#   new  - this branch: ./bin/broker (vps) or the image built by ./scripts/stack_up.sh (container).
#   prev - develop 6a3c10b, the last version before P0-6: ./bin/broker-prev (vps) or image
#          agentwrit-broker:prev (container). Built once by p6_build_prev from a separate git
#          worktree; the repo checkout is not touched.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export P6_WORK="${P6_WORK:-${TMPDIR:-/tmp}/p0-6-only-agents-delegate-work}"
export P6_VPS_DB="$P6_WORK/vps/agentwrit.db"
export P6_VPS_KEY="$P6_WORK/vps/signing.key"
export P6_PREV_COMMIT="6a3c10b"
export EVIDENCE_DIR="tests/p0-6-only-agents-delegate/evidence"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

( umask 077; mkdir -p "$P6_WORK/vps" "$P6_WORK/tokens" "$P6_WORK/apps" "$P6_WORK/agents" "$P6_WORK/lt" )
if [ ! -s "$P6_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$P6_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$P6_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# ---------------------------------------------------------------- mode and broker

# p6_mode container|vps - remembers which broker the helpers talk to, in a file.
p6_mode() {
  case "$1" in
    container|vps) echo "$1" > "$P6_WORK/mode"; echo "mode: $1" ;;
    *) echo "usage: p6_mode container|vps"; return 1 ;;
  esac
}

# p6_wait_health - waits up to 30 seconds for the broker to answer health.
p6_wait_health() {
  local i code
  for i in $(seq 1 30); do
    code="$(curl -s -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within 30 seconds (last HTTP $code)"
  return 1
}

# p6_vps_stop - stops the compiled broker started by p6_broker (bare-binary mode).
p6_vps_stop() {
  if [ -s "$P6_WORK/vps/broker.pid" ]; then
    kill "$(cat "$P6_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$P6_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}

# p6_build_prev - builds the previous broker version (develop 6a3c10b) once: a git worktree
# at $P6_WORK/prev-src, the binary ./bin/broker-prev and the image agentwrit-broker:prev.
# Prints the commit and the Go version it was built with.
p6_build_prev() {
  if [ ! -d "$P6_WORK/prev-src" ]; then
    git worktree add --detach "$P6_WORK/prev-src" "$P6_PREV_COMMIT" >/dev/null 2>&1 || { echo "worktree add failed"; return 1; }
  fi
  echo "previous source at commit $(git -C "$P6_WORK/prev-src" rev-parse --short HEAD)"
  ( cd "$P6_WORK/prev-src" && go build -o "$OLDPWD/bin/broker-prev" ./cmd/broker ) || { echo "go build failed"; return 1; }
  echo "built ./bin/broker-prev ($(go version ./bin/broker-prev | awk '{print $2}'))"
  docker build -q -t agentwrit-broker:prev --target broker "$P6_WORK/prev-src" >/dev/null || { echo "docker build failed"; return 1; }
  echo "built image agentwrit-broker:prev"
}

# p6_broker new|prev - (re)starts the broker in the current mode on the same database, signing
# key and admin secret, waits for health and prints which version is running.
#   container: new  = `docker compose up -d --no-build --force-recreate broker` on the image
#                     built by ./scripts/stack_up.sh;
#              prev = the same with a compose override file pointing at agentwrit-broker:prev.
#   vps:       ./bin/broker or ./bin/broker-prev on the host.
p6_broker() {
  local version="$1" bin
  case "$version" in
    new)  bin=./bin/broker ;;
    prev) bin=./bin/broker-prev ;;
    *) echo "usage: p6_broker new|prev"; return 1 ;;
  esac
  if [ "$(cat "$P6_WORK/mode")" = "container" ]; then
    if [ "$version" = "prev" ]; then
      printf 'services:\n  broker:\n    image: agentwrit-broker:prev\n    pull_policy: never\n' > "$P6_WORK/prev.override.yml"
      env COMPOSE_FILE="docker-compose.yml:$P6_WORK/prev.override.yml" \
        docker compose up -d --no-build --force-recreate broker >/dev/null 2>&1
    else
      docker compose up -d --no-build --force-recreate broker >/dev/null 2>&1
    fi
  else
    p6_vps_stop >/dev/null
    : > "$P6_WORK/vps/broker.log"
    env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P6_VPS_DB" AA_SIGNING_KEY_PATH="$P6_VPS_KEY" \
      AA_BIND_ADDRESS=127.0.0.1 nohup "$bin" >> "$P6_WORK/vps/broker.log" 2>&1 &
    echo $! > "$P6_WORK/vps/broker.pid"
  fi
  echo "$version" > "$P6_WORK/version"
  echo "broker version: $version (mode: $(cat "$P6_WORK/mode"))"
  p6_wait_health
}

# ---------------------------------------------------------------- requests

# p6_show FILE - a JSON body with every credential value replaced, so evidence never holds a
# live secret. Non-JSON bodies are shown as they are.
p6_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token|secret)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# p6_call METHOD PATH [TOKEN_NAME|none] [JSON_BODY]
# Sends exactly one request with the token in $P6_WORK/tokens/TOKEN_NAME.token as the Bearer
# token, prints "METHOD PATH -> HTTP code" and the redacted body. Raw body in $P6_WORK/last.body.
p6_call() {
  local method="$1" path="$2" tok="${3:-none}" body="${4:-}"
  local args=(-s --max-time 30 -o "$P6_WORK/last.body" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  if [ "$tok" != "none" ]; then
    args+=(-H "Authorization: Bearer $(cat "$P6_WORK/tokens/$tok.token")")
  fi
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  curl "${args[@]}" > "$P6_WORK/last.code"
  echo "$method $path -> HTTP $(cat "$P6_WORK/last.code")"
  p6_show "$P6_WORK/last.body"
}

# p6_claims TOKEN_NAME - who owns a token, what it may do and how long it lives, read from the
# token's middle part (display only, no signature check).
p6_claims() {
  jq -r -R 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson
    | "owner (sub): \(.sub)\nscope: \(.scope|tostring)\nlifetime (exp - iat): \(.exp - .iat) seconds"' \
    < "$P6_WORK/tokens/$1.token"
}

# p6_admin_token NAME - a live operator token (the same POST /v1/admin/auth the operator tool
# sends), kept as NAME. Prints status and expires_in only.
p6_admin_token() {
  local code
  code="$(curl -s --max-time 30 -o "$P6_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/admin/auth" \
    -H "Content-Type: application/json" -d "$(jq -nc --arg s "$AA_ADMIN_SECRET" '{secret:$s}')")"
  jq -r '.access_token // empty' "$P6_WORK/last.body" > "$P6_WORK/tokens/$1.token"
  echo "POST /v1/admin/auth -> HTTP $code (operator token saved as $1, expires_in=$(jq -r '.expires_in // "?"' "$P6_WORK/last.body"))"
}

# p6_app_token APP NAME - App: signs in with the client id and secret the operator saved in
# $P6_WORK/apps/APP.json (POST /v1/app/auth) and keeps the token as NAME.
p6_app_token() {
  local code
  code="$(curl -s --max-time 30 -o "$P6_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$P6_WORK/apps/$1.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$P6_WORK/last.body" > "$P6_WORK/tokens/$2.token"
  echo "POST /v1/app/auth -> HTTP $code (app token saved as $2, expires_in=$(jq -r '.expires_in // "?"' "$P6_WORK/last.body"))"
}

# p6_launch TOKEN_NAME LT_NAME SCOPE_JSON_ARRAY - asks POST /v1/app/launch-tokens with token
# TOKEN_NAME for one agent with the given allowed scope; a launch token, if any, is kept as
# $P6_WORK/lt/LT_NAME.lt. Prints status and the redacted answer.
p6_launch() {
  p6_call POST /v1/app/launch-tokens "$1" \
    "$(jq -nc --arg n "p06-$2" --argjson sc "$3" '{agent_name:$n, allowed_scope:$sc, max_ttl:900, ttl:600}')"
  jq -r '.launch_token // empty' "$P6_WORK/last.body" > "$P6_WORK/lt/$2.lt"
}

# p6_register LT_NAME NAME SCOPE_JSON_ARRAY - an agent proves its identity with a fresh
# Ed25519 key (./bin/edsign) and registers with launch token LT_NAME, requesting the scope.
# The agent's answer is kept in $P6_WORK/agents/NAME.json and its token as NAME.
p6_register() {
  local lt="$1" name="$2" scope="$3" code nonce sig
  nonce="$(curl -s --max-time 30 "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s --max-time 30 -o "$P6_WORK/agents/$name.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$(cat "$P6_WORK/lt/$lt.lt")" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "p06-task-$name" --argjson sc "$scope" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"p06-orch", task_id:$t, requested_scope:$sc}')")"
  jq -r '.access_token // empty' "$P6_WORK/agents/$name.json" > "$P6_WORK/tokens/$name.token"
  echo "POST /v1/register -> HTTP $code (agent $name)"
  p6_show "$P6_WORK/agents/$name.json"
}

# p6_register_agent APP NAME SCOPE_JSON_ARRAY - emulates a production app and agent in one
# step: the app signs in, asks for a launch token with SCOPE, the agent registers with SCOPE.
p6_register_agent() {
  # Output goes to files first: piping a helper into `head` can stop it before
  # it has saved the launch token (found on the first live run).
  p6_app_token "$1" "$1-for-$2" >/dev/null
  p6_launch "$1-for-$2" "$2" "$3" > "$P6_WORK/last.launch.out"
  head -1 "$P6_WORK/last.launch.out"
  p6_register "$2" "$2" "$3" > "$P6_WORK/last.register.out"
  head -1 "$P6_WORK/last.register.out"
}

# p6_agent_id NAME - the agent id (SPIFFE id) of registered agent NAME.
p6_agent_id() {
  jq -r '.agent_id // empty' "$P6_WORK/agents/$1.json"
}

# p6_delegate FROM_TOKEN TO_AGENT NEW_NAME SCOPE_JSON_ARRAY - the holder of token FROM_TOKEN
# asks POST /v1/delegate to hand SCOPE to registered agent TO_AGENT. A token, if any, is kept
# as NEW_NAME. Prints status, redacted answer and whether a token came back.
p6_delegate() {
  p6_call POST /v1/delegate "$1" \
    "$(jq -nc --arg to "$(p6_agent_id "$2")" --argjson sc "$4" '{delegate_to:$to, scope:$sc, ttl:600}')"
  jq -r '.access_token // empty' "$P6_WORK/last.body" > "$P6_WORK/tokens/$3.token"
  if [ -s "$P6_WORK/tokens/$3.token" ]; then echo "token in the answer: YES (saved as $3)"; else echo "token in the answer: no"; fi
}

# p6_route TOKEN_NAME revoke|audit|apps|launch - uses token NAME on one operator or app route
# (AC-07) with a harmless request, and prints the status and redacted answer.
#   revoke - POST /v1/revoke for a made-up token id   (needs admin:revoke:*)
#   audit  - GET /v1/audit/events?limit=1              (needs admin:audit:*)
#   apps   - POST /v1/admin/apps registering "p06-probe" (needs admin:launch-tokens:*)
#   launch - POST /v1/app/launch-tokens for read:data:* (needs app:launch-tokens:*)
p6_route() {
  case "$2" in
    revoke) p6_call POST /v1/revoke "$1" '{"level":"token","target":"p06-probe-not-a-real-jti"}' ;;
    audit)  p6_call GET "/v1/audit/events?limit=1" "$1" | head -1 ;;
    apps)   p6_call POST /v1/admin/apps "$1" '{"name":"p06-probe","scopes":["read:data:*"]}' ;;
    launch) p6_call POST /v1/app/launch-tokens "$1" '{"agent_name":"p06-probe","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":30}' ;;
    *) echo "usage: p6_route TOKEN revoke|audit|apps|launch"; return 1 ;;
  esac
}

# p6_valid TOKEN_NAME - what a resource server would be told (POST /v1/token/validate).
p6_valid() {
  local out
  out="$(curl -s --max-time 30 -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$(cat "$P6_WORK/tokens/$1.token")" '{token:$t}')" | jq -r '.valid')"
  echo "$1: valid=$out"
}

# p6_exit COMMAND... - runs a command, shows its output and then "exit code: N".
p6_exit() {
  "$@" > "$P6_WORK/last.out" 2>&1
  local rc=$?
  cat "$P6_WORK/last.out"
  echo "exit code: $rc"
}

# p6_count_text FILE TOKEN_NAME - how many lines of FILE contain the text of token NAME.
p6_count_text() {
  grep -c -F -f "$P6_WORK/tokens/$2.token" "$1"
}

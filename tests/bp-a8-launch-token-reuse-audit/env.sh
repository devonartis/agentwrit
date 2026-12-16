#!/usr/bin/env bash
# Environment and small helpers for the NEW-BP-A8 acceptance stories
# ("a reused invitation is written to the audit log").
#
# Source it once per shell, from the repo root. While the fix is open the stories are private:
#   source tests/bp-a8-launch-token-reuse-audit/env.sh
# At merge they are copied to tests/bp-a8-launch-token-reuse-audit/ and that path is used instead.
# (A fresh shell per command is normal for agents, so sourcing again is cheap; everything that
# must survive between commands lives in files under $A8_WORK, never in shell variables.)
#
# Isolation (owner rule): the test broker is always our own, fresh, on port 18080.
#   Container mode: compose project "a8test" (COMPOSE_PROJECT_NAME), host port 18080 (AA_HOST_PORT).
#   VPS mode: ./bin/broker with AA_PORT=18080 and a new empty database under $A8_WORK/vps.
# Never stop, reuse or wipe any other container, volume or broker.
#
# What is deliberately NOT here:
#   - No admin secret in this file. A random one is generated on first use into
#     $A8_WORK/admin-secret (mode 600) and read back on every later source.
#     Delete $A8_WORK to start clean (only between modes, never mid-mode).
#   - No AA_DB_PATH / AA_BIND_ADDRESS exports. docker-compose.yml substitutes those from the
#     shell, so exporting them here would silently change Container mode. VPS mode passes them
#     inline to ./bin/broker.
#
# Secret handling: every launch token this run creates is appended to
# $A8_WORK/used-launch-tokens.txt (mode 600, outside the repo) so A8-S6 can prove that no
# launch token value appears in the audit log. That file is never copied into evidence.
#
# Personas: the helpers only do plumbing (sign in, send one request, register an agent). Each
# story says which persona acts. Operator steps use ./bin/awrit; App and Developer steps use curl,
# directly or through these helpers. Python appears only in A8-S4 and A8-S5, as software outside
# the broker.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:18080}"
export A8_WORK="${A8_WORK:-${TMPDIR:-/tmp}/bp-a8-launch-token-reuse-audit-work}"
export A8_VPS_DB="$A8_WORK/vps/agentwrit.db"
export A8_VPS_KEY="$A8_WORK/vps/signing.key"
export A8_COMPOSE_PROJECT="a8test"
export EVIDENCE_DIR="${EVIDENCE_DIR:-tests/bp-a8-launch-token-reuse-audit/evidence}"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

mkdir -p "$A8_WORK/vps"
if [ ! -s "$A8_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$A8_WORK/admin-secret" )
fi
if [ ! -e "$A8_WORK/used-launch-tokens.txt" ]; then
  ( umask 077; : > "$A8_WORK/used-launch-tokens.txt" )
fi
AA_ADMIN_SECRET="$(cat "$A8_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# Shows a JSON file with every credential value replaced, so evidence never holds a live secret.
# Non-JSON bodies are shown as they are.
a8_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# a8_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]
# Sends exactly one request and prints "METHOD PATH -> HTTP code", the time it was sent (UTC),
# and the redacted body. The raw body is kept in $A8_WORK/last.body.
a8_call() {
  local method="$1" path="$2" tokfile="${3:-none}" body="${4:-}" code sent
  local out="$A8_WORK/last.body"
  local args=(-s -o "$out" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  if [ "$tokfile" != "none" ]; then
    args+=(-H "Authorization: Bearer $(cat "$tokfile")")
  fi
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  sent="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  code="$(curl "${args[@]}")"
  echo "$method $path -> HTTP $code (sent $sent)"
  a8_show "$out"
}

# App sign-in from the credentials in $A8_WORK/app.json (written by the operator step with
# ./bin/awrit --json app register ... > "$A8_WORK/app.json"). Writes $A8_WORK/app.token.
a8_app_login() {
  local code t
  code="$(curl -s -o "$A8_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$A8_WORK/app.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$A8_WORK/last.body" > "$A8_WORK/app.token"
  t="$(cat "$A8_WORK/app.token")"
  echo "POST /v1/app/auth -> HTTP $code (app token starts: ${t:0:12}...)"
}

# a8_new_launch_token JSON_BODY
# The app asks for a launch token and, on 201, keeps it in $A8_WORK/launch.token and appends it to
# $A8_WORK/used-launch-tokens.txt (for the no-secret-in-log check). Prints the redacted answer.
a8_new_launch_token() {
  a8_call POST /v1/app/launch-tokens "$A8_WORK/app.token" "$1"
  jq -r '.launch_token // empty' "$A8_WORK/last.body" > "$A8_WORK/launch.token"
  if [ -s "$A8_WORK/launch.token" ]; then
    cat "$A8_WORK/launch.token" >> "$A8_WORK/used-launch-tokens.txt"
  fi
}

# a8_register_agent SCOPE_JSON_ARRAY [TASK_ID]
# Emulates what an agent does in production with the launch token in $A8_WORK/launch.token:
# fetch a challenge, sign it with a fresh Ed25519 key (./bin/edsign, Go stdlib), present launch
# token + proof at POST /v1/register. Each call uses a NEW key, so a second call with the same
# launch token is a different agent, as a thief would be. Writes the answer to $A8_WORK/agent.json.
a8_register_agent() {
  local scope="$1" task="${2:-a8-task}" lt nonce sig code
  lt="$(cat "$A8_WORK/launch.token")"
  nonce="$(curl -s "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s -o "$A8_WORK/agent.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "$task" --argjson sc "$scope" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"a8-orch", task_id:$t, requested_scope:$sc}')")"
  echo "POST /v1/register -> HTTP $code (sent $(date -u +%Y-%m-%dT%H:%M:%SZ))"
  a8_show "$A8_WORK/agent.json"
}

# a8_reuse_count
# Operator read, used before and after a story to count launch_token_reused entries. Runs
# ./bin/awrit (the operator's tool), saves the full JSON to $A8_WORK/reused.json and prints the
# number of entries. (Plumbing only; stories also show the plain awrit table.)
a8_reuse_count() {
  ./bin/awrit --json audit events --event-type launch_token_reused --limit 1000 > "$A8_WORK/reused.json"
  echo "launch_token_reused entries: $(jq '.events | length' "$A8_WORK/reused.json")"
}

# a8_reuse_burst N
# Sends the same POST /v1/register with the launch token in $A8_WORK/launch.token N times, in one
# curl call (URL globbing on an ignored query parameter, so each is a separate request). The other
# fields are well-formed but not a real signature: the broker refuses a used launch token before it
# checks the nonce and signature, so the same body is a reuse every time. Prints a count per HTTP
# status, e.g. "50 x HTTP 401". Used only in A8-S7.
a8_reuse_burst() {
  local n="$1" lt
  lt="$(cat "$A8_WORK/launch.token")"
  jq -nc --arg lt "$lt" '{launch_token:$lt, nonce:"00", public_key:"AA==", signature:"AA==", orch_id:"a8-orch", task_id:"a8-burst", requested_scope:["read:data:*"]}' > "$A8_WORK/burst.json"
  curl -s -o /dev/null -w "%{http_code}\n" -X POST "$BROKER_URL/v1/register?a8burst=[1-$n]" \
    -H "Content-Type: application/json" --data @"$A8_WORK/burst.json" > "$A8_WORK/burst.codes"
  sort "$A8_WORK/burst.codes" | uniq -c | awk '{print $1 " x HTTP " $2}'
}

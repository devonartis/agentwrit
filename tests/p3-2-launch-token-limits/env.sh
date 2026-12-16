#!/usr/bin/env bash
# Environment and small helpers for the P3-2 acceptance stories
# ("an invitation lasts at most 30 seconds and works once").
#
# Source it once per shell, from the repo root. While the fix is open the stories are private:
#   source .plans/security-tests/p3-2-launch-token-limits/env.sh
# At merge they are copied to tests/p3-2-launch-token-limits/ and that path is used instead.
# (A fresh shell per command is normal for agents, so sourcing again is cheap; everything that
# must survive between commands lives in files under $P32_WORK, never in shell variables.)
#
# What is deliberately NOT here:
#   - No admin secret in this file. A random one is generated on first use into
#     $P32_WORK/admin-secret (mode 600) and read back on every later source, so the same broker
#     keeps the same secret across commands. Delete $P32_WORK to start clean.
#   - No AA_DB_PATH / AA_BIND_ADDRESS exports. docker-compose.yml substitutes those from the
#     shell, so exporting them here would silently change Container mode. VPS mode passes them
#     inline to ./bin/broker (P32_VPS_DB, P32_VPS_KEY below).
#
# Personas: the helpers only do plumbing (sign in, send one request, register an agent). Each
# story says which persona acts. Operator steps use ./bin/awrit; App and Developer steps use curl,
# directly or through p32_call. Python appears only in P32-S6, as software outside the broker.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export P32_WORK="${P32_WORK:-${TMPDIR:-/tmp}/p3-2-launch-token-limits-work}"
export P32_VPS_DB="$P32_WORK/vps/agentwrit.db"
export P32_VPS_KEY="$P32_WORK/vps/signing.key"
export EVIDENCE_DIR="${EVIDENCE_DIR:-.plans/security-tests/p3-2-launch-token-limits/evidence}"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

mkdir -p "$P32_WORK/vps"
if [ ! -s "$P32_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$P32_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$P32_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# Shows a JSON file with every credential value replaced, so evidence never holds a live secret.
# Non-JSON bodies are shown as they are.
p32_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# p32_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]
# Sends exactly one request and prints "METHOD PATH -> HTTP code", the local time the request
# was sent (UTC, to compare with expires_at), and the redacted body. The raw body is kept in
# $P32_WORK/last.body.
p32_call() {
  local method="$1" path="$2" tokfile="${3:-none}" body="${4:-}" code sent
  local out="$P32_WORK/last.body"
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
  p32_show "$out"
}

# App sign-in from the credentials in $P32_WORK/app.json (written by the operator step with
# ./bin/awrit --json app register ... > "$P32_WORK/app.json"). Writes $P32_WORK/app.token.
p32_app_login() {
  local code t
  code="$(curl -s -o "$P32_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$P32_WORK/app.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$P32_WORK/last.body" > "$P32_WORK/app.token"
  t="$(cat "$P32_WORK/app.token")"
  echo "POST /v1/app/auth -> HTTP $code (app token starts: ${t:0:12}...)"
}

# p32_new_launch_token JSON_BODY
# The app asks for a launch token and, on 201, keeps it in $P32_WORK/launch.token. Prints the
# redacted answer. Used where a story needs the token for a later registration.
p32_new_launch_token() {
  p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" "$1"
  jq -r '.launch_token // empty' "$P32_WORK/last.body" > "$P32_WORK/launch.token"
}

# p32_register_agent SCOPE_JSON_ARRAY [TASK_ID]
# Emulates what an agent does in production with the launch token in $P32_WORK/launch.token:
# fetch a challenge, sign it with a fresh Ed25519 key (./bin/edsign, Go stdlib), present launch
# token + proof at POST /v1/register. Writes the answer to $P32_WORK/agent.json and the token to
# $P32_WORK/agent.token. The launch token lives at most 30 s: run this right after it is made.
p32_register_agent() {
  local scope="$1" task="${2:-p32-task}" lt nonce sig code
  lt="$(cat "$P32_WORK/launch.token")"
  nonce="$(curl -s "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s -o "$P32_WORK/agent.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "$task" --argjson sc "$scope" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"p32-orch", task_id:$t, requested_scope:$sc}')")"
  jq -r '.access_token // empty' "$P32_WORK/agent.json" > "$P32_WORK/agent.token"
  echo "POST /v1/register -> HTTP $code (sent $(date -u +%Y-%m-%dT%H:%M:%SZ))"
  p32_show "$P32_WORK/agent.json"
}

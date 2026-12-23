#!/usr/bin/env bash
# Environment and small helpers for the "remove operator launch tokens" acceptance stories.
#
# Source it once per shell, from the repo root:   source tests/remove-admin-launch-tokens/env.sh
# (A fresh shell per command is normal for agents, so it is cheap to source again; everything
# that must survive between commands lives in files under $RL_WORK, never in shell variables.)
#
# What is deliberately NOT here:
#   - No admin secret in this file. A random one is generated on first use into
#     $RL_WORK/admin-secret (mode 600) and read back on every later source, so the same
#     broker keeps the same secret across commands. Delete $RL_WORK to start clean.
#   - No AA_DB_PATH / AA_BIND_ADDRESS exports. docker-compose.yml substitutes those from the
#     shell, so exporting them here would silently change Container mode. The stories pass
#     them inline to ./bin/broker in VPS mode instead (RL_VPS_DB, RL_VPS_KEY below).
#
# Personas: helpers only do plumbing (sign in, send one request, register an agent). Each story
# says which persona is acting. Operator steps use ./bin/awrit; App and Developer steps use
# curl, directly or through rl_call.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export RL_WORK="${RL_WORK:-${TMPDIR:-/tmp}/remove-admin-launch-tokens-work}"
export RL_VPS_DB="$RL_WORK/vps/agentwrit.db"
export RL_VPS_KEY="$RL_WORK/vps/signing.key"
export EVIDENCE_DIR="tests/remove-admin-launch-tokens/evidence"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

mkdir -p "$RL_WORK/vps"
if [ ! -s "$RL_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$RL_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$RL_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# Shows a JSON file with every credential value replaced, so evidence never holds a live
# secret. Non-JSON bodies (for example the router's plain 404 text) are shown as they are.
rl_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# rl_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]
# Sends exactly one request to the broker and prints "METHOD PATH -> HTTP code" and the
# redacted body. The raw body is kept in $RL_WORK/last.body, the code in $RL_LAST_CODE.
rl_call() {
  local method="$1" path="$2" tokfile="${3:-none}" body="${4:-}"
  local out="$RL_WORK/last.body"
  local args=(-s -o "$out" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  if [ "$tokfile" != "none" ]; then
    args+=(-H "Authorization: Bearer $(cat "$tokfile")")
  fi
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  RL_LAST_CODE="$(curl "${args[@]}")"
  echo "$method $path -> HTTP $RL_LAST_CODE"
  rl_show "$out"
}

# Operator token for raw HTTP checks (what awrit does for itself on every command).
# Writes $RL_WORK/admin.token; prints only the start of the token.
rl_admin_login() {
  local code t
  code="$(curl -s -o "$RL_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/admin/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg s "$AA_ADMIN_SECRET" '{secret:$s}')")"
  jq -r '.access_token // empty' "$RL_WORK/last.body" > "$RL_WORK/admin.token"
  t="$(cat "$RL_WORK/admin.token")"
  echo "POST /v1/admin/auth -> HTTP $code (operator token starts: ${t:0:12}...)"
}

# App sign-in from the credentials saved in $RL_WORK/app.json (written by the operator step
# with: ./bin/awrit --json app register ... > "$RL_WORK/app.json"). Writes $RL_WORK/app.token.
rl_app_login() {
  local code t
  code="$(curl -s -o "$RL_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$RL_WORK/app.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$RL_WORK/last.body" > "$RL_WORK/app.token"
  t="$(cat "$RL_WORK/app.token")"
  echo "POST /v1/app/auth -> HTTP $code (app token starts: ${t:0:12}...)"
}

# rl_register_agent LAUNCH_TOKEN SCOPE_JSON_ARRAY [TASK_ID]
# Emulates what an agent does in production: fetch a challenge, sign it with a fresh Ed25519
# key (./bin/edsign, Go stdlib), present launch token + proof at POST /v1/register. The nonce
# lives 30 seconds, so run this right after the launch token is issued. Writes the response to
# $RL_WORK/agent.json and the token to $RL_WORK/agent.token.
rl_register_agent() {
  local lt="$1" scope="$2" task="${3:-rl-task}" nonce sig code
  nonce="$(curl -s "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  rm -f "$RL_WORK/agent.key"  # edsign never overwrites a key
  sig="$("$EDSIGN_BIN" -key "$RL_WORK/agent.key" "$nonce")"
  code="$(curl -s -o "$RL_WORK/agent.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "$task" --argjson sc "$scope" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"rl-orch", task_id:$t, requested_scope:$sc}')")"
  jq -r '.access_token // empty' "$RL_WORK/agent.json" > "$RL_WORK/agent.token"
  echo "POST /v1/register -> HTTP $code"
  rl_show "$RL_WORK/agent.json"
}

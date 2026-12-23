#!/usr/bin/env bash
set -euo pipefail

# core-contract.sh — L2.5 smoke test for agentwrit
#
# Verifies the broker's core contract:
#   1. /v1/health returns 200
#   2. Admin can authenticate (POST /v1/admin/auth)
#   3. Admin registers an app (POST /v1/admin/apps), the app signs in
#      (POST /v1/app/auth) and creates a launch token inside its ceiling
#      (POST /v1/app/launch-tokens) — the only way to get one (RM-ADMIN-LT)
#   4. Agent can fetch a challenge nonce (GET /v1/challenge)
#   5. Agent can register via challenge-response (POST /v1/register)
#      — Ed25519 key pair generated, nonce signed, public key presented
#      — returns a short-lived Bearer access token
#   6. Agent token has correct JWT structure (alg=EdDSA, kid, exp > iat)
#   7. /v1/token/validate accepts the token with the agent's proof, and refuses it without one
#   8. Admin can revoke the agent at /v1/revoke
#   9. /v1/token/validate rejects the revoked token (valid=false)
#  10. Registration with an out-of-scope requested_scope is denied
#
# Caller's responsibility: start the broker before running this script.
# This script does NOT start or stop the broker. Use scripts/stack_up.sh
# (Docker) or bin/broker (VPS mode) before calling.
#
# Required env:
#   AA_ADMIN_SECRET     (default: live-test-secret-32bytes-long-ok)
#   BROKER_URL          (default: http://localhost:8080)
#
# Dependencies: curl, jq, go (for the Ed25519 helper at tests/sec-l2b/edsign).
# Go stdlib only — matches the project rule that all crypto is Go stdlib
# (.claude/rules/golang.md). See tests/sec-l2b/integration.sh for the same pattern.

BROKER_URL="${BROKER_URL:-http://localhost:8080}"
AA_ADMIN_SECRET="${AA_ADMIN_SECRET:-live-test-secret-32bytes-long-ok}"

for dep in curl jq go; do
  if ! command -v $dep &>/dev/null; then
    echo "FAIL: missing dependency: $dep"
    exit 1
  fi
done

step=0
pass() { step=$((step+1)); echo "  [$step] PASS: $1"; }
fail() { step=$((step+1)); echo "  [$step] FAIL: $1 — $2"; echo "L2.5 SMOKE: FAIL"; exit 1; }

echo "=== L2.5 Core Contract Smoke ==="
echo "Broker: $BROKER_URL"

# --- Step 1: Health check ---
HEALTH_STATUS=$(curl -so /dev/null -w "%{http_code}" "$BROKER_URL/v1/health" || true)
[[ "$HEALTH_STATUS" == "200" ]] || fail "health check" "expected 200, got $HEALTH_STATUS"
pass "health 200"

# --- Step 2: Admin auth ---
ADMIN_RESP=$(curl -sf -X POST "$BROKER_URL/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\":\"$AA_ADMIN_SECRET\"}" || echo "{}")
ADMIN_TOKEN=$(echo "$ADMIN_RESP" | jq -r '.access_token // empty')
[[ -n "$ADMIN_TOKEN" ]] || fail "admin auth" "no access_token in response: $ADMIN_RESP"
pass "admin authenticated"

# --- Step 3: Register an app, sign in as it, create a launch token ---
# Launch tokens come only from a registered app, inside its ceiling. The app
# name carries a timestamp so the script can run again on the same broker.
APP_RESP=$(curl -sf -X POST "$BROKER_URL/v1/admin/apps" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"smoke-l25-app-$(date +%s)\",\"scopes\":[\"read:data:*\"]}" || echo "{}")
APP_CLIENT_ID=$(echo "$APP_RESP" | jq -r '.client_id // empty')
APP_CLIENT_SECRET=$(echo "$APP_RESP" | jq -r '.client_secret // empty')
[[ -n "$APP_CLIENT_ID" && -n "$APP_CLIENT_SECRET" ]] || fail "app registration" "no client_id/client_secret in response"
APP_AUTH_RESP=$(curl -sf -X POST "$BROKER_URL/v1/app/auth" \
  -H "Content-Type: application/json" \
  -d "$(jq -nc --arg id "$APP_CLIENT_ID" --arg s "$APP_CLIENT_SECRET" '{client_id:$id, client_secret:$s}')" || echo "{}")
APP_TOKEN=$(echo "$APP_AUTH_RESP" | jq -r '.access_token // empty')
[[ -n "$APP_TOKEN" ]] || fail "app auth" "no access_token in app auth response"
LT_RESP=$(curl -sf -X POST "$BROKER_URL/v1/app/launch-tokens" \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"agent_name":"smoke-l25-agent","orch_id":"smoke-orch","task_id":"smoke-task","allowed_scope":["read:data:*"],"max_ttl":300}' || echo "{}")
LAUNCH_TOKEN=$(echo "$LT_RESP" | jq -r '.launch_token // empty')
[[ -n "$LAUNCH_TOKEN" ]] || fail "launch token" "no launch_token in response: $LT_RESP"
pass "app registered and signed in; launch token issued"

# Build the Go Ed25519 helper (stdlib only — see tests/sec-l2b/edsign/main.go)
# BEFORE fetching the nonce: the nonce expires in 30s, and a cold build (CI may
# first download the go.mod toolchain) can take longer than that.
EDSIGN_BIN="${EDSIGN_BIN:-/tmp/sec-l2b-edsign}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
(cd "${REPO_ROOT}" && go build -o "$EDSIGN_BIN" ./tests/sec-l2b/edsign) \
  || fail "edsign build" "go build of tests/sec-l2b/edsign failed"

# --- Step 4: Challenge ---
CHALLENGE_RESP=$(curl -sf "$BROKER_URL/v1/challenge" || echo "{}")
NONCE=$(echo "$CHALLENGE_RESP" | jq -r '.nonce // empty')
[[ -n "$NONCE" ]] || fail "challenge" "no nonce in response: $CHALLENGE_RESP"
pass "challenge nonce fetched"

# --- Step 5: Register agent (Ed25519 challenge-response) ---

KEY_DIR=$(mktemp -d)
trap 'rm -rf "$KEY_DIR"' EXIT
SIG_JSON=$("$EDSIGN_BIN" -key "$KEY_DIR/agent.key" "$NONCE")
PUB_B64=$(echo "$SIG_JSON" | jq -r '.public_key // empty')
SIG_B64=$(echo "$SIG_JSON" | jq -r '.signature // empty')
[[ -n "$PUB_B64" && -n "$SIG_B64" ]] || fail "edsign helper" "missing public_key/signature in: $SIG_JSON"

REG_RESP=$(curl -sf -X POST "$BROKER_URL/v1/register" \
  -H "Content-Type: application/json" \
  -d "$(jq -nc \
    --arg lt "$LAUNCH_TOKEN" \
    --arg n  "$NONCE" \
    --arg pk "$PUB_B64" \
    --arg s  "$SIG_B64" \
    '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s,
      orch_id:"smoke-orch", task_id:"smoke-task", requested_scope:["read:data:*"]}')" \
  || echo "{}")
AGENT_TOKEN=$(echo "$REG_RESP" | jq -r '.access_token // empty')
AGENT_ID=$(echo "$REG_RESP" | jq -r '.agent_id // empty')
[[ -n "$AGENT_TOKEN" ]] || fail "agent registration" "no access_token in response: $REG_RESP"
pass "agent registered ($AGENT_ID)"

# --- Step 6: JWT structure ---
decode_jwt_part() {
  local part=$1
  local padded
  padded=$(echo -n "$part" | tr '_-' '/+')
  while [ $((${#padded} % 4)) -ne 0 ]; do padded="${padded}="; done
  echo "$padded" | base64 -d 2>/dev/null
}
HEADER=$(decode_jwt_part "$(echo "$AGENT_TOKEN" | cut -d'.' -f1)")
PAYLOAD=$(decode_jwt_part "$(echo "$AGENT_TOKEN" | cut -d'.' -f2)")
ALG=$(echo "$HEADER" | jq -r '.alg // empty')
KID=$(echo "$HEADER" | jq -r '.kid // empty')
EXP=$(echo "$PAYLOAD" | jq -r '.exp // 0')
IAT=$(echo "$PAYLOAD" | jq -r '.iat // 0')
JTI=$(echo "$PAYLOAD" | jq -r '.jti // empty')
[[ "$ALG" == "EdDSA" ]] || fail "jwt alg" "expected EdDSA, got $ALG"
[[ -n "$KID" ]] || fail "jwt kid" "kid missing"
[[ $EXP -gt $IAT ]] || fail "jwt exp" "exp ($EXP) must be > iat ($IAT)"
[[ -n "$JTI" ]] || fail "jwt jti" "jti missing"
pass "JWT structure valid (alg=EdDSA, kid, exp>iat, jti)"

# --- Step 7: Token validate, as an outside service would ---
# The script plays a service at SVC_URL: the agent signs a proof for that call
# and the service passes it to validate with the token.
SVC_URL="https://service.test/data"
(umask 077; printf '%s' "$AGENT_TOKEN" > "$KEY_DIR/token")
svc_validate() {
  local proof
  proof=$("$EDSIGN_BIN" -key "$KEY_DIR/agent.key" -proof GET "$SVC_URL" "$KEY_DIR/token")
  curl -sf -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$AGENT_TOKEN" --arg p "$proof" --arg u "$SVC_URL" '{token:$t, proof:$p, method:"GET", url:$u}')" || echo "{}"
}
BARE_RESP=$(curl -sf -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
  -d "$(jq -nc --arg t "$AGENT_TOKEN" '{token:$t}')" || echo "{}")
[[ "$(echo "$BARE_RESP" | jq -r '.valid')" == "false" ]] || fail "bare token refused" "expected valid=false, got: $BARE_RESP"
VAL_RESP=$(svc_validate)
# Note: jq's `//` operator treats `false` as empty, so use plain .valid.
VAL_VALID=$(echo "$VAL_RESP" | jq -r '.valid')
[[ "$VAL_VALID" == "true" ]] || fail "token validate accepted" "expected valid=true, got: $VAL_RESP"
pass "token validate accepted"

# --- Step 8: Revoke the agent ---
REV_STATUS=$(curl -so /tmp/rev_resp.json -w "%{http_code}" -X POST "$BROKER_URL/v1/revoke" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"level\":\"agent\",\"target\":\"$AGENT_ID\"}")
[[ "$REV_STATUS" == "200" ]] || fail "revocation" "expected 200, got $REV_STATUS (body: $(cat /tmp/rev_resp.json))"
pass "agent revoked ($AGENT_ID)"

# --- Step 9: Validate revoked token is rejected ---
REV_VAL_RESP=$(svc_validate)
REV_VAL_VALID=$(echo "$REV_VAL_RESP" | jq -r '.valid')
[[ "$REV_VAL_VALID" == "false" ]] || fail "revocation enforced" "expected valid=false after revoke, got: $REV_VAL_RESP"
pass "revoked token rejected (valid=false)"

# --- Step 10: Out-of-scope registration is denied ---
# Fresh launch token with the SAME narrow ceiling, then try to register
# requesting a scope that's NOT in the ceiling. Broker must refuse.
LT2_RESP=$(curl -sf -X POST "$BROKER_URL/v1/app/launch-tokens" \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"agent_name":"smoke-oos-agent","orch_id":"smoke-orch","task_id":"smoke-oos","allowed_scope":["read:data:*"],"max_ttl":300}')
LT2=$(echo "$LT2_RESP" | jq -r '.launch_token // empty')
[[ -n "$LT2" ]] || fail "oos setup" "could not mint second launch token"
NONCE2=$(curl -sf "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')
[[ -n "$NONCE2" ]] || fail "oos setup" "could not fetch second nonce"

SIG2_JSON=$("$EDSIGN_BIN" "$NONCE2")
PUB2_B64=$(echo "$SIG2_JSON" | jq -r '.public_key // empty')
SIG2_B64=$(echo "$SIG2_JSON" | jq -r '.signature // empty')
[[ -n "$PUB2_B64" && -n "$SIG2_B64" ]] || fail "edsign helper (oos)" "missing public_key/signature in: $SIG2_JSON"

OOS_BODY=$(jq -nc \
  --arg lt "$LT2" \
  --arg n  "$NONCE2" \
  --arg pk "$PUB2_B64" \
  --arg s  "$SIG2_B64" \
  '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s,
    orch_id:"smoke-orch", task_id:"smoke-oos", requested_scope:["admin:all:*"]}')
OOS_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
  -H "Content-Type: application/json" \
  -d "$OOS_BODY")
if [[ "$OOS_STATUS" == "403" || "$OOS_STATUS" == "400" ]]; then
  pass "out-of-scope registration denied ($OOS_STATUS)"
else
  fail "out-of-scope registration denied" "expected 400/403, got $OOS_STATUS"
fi

echo ""
echo "L2.5 SMOKE: PASS"
exit 0

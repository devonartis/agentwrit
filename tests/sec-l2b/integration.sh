#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────
# SEC-L2b: Error Handling & Headers — Acceptance + Regression Tests
# Adapted for agentwrit-core (no OIDC, no HITL, no sidecar, no cloud)
# ─────────────────────────────────────────────────────────────────
#
# Usage:
#   1. Start broker:  AA_ADMIN_SECRET=live-test-secret-32bytes-long-ok ./scripts/stack_up.sh
#   2. Run:           AA_ADMIN_SECRET=live-test-secret-32bytes-long-ok ./tests/sec-l2b/integration.sh
#
# Required env vars:
#   AA_ADMIN_SECRET  — admin secret (plaintext, for auth endpoint)
#
# Optional env vars:
#   BROKER_URL       — broker base URL (default: http://127.0.0.1:8443)
#
# Evidence is printed to stdout with banners. Redirect to file for records.
set -euo pipefail

BROKER_URL="${BROKER_URL:-http://127.0.0.1:8443}"
AA_ADMIN_SECRET="${AA_ADMIN_SECRET:?AA_ADMIN_SECRET must be set}"
PASS=0
FAIL=0
SKIP=0

banner() {
  echo ""
  echo "═══════════════════════════════════════════════════════════════"
  echo "  $1"
  echo "═══════════════════════════════════════════════════════════════"
}

section() {
  echo ""
  echo "── $1 ──"
}

pass() {
  echo "  ✅ PASS: $1"
  PASS=$((PASS + 1))
}

fail() {
  echo "  ❌ FAIL: $1"
  FAIL=$((FAIL + 1))
}

skip() {
  echo "  ⏭  SKIP: $1"
  SKIP=$((SKIP + 1))
}

banner "SEC-L2b Acceptance + Regression Tests (agentwrit-core)"
echo "  Broker: ${BROKER_URL}"
echo "  Date:   $(date -u +%Y-%m-%dT%H:%M:%SZ)"

# ─────────────────────────────────────────────────────────────────
# Setup: get admin token + register agent
# ─────────────────────────────────────────────────────────────────
section "Setup: Admin auth + Agent registration"

# Admin auth
AUTH_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"${AA_ADMIN_SECRET}\"}")
ADMIN_TOKEN=$(echo "$AUTH_RESP" | jq -r .access_token)
if [ -z "$ADMIN_TOKEN" ] || [ "$ADMIN_TOKEN" = "null" ]; then
  echo "FATAL: Could not get admin token. Response: $AUTH_RESP"
  exit 1
fi
echo "  Admin token: ${ADMIN_TOKEN:0:20}..."

# Register an app and sign in as it: launch tokens come only from a
# registered app, inside its ceiling (RM-ADMIN-LT).
APP_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/admin/apps" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"l2b-test-app-$(date +%s)\",\"scopes\":[\"read:data:*\"]}")
APP_CLIENT_ID=$(echo "$APP_RESP" | jq -r .client_id)
APP_CLIENT_SECRET=$(echo "$APP_RESP" | jq -r .client_secret)
if [ -z "$APP_CLIENT_ID" ] || [ "$APP_CLIENT_ID" = "null" ]; then
  echo "FATAL: Could not register app."
  exit 1
fi
APP_AUTH_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/app/auth" \
  -H "Content-Type: application/json" \
  -d "$(jq -nc --arg id "$APP_CLIENT_ID" --arg s "$APP_CLIENT_SECRET" '{client_id:$id, client_secret:$s}')")
APP_TOKEN=$(echo "$APP_AUTH_RESP" | jq -r .access_token)
if [ -z "$APP_TOKEN" ] || [ "$APP_TOKEN" = "null" ]; then
  echo "FATAL: Could not sign in as the app."
  exit 1
fi

# Create launch token (as the app)
LT_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/app/launch-tokens" \
  -H "Authorization: Bearer ${APP_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"agent_name":"l2b-test-agent","orch_id":"l2b-orch","task_id":"l2b-task","allowed_scope":["read:data:*"],"max_ttl":300}')
LAUNCH_TOKEN=$(echo "$LT_RESP" | jq -r .launch_token)
if [ -z "$LAUNCH_TOKEN" ] || [ "$LAUNCH_TOKEN" = "null" ]; then
  echo "FATAL: Could not create launch token. Response: $LT_RESP"
  exit 1
fi
echo "  Launch token: ${LAUNCH_TOKEN:0:20}..."

# Register agent via challenge-response flow
# 1. Get challenge nonce
CHALLENGE_RESP=$(curl -sf "${BROKER_URL}/v1/challenge")
NONCE=$(echo "$CHALLENGE_RESP" | jq -r .nonce)
if [ -z "$NONCE" ] || [ "$NONCE" = "null" ]; then
  echo "FATAL: Could not get challenge nonce. Response: $CHALLENGE_RESP"
  exit 1
fi
echo "  Nonce: ${NONCE:0:20}..."

# 2. Build the Ed25519 helper (Go stdlib only — see tests/sec-l2b/edsign/main.go).
#    Cached in /tmp; Go build cache makes rebuilds cheap.
EDSIGN_BIN="${EDSIGN_BIN:-/tmp/sec-l2b-edsign}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
(cd "${REPO_ROOT}" && go build -o "$EDSIGN_BIN" ./tests/sec-l2b/edsign)

# 3. Generate Ed25519 keypair + signature for the launch nonce.
#    The key is kept (P0-2): the agent token names it, and renewing (R3)
#    needs a proof signed with it. Fresh private temp dir per run, mode 0600.
AGENT_KEY_DIR="$(mktemp -d)"
trap 'rm -rf "$AGENT_KEY_DIR"' EXIT   # the script's own temp key, nothing else
AGENT_KEY_FILE="${AGENT_KEY_DIR}/agent.key"
SIG_JSON=$("$EDSIGN_BIN" -key "$AGENT_KEY_FILE" "$NONCE")
PUB_B64=$(echo "$SIG_JSON" | jq -r .public_key)
SIG_B64=$(echo "$SIG_JSON" | jq -r .signature)
if [ -z "$PUB_B64" ] || [ -z "$SIG_B64" ] || [ "$PUB_B64" = "null" ] || [ "$SIG_B64" = "null" ]; then
  echo "FATAL: edsign helper returned bad output: $SIG_JSON"
  exit 1
fi

# 4. Register via HTTP POST.
REG_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/register" \
  -H "Content-Type: application/json" \
  -d "$(jq -nc \
    --arg lt "$LAUNCH_TOKEN" \
    --arg n  "$NONCE" \
    --arg pk "$PUB_B64" \
    --arg s  "$SIG_B64" \
    '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s,
      orch_id:"l2b-orch", task_id:"l2b-task", requested_scope:["read:data:*"]}')")
AGENT_TOKEN=$(echo "$REG_RESP" | jq -r .access_token)
AGENT_ID=$(echo "$REG_RESP" | jq -r .agent_id)
if [ -z "$AGENT_TOKEN" ] || [ "$AGENT_TOKEN" = "null" ]; then
  echo "FATAL: Could not register agent. Response: $REG_RESP"
  exit 1
fi
echo "  Agent token:  ${AGENT_TOKEN:0:20}..."
echo "  Agent ID:     $AGENT_ID"

# ─────────────────────────────────────────────────────────────────
# B5 Acceptance Stories
# ─────────────────────────────────────────────────────────────────

banner "B5 (SEC-L2b) Acceptance Stories"

# ── S1: Generic error on invalid token (H3) ──
section "S1: Validate generic error on invalid token (H3)"
S1_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/token/validate" \
  -H "Content-Type: application/json" \
  -d '{"token": "not-a-valid-token"}')
echo "  Response: $S1_RESP"
S1_ERR=$(echo "$S1_RESP" | jq -r .error)
if [ "$S1_ERR" = "token is invalid or expired" ]; then
  pass "S1: Generic error message returned"
else
  fail "S1: Expected 'token is invalid or expired', got '$S1_ERR'"
fi

# ── S2: Generic error on revoked token (H3) ──
section "S2: Validate generic error on revoked token (H3)"
# Register a throw-away agent to revoke (challenge-response flow)
LT2_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/app/launch-tokens" \
  -H "Authorization: Bearer ${APP_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"agent_name":"l2b-revoke-agent","orch_id":"l2b-rev-orch","task_id":"l2b-rev-task","allowed_scope":["read:data:*"],"max_ttl":300}')
LT2=$(echo "$LT2_RESP" | jq -r .launch_token)
CHALLENGE2_RESP=$(curl -sf "${BROKER_URL}/v1/challenge")
NONCE2=$(echo "$CHALLENGE2_RESP" | jq -r .nonce)
SIG2_JSON=$("$EDSIGN_BIN" "$NONCE2")
PUB2_B64=$(echo "$SIG2_JSON" | jq -r .public_key)
SIG2_B64=$(echo "$SIG2_JSON" | jq -r .signature)
REV_REG=$(curl -sf -X POST "${BROKER_URL}/v1/register" \
  -H "Content-Type: application/json" \
  -d "$(jq -nc \
    --arg lt "$LT2" \
    --arg n  "$NONCE2" \
    --arg pk "$PUB2_B64" \
    --arg s  "$SIG2_B64" \
    '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s,
      orch_id:"l2b-rev-orch", task_id:"l2b-rev-task", requested_scope:["read:data:*"]}')")
REV_TOKEN=$(echo "$REV_REG" | jq -r .access_token)
REV_ID=$(echo "$REV_REG" | jq -r .agent_id)
echo "  Revoking agent: $REV_ID"

# Revoke
REVOKE_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/revoke" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{\"level\": \"agent\", \"target\": \"${REV_ID}\"}")
echo "  Revoke response: $REVOKE_RESP"

# Validate revoked token
REV_VAL=$(curl -sf -X POST "${BROKER_URL}/v1/token/validate" \
  -H "Content-Type: application/json" \
  -d "{\"token\": \"${REV_TOKEN}\"}")
echo "  Validate revoked: $REV_VAL"
S2_ERR=$(echo "$REV_VAL" | jq -r .error)
if [ "$S2_ERR" = "token is invalid or expired" ]; then
  pass "S2: Revoked token returns generic error"
else
  fail "S2: Expected 'token is invalid or expired', got '$S2_ERR'"
fi

# ── S3: Renew rejects tampered token (H4) ──
section "S3: Renew rejects tampered token without leaking details (H4)"
TAMPERED="${AGENT_TOKEN}tampered"
S3_CODE=$(curl -s -o /tmp/s3_body.txt -w "%{http_code}" -X POST "${BROKER_URL}/v1/token/renew" \
  -H "Authorization: Bearer ${TAMPERED}")
S3_BODY=$(cat /tmp/s3_body.txt)
echo "  HTTP status: $S3_CODE"
echo "  Body: $S3_BODY"
if [ "$S3_CODE" = "401" ]; then
  if echo "$S3_BODY" | grep -qiE "signature|segment|malformed"; then
    fail "S3: Response leaks error details"
  else
    pass "S3: Tampered token rejected with generic error"
  fi
else
  fail "S3: Expected 401, got $S3_CODE"
fi

# ── S4: Security headers present (H1) ──
section "S4: Security headers on all responses (H1)"
S4_FAIL=0
for EP in "/v1/health" "/v1/metrics" "/v1/token/validate"; do
  if [ "$EP" = "/v1/token/validate" ]; then
    HEADERS=$(curl -s -D - -o /dev/null -X POST "${BROKER_URL}${EP}" \
      -H "Content-Type: application/json" \
      -d '{"token":"x"}')
  else
    HEADERS=$(curl -s -D - -o /dev/null "${BROKER_URL}${EP}")
  fi
  echo "  --- ${EP} ---"
  echo "$HEADERS" | grep -iE "x-content-type|x-frame|cache-control|strict-transport" || echo "  (none found)"
  if ! echo "$HEADERS" | grep -qi "X-Content-Type-Options: nosniff"; then
    echo "  MISSING: X-Content-Type-Options: nosniff on ${EP}"
    S4_FAIL=1
  fi
  if ! echo "$HEADERS" | grep -qi "X-Frame-Options: DENY"; then
    echo "  MISSING: X-Frame-Options: DENY on ${EP}"
    S4_FAIL=1
  fi
done
if [ "$S4_FAIL" -eq 0 ]; then
  pass "S4: Security headers present on all endpoints"
else
  fail "S4: Missing security headers"
fi

# ── S5: HSTS — SKIP (requires TLS cert) ──
section "S5: HSTS present when TLS enabled (H1)"
skip "S5: Requires TLS cert — not available in Docker test mode"

# ── S6: Oversized body returns 413 (H7) ──
section "S6: Oversized body returns 413 (H7)"
S6_CODE=$( ( printf '{'; head -c 1048576 /dev/zero | tr '\0' 'x'; printf '}' ) | \
  curl -s -o /dev/null -w "%{http_code}" -X POST "${BROKER_URL}/v1/token/validate" \
  -H "Content-Type: application/json" \
  --data-binary @-)
echo "  HTTP status: $S6_CODE"
if [ "$S6_CODE" = "413" ]; then
  pass "S6: Oversized body returns 413"
else
  fail "S6: Expected 413, got $S6_CODE"
fi

# ─────────────────────────────────────────────────────────────────
# Regression Tests (B0-B4 must still work)
# ─────────────────────────────────────────────────────────────────

banner "Regression Tests (B0-B4)"

# ── R1: Admin auth (B2) ──
section "R1: Admin auth works (B2)"
echo "  Already tested in setup — admin token obtained."
pass "R1: Admin auth works with hashed secret"

# ── R2: Agent registration (B0) ──
section "R2: Agent registration works (B0)"
echo "  Already tested in setup — agent registered via launch token."
pass "R2: Agent registration works"

# ── R3: Token renewal (B1) ──
section "R3: Token renewal works (B1)"
# Renewal needs a key proof signed with the agent's registered key (P0-2).
# The token goes to edsign through a 0600 file, never on the command line.
printf '%s' "$AGENT_TOKEN" > "${AGENT_KEY_DIR}/token"
chmod 600 "${AGENT_KEY_DIR}/token"
R3_PROOF=$("$EDSIGN_BIN" -key "$AGENT_KEY_FILE" -proof POST "${BROKER_URL}/v1/token/renew" "${AGENT_KEY_DIR}/token")
R3_RESP=$(curl -sf -X POST "${BROKER_URL}/v1/token/renew" \
  -H "Authorization: DPoP ${AGENT_TOKEN}" \
  -H "DPoP: ${R3_PROOF}")
R3_TOKEN=$(echo "$R3_RESP" | jq -r .access_token)
echo "  Renew response: ${R3_RESP:0:200}..."
if [ -n "$R3_TOKEN" ] && [ "$R3_TOKEN" != "null" ]; then
  pass "R3: Token renewal works"
  # Update agent token for subsequent tests
  AGENT_TOKEN="$R3_TOKEN"
else
  fail "R3: Token renewal failed: $R3_RESP"
fi

# ── R4: Token revocation + validate (B4) ──
section "R4: Token revocation + validate (B4)"
REV_VALID=$(echo "$REV_VAL" | jq -r .valid)
if [ "$REV_VALID" = "false" ]; then
  pass "R4: Revoked token correctly rejected"
else
  fail "R4: Revoked token still valid"
fi

# ─────────────────────────────────────────────────────────────────
# Summary
# ─────────────────────────────────────────────────────────────────
banner "Results"
echo "  PASS: $PASS"
echo "  FAIL: $FAIL"
echo "  SKIP: $SKIP"
echo "  TOTAL: $((PASS + FAIL + SKIP))"

if [ "$FAIL" -gt 0 ]; then
  echo ""
  echo "  ❌ SOME TESTS FAILED"
  exit 1
else
  echo ""
  echo "  ✅ ALL TESTS PASSED"
  exit 0
fi

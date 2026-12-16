# RL-S12 — The CI smoke gate and the integration script run through an app [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** A contributor opening a pull request. The required CI check `smoke-l25` runs `scripts/smoke/core-contract.sh`.

**What:** Run `scripts/smoke/core-contract.sh` and `tests/sec-l2b/integration.sh` against the running broker, as CI does. Both used to get their launch token from the operator's removed address; on this branch they get it through an app. Also check that neither script mentions the removed address, and that the smoke script's header describes the new steps.

**Why:** `smoke-l25` is a required gate. If it breaks, no pull request can merge; and if it were quietly changed to skip the step, we would have lost our only automatic check of the core flow.

**How to run:** Source the environment file. Count mentions of `admin/launch-tokens` in both scripts. Run the smoke script, then the integration script, with the admin secret and broker address from the environment file. Read the smoke script's header.

**Expected:** 0 mentions in both files. The smoke script ends `L2.5 SMOKE: PASS` with every numbered step passing, including agent registration, validate, revoke and the out-of-scope refusal. The integration script ends with no failures. The header describes the app path. The real CI run (`smoke-l25` on the pull request) is checked at PR time and is pending until then.

## Test Output — mode-independent checks

### Mentions of the removed address (smoke, then integration), and the smoke script's header
```
$ grep -c "admin/launch-tokens" scripts/smoke/core-contract.sh; grep -c "admin/launch-tokens" tests/sec-l2b/integration.sh; sed -n 4,20p scripts/smoke/core-contract.sh
0
0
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
#   7. /v1/token/validate accepts the token (valid=true)
#   8. Admin can revoke the agent at /v1/revoke
#   9. /v1/token/validate rejects the revoked token (valid=false)
#  10. Registration with an out-of-scope requested_scope is denied
[command exit status: 0]
```

## Test Output — Container mode

### Container: start the test stack again (fresh data), as CI does before the gate
```
$ docker compose down -v 2>&1 | tail -1; ./scripts/stack_up.sh 2>&1 | tail -2; sleep 3; curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
{"status":"ok","version":"2.0.0","uptime":2,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

### Container: the smoke gate
```
$ env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" BROKER_URL="$BROKER_URL" ./scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:8080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/be58a78c0c094149)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/be58a78c0c094149)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[command exit status: 0]
```

### Container: the sec-l2b integration script
```
$ env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" BROKER_URL="$BROKER_URL" ./tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:8080
  Date:   2026-12-16T11:32:45Z

── Setup: Admin auth + Agent registration ──
  Admin token: <redacted-token>
  Launch token: <first 20 characters redacted>...
  Nonce: 09776bb0a95603821295...
  Agent token:  <redacted-token>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/494883838bf7320f

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/79206d95128b6644
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/79206d95128b6644","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"526218fcc5be3359"}
  ✅ PASS: S3: Tampered token rejected with generic error

── S4: Security headers on all responses (H1) ──
  --- /v1/health ---
Cache-Control: no-store
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
  --- /v1/metrics ---
Cache-Control: no-store
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
  --- /v1/token/validate ---
Cache-Control: no-store
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
  ✅ PASS: S4: Security headers present on all endpoints

── S5: HSTS present when TLS enabled (H1) ──
  ⏭  SKIP: S5: Requires TLS cert — not available in Docker test mode

── S6: Oversized body returns 413 (H7) ──
  HTTP status: 413
  ✅ PASS: S6: Oversized body returns 413

═══════════════════════════════════════════════════════════════
  Regression Tests (B0-B4)
═══════════════════════════════════════════════════════════════

── R1: Admin auth works (B2) ──
  Already tested in setup — admin token obtained.
  ✅ PASS: R1: Admin auth works with hashed secret

── R2: Agent registration works (B0) ──
  Already tested in setup — agent registered via launch token.
  ✅ PASS: R2: Agent registration works

── R3: Token renewal works (B1) ──
  Renew response: {"access_token":"<redacted-token>
  ✅ PASS: R3: Token renewal works

── R4: Token revocation + validate (B4) ──
  ✅ PASS: R4: Revoked token correctly rejected

═══════════════════════════════════════════════════════════════
  Results
═══════════════════════════════════════════════════════════════
  PASS: 9
  FAIL: 0
  SKIP: 1
  TOTAL: 10

  ✅ ALL TESTS PASSED
[command exit status: 0]
```

## Verdict (container)

PASS — neither script mentions `admin/launch-tokens` (0 and 0). The smoke gate passed all ten steps, including the new step 3 ("app registered and signed in; launch token issued"), agent registration, validate, revoke and the out-of-scope refusal (403), and ended `L2.5 SMOKE: PASS`. The integration script: PASS 9, FAIL 0, SKIP 1 (S5 needs a TLS certificate, as before), "ALL TESTS PASSED". The smoke script's header lists the app path in step 3. The real CI run (`smoke-l25` on the pull request) is pending until the PR is opened.

## Test Output — VPS mode

### VPS: start the test bare broker again (fresh database)
```
$ rm -f "$RL_VPS_DB" "$RL_VPS_DB-wal" "$RL_VPS_DB-shm"; env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$RL_VPS_DB" AA_SIGNING_KEY_PATH="$RL_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker > "$RL_WORK/vps/broker.log" 2>&1 & echo $! > "$RL_WORK/vps/broker.pid"; sleep 3; curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health
{"status":"ok","version":"2.0.0","uptime":2,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

### VPS: the smoke gate, then the sec-l2b integration script
```
$ env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" BROKER_URL="$BROKER_URL" ./scripts/smoke/core-contract.sh; echo "smoke exit $?"; env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" BROKER_URL="$BROKER_URL" ./tests/sec-l2b/integration.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:8080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/a49baa5c141b156f)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/a49baa5c141b156f)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
smoke exit 0

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:8080
  Date:   2026-12-16T11:37:23Z

── Setup: Admin auth + Agent registration ──
  Admin token: <redacted-token>
  Launch token: <first 20 characters redacted>...
  Nonce: 6d361d4ed76d0574ab61...
  Agent token:  <redacted-token>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/8ddd122ff52f82b1

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/34c5f55ef80521e7
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/34c5f55ef80521e7","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"f56723f981a07482"}
  ✅ PASS: S3: Tampered token rejected with generic error

── S4: Security headers on all responses (H1) ──
  --- /v1/health ---
Cache-Control: no-store
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
  --- /v1/metrics ---
Cache-Control: no-store
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
  --- /v1/token/validate ---
Cache-Control: no-store
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
  ✅ PASS: S4: Security headers present on all endpoints

── S5: HSTS present when TLS enabled (H1) ──
  ⏭  SKIP: S5: Requires TLS cert — not available in Docker test mode

── S6: Oversized body returns 413 (H7) ──
  HTTP status: 413
  ✅ PASS: S6: Oversized body returns 413

═══════════════════════════════════════════════════════════════
  Regression Tests (B0-B4)
═══════════════════════════════════════════════════════════════

── R1: Admin auth works (B2) ──
  Already tested in setup — admin token obtained.
  ✅ PASS: R1: Admin auth works with hashed secret

── R2: Agent registration works (B0) ──
  Already tested in setup — agent registered via launch token.
  ✅ PASS: R2: Agent registration works

── R3: Token renewal works (B1) ──
  Renew response: {"access_token":"<redacted-token>
  ✅ PASS: R3: Token renewal works

── R4: Token revocation + validate (B4) ──
  ✅ PASS: R4: Revoked token correctly rejected

═══════════════════════════════════════════════════════════════
  Results
═══════════════════════════════════════════════════════════════
  PASS: 9
  FAIL: 0
  SKIP: 1
  TOTAL: 10

  ✅ ALL TESTS PASSED
[command exit status: 0]
```

## Verdict (VPS)

PASS — against the bare broker the smoke gate passed all ten steps and ended `L2.5 SMOKE: PASS`; the integration script PASS 9, FAIL 0, SKIP 1 (S5, TLS), "ALL TESTS PASSED". Real CI `smoke-l25` pending until the PR.

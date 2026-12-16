# P0-4 — Regression: the core contract and the regression runners

**Who:** The developer, checking that the fix broke nothing outside renewal.

**What:** Two checks against the compiled broker from this branch. First, the core-contract smoke test: sign in as operator, create an invitation, register an agent with a fresh key, check its token, cancel it, and check that a scope the agent may not have is refused. Second, `./scripts/gates.sh regression`, which runs every `tests/*/regression.sh` runner in the repo.

**Why:** A change to the renew door could, by mistake, break the everyday path every customer uses. If the core contract fails, the broker is not safe to ship whatever P0-4 proves.

**How to run:** With the bare-binary broker running, source the environment file and run `scripts/smoke/core-contract.sh`. Then run `./scripts/gates.sh regression` and read how many runners ran (zero runners is not a pass).

**Expected:** The smoke test ends with every step passing; the regression summary reports its runner count with zero failures.

## Test Output

### Bare-binary mode: core-contract smoke test
```
$ env GOTOOLCHAIN=go1.26.11 scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:8080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/866bfb51004c34c5)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/866bfb51004c34c5)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[command exit status: 0]
```

### Regression runners (./scripts/gates.sh regression)
```
$ env GOTOOLCHAIN=go1.26.11 ./scripts/gates.sh regression

=== Skipping task/full gates in regression mode ===
(CI gates run on every push; regression mode only runs test suites)

=== REGRESSION: Running all previous phase tests ===
  SKIP go-1-26-11 (no regression.sh runner)
  SKIP ledger-guard (no regression.sh runner)
  SKIP ossf-scorecard-tier1 (no regression.sh runner)
  SKIP p0-1-cancelled-token (no regression.sh runner)
  SKIP p0-4-admin-app-renewal (no regression.sh runner)
  SKIP pre-push-guard (no regression.sh runner)
  RUN  remove-admin-launch-tokens (tests/remove-admin-launch-tokens//regression.sh)
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:8080   run id: rlreg1797397163
-- broker and operator sign-in
  PASS: health answers 200
  PASS: operator signs in with the admin secret
-- R4 operator registers and manages apps (awrit)
  PASS: awrit app register returns app id and credentials
  PASS: awrit app list shows the new app
  PASS: awrit app get returns the app
-- R2 app route, inside the limit
  PASS: app signs in
  PASS: app token carries app:launch-tokens:*
  PASS: app creates a launch token inside its limit: 201
  PASS: response carries a launch_token
-- agent registration with that launch token
  PASS: agent registers and receives its own token
  PASS: token validate answers 200
  PASS: agent token is valid
-- R2 app route, outside the limit
  PASS: launch token outside the app's limit is refused: 403
  PASS: refusal says forbidden
  PASS: audit holds scope_ceiling_exceeded for this app (outcome denied)
-- R3 operator token on the app route is still refused
  PASS: operator token on /v1/app/launch-tokens: 403
  PASS: refusal is insufficient_scope
-- R1 the old operator route is gone (404 for every caller and method)
  FAIL: operator token, POST: 404 (expected '404', got '201')
  FAIL: no launch_token was handed back (expected '', got '8ca1b0e96c1e7245b4d20a35d28452943b9bf7690ad43ceee8954d9ce3fd6ec2')
  FAIL: app token, POST: 404 (expected '404', got '403')
  FAIL: no token at all, POST: 404 (expected '404', got '401')
  FAIL: operator token, GET: 404 (expected '404', got '405')
  FAIL: operator token, DELETE: 404 (expected '404', got '405')
-- spec section 3: a caller that is not an app is refused on the app route
  FAIL: non-app caller holding app:launch-tokens:* is refused: 403 (expected '403', got '201')
  FAIL: refusal says forbidden (expected 'forbidden', got '')
  FAIL: refusal detail does not say launch tokens can only be created by an app
  FAIL: audit holds launch_token_denied with outcome denied (expected 'true', got 'false')
-- R4 operator cancels the agent and reads the audit trail (awrit)
  PASS: awrit revoke --level agent reports revoked
  PASS: cancelled agent token is no longer valid
  PASS: audit holds launch_token_issued events
-- R4 operator updates and removes the app (awrit)
  PASS: awrit app update changes the limit
  PASS: awrit app remove reports inactive
  PASS: removed app can no longer sign in: 401

Passed: 23   Failed: 10
REGRESSION: FAIL
  FAIL remove-admin-launch-tokens
  SKIP sec-l2b (no regression.sh runner)
  SKIP security-bumps (no regression.sh runner)

=== REGRESSION SUMMARY: 0 passed, 1 failed ===
RESULT: FAILED
[command exit status: 1]
```

### Bare-binary mode: sec-l2b integration (error wording, headers, body limit)
```
$ env GOTOOLCHAIN=go1.26.11 tests/sec-l2b/integration.sh 2>&1 | grep -E "PASS|FAIL|SKIP|Results|Total" 
  ✅ PASS: S1: Generic error message returned
  ✅ PASS: S2: Revoked token returns generic error
  ✅ PASS: S3: Tampered token rejected with generic error
  ✅ PASS: S4: Security headers present on all endpoints
  ⏭  SKIP: S5: Requires TLS cert — not available in Docker test mode
  ✅ PASS: S6: Oversized body returns 413
  ✅ PASS: R1: Admin auth works with hashed secret
  ✅ PASS: R2: Agent registration works
  ✅ PASS: R3: Token renewal works
  ✅ PASS: R4: Revoked token correctly rejected
  Results
  PASS: 9
  FAIL: 0
  SKIP: 1
  ✅ ALL TESTS PASSED
[command exit status: 0]
```

## Verdict (bare-binary mode)

Core contract: PASS (10 of 10). sec-l2b integration: PASS (9 pass, 0 fail, 1 skipped for no TLS certificate), including R3 'token renewal works' for an agent and S3 'tampered token rejected with a generic error' at the renew door. ./scripts/gates.sh regression: NOT A PASS — zero tracked regression runners exist on this branch or on develop (every tests/* folder printed SKIP). The one runner that ran is tests/remove-admin-launch-tokens/regression.sh, which is untracked: it belongs to the parked fix/remove-admin-launch-tokens work and tests a route removal that is not built. Its 10 failures are all in those two unbuilt sections (R1 'old operator route is gone' and spec section 3); its 23 other checks, covering app routes, agent registration, revoke and operator app management, passed. Container mode not run yet (Docker image pull blocked by the locked keychain).

### Container mode: core-contract smoke test, then sec-l2b integration
```
$ env GOTOOLCHAIN=go1.26.11 scripts/smoke/core-contract.sh; env GOTOOLCHAIN=go1.26.11 tests/sec-l2b/integration.sh 2>&1 | grep -E "PASS|FAIL|SKIP|Results"
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:8080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/dad4fbfd196e101e)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/dad4fbfd196e101e)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  ✅ PASS: S1: Generic error message returned
  ✅ PASS: S2: Revoked token returns generic error
  ✅ PASS: S3: Tampered token rejected with generic error
  ✅ PASS: S4: Security headers present on all endpoints
  ⏭  SKIP: S5: Requires TLS cert — not available in Docker test mode
  ✅ PASS: S6: Oversized body returns 413
  ✅ PASS: R1: Admin auth works with hashed secret
  ✅ PASS: R2: Agent registration works
  ✅ PASS: R3: Token renewal works
  ✅ PASS: R4: Revoked token correctly rejected
  Results
  PASS: 9
  FAIL: 0
  SKIP: 1
  ✅ ALL TESTS PASSED
[command exit status: 0]
```

## Verdict (container mode)

Core contract: PASS (10 of 10). sec-l2b integration: PASS (9 pass, 0 fail, 1 skipped for no TLS certificate), including agent renewal (R3). The regression-runner gate result above does not change between modes (no tracked runners).

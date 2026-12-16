# P3-2 launch-token limits — Regression (devflow step 10)

| | |
|---|---|
| **Who** | Security reviewer / release gate, running the project's own regression and smoke scripts. |
| **What** | After the P3-2 change (launch tokens live at most 30 seconds and work once; `ttl` above 30 or `single_use:false` is refused with 400), re-run every older test suite that has a runner, plus the core smoke test and the SEC-L2b security script, against freshly started brokers. |
| **Why** | If an older suite breaks, either the change damaged something that used to work (agents could no longer join, revocation stopped working, error messages started leaking detail), or an older test still relies on the behaviour P3-2 removed on purpose. We need to know which before merging. |
| **How to run** | From the repo root on branch `fix/p3-2-launch-token-limits`: build `bin/broker`, `bin/awrit`, `bin/edsign`; start a fresh broker (empty database, new signing key, new secret from `openssl rand -base64 32`); run `./scripts/gates.sh regression` with `BROKER_URL` and `AA_ADMIN_SECRET` pointing at it; then a new fresh broker for `scripts/smoke/core-contract.sh`; then another for `tests/sec-l2b/integration.sh`. |
| **Expected** | Every runner passes; the smoke test prints `L2.5 SMOKE: PASS`; SEC-L2b prints `ALL TESTS PASSED`. |

- **Date:** 2026-12-16
- **Commit:** `161db3c` (branch `fix/p3-2-launch-token-limits`)
- **Mode:** VPS (bare compiled binary) for our brokers. `tests/f00/regression.sh` also ran its own Container-mode pass (its own compose project, created and removed by the runner).
- **Ports:** 18080 (f00's own brokers), 18081 (regression), 18082 (smoke), 18083 (SEC-L2b), 18084 (cause probe). Each broker had a fresh data folder under the temp folder and a fresh secret that was never printed.
- **Existing Docker state:** recorded before and after (end of log). No broker container existed beforehand; nothing pre-existing was stopped, reused or wiped.

## Verdict

| Check | Result |
|---|---|
| `./scripts/gates.sh regression` | **FAILED — 2 runners ran: 1 passed, 1 failed** (`REGRESSION SUMMARY: 1 passed, 1 failed`) |
| — `tests/f00/regression.sh` | PASS, VPS and Container mode (82 checks; includes the core smoke and SEC-L2b in each mode). Note: `tests/f00/` is **untracked** on this branch; it ran because it is present in the working folder. |
| — `tests/remove-admin-launch-tokens/regression.sh` | **FAIL — 23 passed, 9 failed** |
| — 11 other `tests/*` folders | SKIP: no `regression.sh` runner (fix1, go-1-26-11, ledger-guard, ossf-scorecard-tier1, p0-1, p0-4, p0-6, p0-7, pre-push-guard, sec-l2b, security-bumps) |
| `scripts/smoke/core-contract.sh` | **PASS** (10/10) on its own fresh broker |
| `tests/sec-l2b/integration.sh` (standalone) | **PASS** (9 pass, 0 fail, 1 skip: S5 HSTS needs TLS) |

## The failure and its cause

`tests/remove-admin-launch-tokens/regression.sh` line 75 asks for a launch token with `"ttl":60`:

```
LT_REQ='{"agent_name":"rl-reg-agent","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'
```

P3-2 now refuses any `ttl` above 30 seconds. The first failure is that refusal; the other 8 follow from it (no launch token, so no agent, so the agent-token, revoke and `launch_token_issued` audit checks have nothing to work on; the "agent token on the app route" check gets 401 for an empty token instead of 403).

Cause probe on its own fresh broker (port 18084), same request with and without `ttl`:

```
REQUEST: {"agent_name":"rl-reg-agent","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}
HTTP 400
{"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"ttl must be between 1 and 30 seconds","instance":"/v1/app/launch-tokens","error_code":"invalid_request","request_id":"ea425d0531a3f1d6"}
REQUEST: {"agent_name":"rl-reg-agent","allowed_scope":["read:data:*"],"max_ttl":300}
HTTP 201
{"launch_token":"<redacted>","expires_at":"2026-12-16T12:45:24Z","policy":{"allowed_scope":["read:data:*"],"max_ttl":300}}
```

**Conclusion:** caused by the P3-2 change, and it is the intended behaviour (owner decision: refuse, not cap). The older regression runner encodes the pre-P3-2 contract (`ttl:60`). No product regression was found: every other check in that runner, all 82 f00 checks in both modes, the smoke and SEC-L2b pass. The runner needs updating (for example `"ttl":30` or no `ttl`); that is a test change for the owner to approve, not made here.

## Harness notes

- A first attempt inside the agent sandbox was void: the sandbox blocked the Go build cache (so f00 could not build) and the smoke / SEC-L2b scripts' hard-coded writes to `/tmp/rev_resp.json` (curl exit 23). The run below was repeated outside the sandbox; it is the one that counts.
- f00's Container pass leaves its built image `aa-f00-reg-…-broker:latest` behind (`compose down -v` removes the container, volume and network, not the image). Not deleted.

## Full output (scrubbed: tokens, nonces, local paths, user name and process ids removed)

```
===== git =====
fix/p3-2-launch-token-limits
161db3c docs(launch-tokens): review fixes for P3-2
===== build (compiled binaries) =====
built bin/broker
built bin/awrit
built bin/edsign
built edsign helper (tmp)
total 77744
drwxr-xr-x@  5 <user>  staff       160 Dec 16 07:44 .
drwxr-xr-x@ 51 <user>  staff      1632 Dec 16 07:39 ..
-rwxr-xr-x@  1 <user>  wheel  15243218 Dec 16 07:44 awrit
-rwxr-xr-x@  1 <user>  wheel  21329266 Dec 16 07:44 broker
-rwxr-xr-x@  1 <user>  wheel   3224834 Dec 16 07:44 edsign

===== PHASE 1: ./scripts/gates.sh regression =====
[harness] fresh broker 'regression' healthy on port 18081 (pid <pid>, new DB, new key, new secret)

=== Skipping task/full gates in regression mode ===
(CI gates run on every push; regression mode only runs test suites)

=== REGRESSION: Running all previous phase tests ===
  RUN  f00 (tests/f00//regression.sh)
F00 regression: no AA_*_ENABLED variables were set
F00 regression: built bin/broker

=== VPS mode: ./bin/broker on http://127.0.0.1:18080 ===
  [1] PASS: VPS broker healthy
--- existing smoke: scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/47219870db128584)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/47219870db128584)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [2] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T12:44:22Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/7bc81e4ddf5bff07

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/22b4fb305e103249
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/22b4fb305e103249","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"61598d7140d76c2e"}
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
  Renew response: {"access_token":"<redacted>"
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
  [3] PASS: tests/sec-l2b/integration.sh
--- route block (routes the two scripts above do not cover)
  [4] PASS: POST /v1/admin/auth
  [5] PASS: POST /v1/admin/apps
  [6] PASS: created app scope and TTL
  [7] PASS: GET /v1/admin/apps
  [8] PASS: listed app identity and scope
  [9] PASS: GET /v1/admin/apps/{id}
  [10] PASS: retrieved app fields
  [11] PASS: PUT /v1/admin/apps/{id}
  [12] PASS: updated app fields
  [13] PASS: POST /v1/app/auth
  [14] PASS: app auth scope and TTL
  [15] PASS: POST /v1/app/launch-tokens within ceiling
  [16] PASS: POST /v1/app/launch-tokens above ceiling
  [17] PASS: POST /v1/app/launch-tokens (second agent)
  [18] PASS: POST /v1/register (f00-task-a)
  [19] PASS: registration TTL
  [20] PASS: issued scope and TTL
  [21] PASS: POST /v1/register (f00-task-b)
  [22] PASS: registration TTL
  [23] PASS: issued scope and TTL
  [24] PASS: POST /v1/token/renew
  [25] PASS: renewal TTL
  [26] PASS: renewal predecessor validation
  [27] PASS: renewal revokes predecessor
  [28] PASS: renewed scope and TTL
  [29] PASS: POST /v1/delegate narrower
  [30] PASS: delegation TTL and chain
  [31] PASS: delegated scope and TTL
  [32] PASS: POST /v1/delegate wider
  [33] PASS: POST /v1/token/release
  [34] PASS: released token validation
  [35] PASS: release invalidates token
  [36] PASS: released token cannot renew
  [37] PASS: GET /v1/audit/events (admin)
  [38] PASS: GET /v1/audit/events (agent token)
  [39] PASS: POST /v1/revoke without a token
  [40] PASS: DELETE /v1/admin/apps/{id}
  [41] PASS: deleted app identity/status

=== Container mode: docker compose stack on http://127.0.0.1:18080 ===
 Image aa-f00-reg-f00-reg-rvdgc8-81012-broker Building 
#1 [internal] load local bake definitions
#1 reading from stdin 580B done
#1 DONE 0.0s

#2 [internal] load build definition from Dockerfile
#2 transferring dockerfile: 2.54kB done
#2 DONE 0.0s

#3 [internal] load metadata for docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#3 DONE 0.0s

#4 [internal] load metadata for docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#4 DONE 0.1s

#5 [internal] load .dockerignore
#5 transferring context: 2B done
#5 DONE 0.0s

#6 [broker 1/4] FROM docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#6 resolve docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507 done
#6 DONE 0.0s

#7 [builder 1/6] FROM docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#7 resolve docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031 done
#7 DONE 0.0s

#8 [internal] load build context
#8 transferring context: 40.23MB 0.3s done
#8 DONE 0.3s

#9 [builder 2/6] WORKDIR /app
#9 CACHED

#10 [builder 3/6] COPY go.mod go.sum ./
#10 CACHED

#11 [builder 4/6] RUN go mod download
#11 CACHED

#12 [builder 5/6] COPY . .
#12 DONE 0.2s

#13 [builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o broker ./cmd/broker
#13 DONE 4.6s

#14 [broker 2/4] RUN apk --no-cache upgrade && apk --no-cache add ca-certificates sqlite curl
#14 CACHED

#15 [broker 3/4] WORKDIR /root/
#15 CACHED

#16 [broker 4/4] COPY --from=builder /app/broker .
#16 CACHED

#17 exporting to image
#17 exporting layers done
#17 exporting manifest sha256:4999d287f06cd058155ecf8251f73ee2abf52014d16b9b3ae34370cb0b367fb8 done
#17 exporting config sha256:aafae404da8f50281b6c4450a444aaba2302fc780afbb023a20d33fd294f5222 done
#17 exporting attestation manifest sha256:6c5c725bafbeab044f46acc6673854bec51cb603bb7947d9892766cce74e088d done
#17 exporting manifest list sha256:9bf0a81ea68cb2820f0dfc0534e5c5b03b98cb3993cec78b45ce50b37c400079 done
#17 naming to docker.io/library/aa-f00-reg-f00-reg-rvdgc8-81012-broker:latest done
#17 unpacking to docker.io/library/aa-f00-reg-f00-reg-rvdgc8-81012-broker:latest 0.1s done
#17 DONE 0.2s

#18 resolving provenance for metadata file
#18 DONE 0.0s
 Image aa-f00-reg-f00-reg-rvdgc8-81012-broker Built 
 Volume aa-f00-reg-f00-reg-rvdgc8-81012_broker-data Creating 
 Network aa-f00-reg-f00-reg-rvdgc8-81012_agentwrit-net Creating 
 Volume aa-f00-reg-f00-reg-rvdgc8-81012_broker-data Created 
 Network aa-f00-reg-f00-reg-rvdgc8-81012_agentwrit-net Created 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Creating 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Created 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Starting 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Started 
  [42] PASS: Container broker healthy
--- existing smoke: scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/70d2b1f85b0dec81)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/70d2b1f85b0dec81)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [43] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T12:44:32Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/5f80f17b8d3aab0c

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/30e4f60133b4ea44
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/30e4f60133b4ea44","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"0f64fce56109d036"}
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
  Renew response: {"access_token":"<redacted>"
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
  [44] PASS: tests/sec-l2b/integration.sh
--- route block (routes the two scripts above do not cover)
  [45] PASS: POST /v1/admin/auth
  [46] PASS: POST /v1/admin/apps
  [47] PASS: created app scope and TTL
  [48] PASS: GET /v1/admin/apps
  [49] PASS: listed app identity and scope
  [50] PASS: GET /v1/admin/apps/{id}
  [51] PASS: retrieved app fields
  [52] PASS: PUT /v1/admin/apps/{id}
  [53] PASS: updated app fields
  [54] PASS: POST /v1/app/auth
  [55] PASS: app auth scope and TTL
  [56] PASS: POST /v1/app/launch-tokens within ceiling
  [57] PASS: POST /v1/app/launch-tokens above ceiling
  [58] PASS: POST /v1/app/launch-tokens (second agent)
  [59] PASS: POST /v1/register (f00-task-a)
  [60] PASS: registration TTL
  [61] PASS: issued scope and TTL
  [62] PASS: POST /v1/register (f00-task-b)
  [63] PASS: registration TTL
  [64] PASS: issued scope and TTL
  [65] PASS: POST /v1/token/renew
  [66] PASS: renewal TTL
  [67] PASS: renewal predecessor validation
  [68] PASS: renewal revokes predecessor
  [69] PASS: renewed scope and TTL
  [70] PASS: POST /v1/delegate narrower
  [71] PASS: delegation TTL and chain
  [72] PASS: delegated scope and TTL
  [73] PASS: POST /v1/delegate wider
  [74] PASS: POST /v1/token/release
  [75] PASS: released token validation
  [76] PASS: release invalidates token
  [77] PASS: released token cannot renew
  [78] PASS: GET /v1/audit/events (admin)
  [79] PASS: GET /v1/audit/events (agent token)
  [80] PASS: POST /v1/revoke without a token
  [81] PASS: DELETE /v1/admin/apps/{id}
  [82] PASS: deleted app identity/status
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Stopping 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Stopped 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Removing 
 Container aa-f00-reg-f00-reg-rvdgc8-81012-broker-1 Removed 
 Volume aa-f00-reg-f00-reg-rvdgc8-81012_broker-data Removing 
 Network aa-f00-reg-f00-reg-rvdgc8-81012_agentwrit-net Removing 
 Volume aa-f00-reg-f00-reg-rvdgc8-81012_broker-data Removed 
 Network aa-f00-reg-f00-reg-rvdgc8-81012_agentwrit-net Removed 

F00 REGRESSION: PASS (both)
  PASS f00
  SKIP fix1 (no regression.sh runner)
  SKIP go-1-26-11 (no regression.sh runner)
  SKIP ledger-guard (no regression.sh runner)
  SKIP ossf-scorecard-tier1 (no regression.sh runner)
  SKIP p0-1-cancelled-token (no regression.sh runner)
  SKIP p0-4-admin-app-renewal (no regression.sh runner)
  SKIP p0-6-only-agents-delegate (no regression.sh runner)
  SKIP p0-7-delegated-token-lifetime (no regression.sh runner)
  SKIP pre-push-guard (no regression.sh runner)
  RUN  remove-admin-launch-tokens (tests/remove-admin-launch-tokens//regression.sh)
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:18081   run id: rlreg1797425075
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
  FAIL: app creates a launch token inside its limit: 201 (expected '201', got '400')
  FAIL: no launch_token in the 201 response
-- agent registration with that launch token
  FAIL: agent registration failed
  FAIL: token validate answers 200 (expected '200', got '400')
  FAIL: agent token is valid (expected 'true', got 'null')
-- R2 app route, outside the limit
  PASS: launch token outside the app's limit is refused: 403
  PASS: refusal says forbidden
  PASS: audit holds scope_ceiling_exceeded for this app (outcome denied)
-- R3 operator token on the app route is still refused
  PASS: operator token on /v1/app/launch-tokens: 403
  PASS: refusal is insufficient_scope
-- R1 the old operator route is gone (404 for every caller and method)
  PASS: operator token, POST: 404
  PASS: no launch_token was handed back
  PASS: app token, POST: 404
  PASS: no token at all, POST: 404
  PASS: operator token, GET: 404
  PASS: operator token, DELETE: 404
-- spec section 3: a caller that is not an app is refused on the app route
  PASS: app cannot delegate app:launch-tokens:* to its agent: 403
  FAIL: the agent's own token is refused on the app route: 403 (expected '403', got '401')
  PASS: no launch_token was handed to the agent
-- R4 operator cancels the agent and reads the audit trail (awrit)
  FAIL: awrit revoke --level agent reports revoked (expected 'true', got '')
  FAIL: cancelled agent token is no longer valid (expected 'false', got 'null')
  FAIL: audit holds launch_token_issued events (expected 'true', got 'false')
-- R4 operator updates and removes the app (awrit)
  PASS: awrit app update changes the limit
  PASS: awrit app remove reports inactive
  PASS: removed app can no longer sign in: 401

Passed: 23   Failed: 9
REGRESSION: FAIL
  FAIL remove-admin-launch-tokens
  SKIP sec-l2b (no regression.sh runner)
  SKIP security-bumps (no regression.sh runner)

=== REGRESSION SUMMARY: 1 passed, 1 failed ===
RESULT: FAILED
[harness] gates.sh regression exit code: 1
[harness] stopped broker pid <pid>

===== PHASE 2: scripts/smoke/core-contract.sh =====
[harness] fresh broker 'smoke' healthy on port 18082 (pid <pid>, new DB, new key, new secret)
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18082
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/4b408ca14d38248e)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/4b408ca14d38248e)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[harness] core-contract.sh exit code: 0
[harness] stopped broker pid <pid>

===== PHASE 3: tests/sec-l2b/integration.sh (standalone) =====
[harness] fresh broker 'secl2b' healthy on port 18083 (pid <pid>, new DB, new key, new secret)

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18083
  Date:   2026-12-16T12:44:39Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/f0b4df93e6a2bcd8

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/d9bd85791211c225
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/d9bd85791211c225","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"11fe43301e8d978c"}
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
  Renew response: {"access_token":"<redacted>"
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
[harness] sec-l2b integration.sh exit code: 0
[harness] stopped broker pid <pid>

===== docker state after run =====
CONTAINER ID   IMAGE                             COMMAND                  CREATED        STATUS                      PORTS                                                                                      NAMES
f6c5539e353c   b4d3b76f363a                      "/app/start-all.sh"      4 days ago     Up 4 days                   0.0.0.0:8888->8888/tcp, [::]:8888->8888/tcp, 0.0.0.0:9999->9999/tcp, [::]:9999->9999/tcp   hindsight
5e52b56b977d   jupyter/minimal-notebook:latest   "tini -g -- start-no…"   7 weeks ago    Created                                                                                                                lab01-jupyter
7a7fabf83396   lab01-foundations-chatbot         "python app.py"          7 weeks ago    Created                                                                                                                lab01-chatbot
890af5b6f375   curlimages/curl:latest            "sh -c 'curl -X POST…"   7 weeks ago    Created                                                                                                                lab01-ollama-setup
1fe599fd1f85   chromadb/chroma:latest            "dumb-init -- chroma…"   7 weeks ago    Exited (0) 7 weeks ago                                                                                                 lab01-chromadb
5385a2122650   ollama/ollama:latest              "/bin/ollama serve"      7 weeks ago    Exited (0) 7 weeks ago                                                                                                 lab01-ollama
934e276d0958   b4d3b76f363a                      "/app/start-all.sh"      2 months ago   Exited (0) 4 days ago                                                                                                  hindsight-openai-backup
ef5db5a467de   qdrant/qdrant                     "./entrypoint.sh"        2 months ago   Exited (255) 2 months ago   0.0.0.0:6333-6334->6333-6334/tcp                                                           goofy_elbakyan
DRIVER    VOLUME NAME
local     agentwrit-demo_broker-data
local     awrit-secbump_broker-data
local     hindsight-data
local     lab01-foundations_chroma_data
local     lab01-foundations_ollama_data
[harness] done
```


---

# Re-run after the runner's ttl was set to 30

- **Date:** 2026-12-16
- **Commit:** `19d926d` ("test: earlier fixes' runners ask for 30-second launch tokens (P3-2)"). The `ttl` fix was already committed when this run started; the working tree had no change to the runner.
- **Change under test:** `tests/remove-admin-launch-tokens/regression.sh` lines 75 (`LT_REQ`) and 89 (`OUT_REQ`) now send `"ttl":30` instead of `"ttl":60`. No product code changed.
- **Run:** `./scripts/gates.sh regression` in full. Fresh binaries; fresh broker on 18081 (empty database, new signing key, new secret from `openssl rand -base64 32`, never printed); f00 started its own fresh brokers on 18080 (bare binary, then its own compose project). Docker state recorded before and after: unchanged; nothing pre-existing touched. The broker was stopped at the end.

## Verdict

| Check | Result |
|---|---|
| `./scripts/gates.sh regression` | **PASSED — 2 runners ran: 2 passed, 0 failed** (`REGRESSION SUMMARY: 2 passed, 0 failed`, `RESULT: PASSED`) |
| — `tests/f00/regression.sh` | PASS, VPS and Container mode (82 checks; includes core smoke and SEC-L2b in each mode). Still untracked on this branch. |
| — `tests/remove-admin-launch-tokens/regression.sh` | PASS — 32 passed, 0 failed |
| — 11 other `tests/*` folders | SKIP: no `regression.sh` runner |

The smoke (`scripts/smoke/core-contract.sh`) and SEC-L2b standalone results from the first run stand. Both also passed again in this run inside f00, in both modes.

## Full output (scrubbed: tokens, nonces, local paths, user name and process ids removed)

```
===== docker state before run =====
CONTAINER ID   IMAGE                             COMMAND                  CREATED        STATUS                      PORTS                                                                                      NAMES
f6c5539e353c   b4d3b76f363a                      "/app/start-all.sh"      4 days ago     Up 4 days                   0.0.0.0:8888->8888/tcp, [::]:8888->8888/tcp, 0.0.0.0:9999->9999/tcp, [::]:9999->9999/tcp   hindsight
5e52b56b977d   jupyter/minimal-notebook:latest   "tini -g -- start-no…"   7 weeks ago    Created                                                                                                                lab01-jupyter
7a7fabf83396   lab01-foundations-chatbot         "python app.py"          7 weeks ago    Created                                                                                                                lab01-chatbot
890af5b6f375   curlimages/curl:latest            "sh -c 'curl -X POST…"   7 weeks ago    Created                                                                                                                lab01-ollama-setup
1fe599fd1f85   chromadb/chroma:latest            "dumb-init -- chroma…"   7 weeks ago    Exited (0) 7 weeks ago                                                                                                 lab01-chromadb
5385a2122650   ollama/ollama:latest              "/bin/ollama serve"      7 weeks ago    Exited (0) 7 weeks ago                                                                                                 lab01-ollama
934e276d0958   b4d3b76f363a                      "/app/start-all.sh"      2 months ago   Exited (0) 4 days ago                                                                                                  hindsight-openai-backup
ef5db5a467de   qdrant/qdrant                     "./entrypoint.sh"        2 months ago   Exited (255) 2 months ago   0.0.0.0:6333-6334->6333-6334/tcp                                                           goofy_elbakyan
DRIVER    VOLUME NAME
local     agentwrit-demo_broker-data
local     awrit-secbump_broker-data
local     hindsight-data
local     lab01-foundations_chroma_data
local     lab01-foundations_ollama_data
===== git =====
fix/p3-2-launch-token-limits
19d926d test: earlier fixes' runners ask for 30-second launch tokens (P3-2)
75:LT_REQ='{"agent_name":"rl-reg-agent","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":30}'
89:OUT_REQ='{"agent_name":"rl-reg-greedy","allowed_scope":["delete:data:*"],"max_ttl":300,"ttl":30}'
===== build (compiled binaries) =====
built bin/broker
built bin/awrit
built bin/edsign

===== ./scripts/gates.sh regression =====
[harness] fresh broker 'regression2' healthy on port 18081 (pid <pid>, new DB, new key, new secret)

=== Skipping task/full gates in regression mode ===
(CI gates run on every push; regression mode only runs test suites)

=== REGRESSION: Running all previous phase tests ===
  RUN  f00 (tests/f00//regression.sh)
F00 regression: no AA_*_ENABLED variables were set
F00 regression: built bin/broker

=== VPS mode: ./bin/broker on http://127.0.0.1:18080 ===
  [1] PASS: VPS broker healthy
--- existing smoke: scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/06bd1e8d195bf4e7)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/06bd1e8d195bf4e7)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [2] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T12:46:51Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/19744bf10cf99c30

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/8945f9549e3deeea
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/8945f9549e3deeea","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"efbb6c437953f46e"}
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
  Renew response: {"access_token":"<redacted>"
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
  [3] PASS: tests/sec-l2b/integration.sh
--- route block (routes the two scripts above do not cover)
  [4] PASS: POST /v1/admin/auth
  [5] PASS: POST /v1/admin/apps
  [6] PASS: created app scope and TTL
  [7] PASS: GET /v1/admin/apps
  [8] PASS: listed app identity and scope
  [9] PASS: GET /v1/admin/apps/{id}
  [10] PASS: retrieved app fields
  [11] PASS: PUT /v1/admin/apps/{id}
  [12] PASS: updated app fields
  [13] PASS: POST /v1/app/auth
  [14] PASS: app auth scope and TTL
  [15] PASS: POST /v1/app/launch-tokens within ceiling
  [16] PASS: POST /v1/app/launch-tokens above ceiling
  [17] PASS: POST /v1/app/launch-tokens (second agent)
  [18] PASS: POST /v1/register (f00-task-a)
  [19] PASS: registration TTL
  [20] PASS: issued scope and TTL
  [21] PASS: POST /v1/register (f00-task-b)
  [22] PASS: registration TTL
  [23] PASS: issued scope and TTL
  [24] PASS: POST /v1/token/renew
  [25] PASS: renewal TTL
  [26] PASS: renewal predecessor validation
  [27] PASS: renewal revokes predecessor
  [28] PASS: renewed scope and TTL
  [29] PASS: POST /v1/delegate narrower
  [30] PASS: delegation TTL and chain
  [31] PASS: delegated scope and TTL
  [32] PASS: POST /v1/delegate wider
  [33] PASS: POST /v1/token/release
  [34] PASS: released token validation
  [35] PASS: release invalidates token
  [36] PASS: released token cannot renew
  [37] PASS: GET /v1/audit/events (admin)
  [38] PASS: GET /v1/audit/events (agent token)
  [39] PASS: POST /v1/revoke without a token
  [40] PASS: DELETE /v1/admin/apps/{id}
  [41] PASS: deleted app identity/status

=== Container mode: docker compose stack on http://127.0.0.1:18080 ===
 Image aa-f00-reg-f00-reg-gxfjf2-84066-broker Building 
#1 [internal] load local bake definitions
#1 reading from stdin 580B done
#1 DONE 0.0s

#2 [internal] load build definition from Dockerfile
#2 transferring dockerfile: 2.54kB done
#2 DONE 0.0s

#3 [internal] load metadata for docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#3 DONE 0.1s

#4 [internal] load metadata for docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#4 ...

#5 [auth] library/golang:pull token for registry-1.docker.io
#5 DONE 0.0s

#4 [internal] load metadata for docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#4 DONE 0.7s

#6 [internal] load .dockerignore
#6 transferring context: 2B done
#6 DONE 0.0s

#7 [broker 1/4] FROM docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#7 resolve docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507 done
#7 DONE 0.0s

#8 [builder 1/6] FROM docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#8 resolve docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031 done
#8 DONE 0.0s

#9 [internal] load build context
#9 transferring context: 40.21MB 0.3s done
#9 DONE 0.3s

#10 [builder 2/6] WORKDIR /app
#10 CACHED

#11 [builder 3/6] COPY go.mod go.sum ./
#11 CACHED

#12 [builder 4/6] RUN go mod download
#12 CACHED

#13 [builder 5/6] COPY . .
#13 DONE 0.2s

#14 [builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o broker ./cmd/broker
#14 DONE 4.6s

#15 [broker 2/4] RUN apk --no-cache upgrade && apk --no-cache add ca-certificates sqlite curl
#15 CACHED

#16 [broker 3/4] WORKDIR /root/
#16 CACHED

#17 [broker 4/4] COPY --from=builder /app/broker .
#17 CACHED

#18 exporting to image
#18 exporting layers done
#18 exporting manifest sha256:46fceea5403bbd3697b6a78780c5525218e522e0f670c4812a4dc1e12245c4ce done
#18 exporting config sha256:b853548ed344fc209a4aaf3b04597a79267b953f6f0a567f81d4e5615341fb6e done
#18 exporting attestation manifest sha256:0ce4c1389c71e30757eddc1e67b6b486b1dd5d454453b1ec8f722f56bfa86083 done
#18 exporting manifest list sha256:fc00f81d04e759ce28b39c8cbf70a0193c6d728e475fcae0b3133ec1edc406a2 done
#18 naming to docker.io/library/aa-f00-reg-f00-reg-gxfjf2-84066-broker:latest done
#18 unpacking to docker.io/library/aa-f00-reg-f00-reg-gxfjf2-84066-broker:latest done
#18 DONE 0.0s

#19 resolving provenance for metadata file
#19 DONE 0.0s
 Image aa-f00-reg-f00-reg-gxfjf2-84066-broker Built 
 Network aa-f00-reg-f00-reg-gxfjf2-84066_agentwrit-net Creating 
 Volume aa-f00-reg-f00-reg-gxfjf2-84066_broker-data Creating 
 Volume aa-f00-reg-f00-reg-gxfjf2-84066_broker-data Created 
 Network aa-f00-reg-f00-reg-gxfjf2-84066_agentwrit-net Created 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Creating 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Created 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Starting 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Started 
  [42] PASS: Container broker healthy
--- existing smoke: scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/a0d53870916df5c1)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/a0d53870916df5c1)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [43] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T12:47:01Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/70bd0cc82b13761d

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/47ce4b9624742208
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/47ce4b9624742208","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"76950be46062e27e"}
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
  Renew response: {"access_token":"<redacted>"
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
  [44] PASS: tests/sec-l2b/integration.sh
--- route block (routes the two scripts above do not cover)
  [45] PASS: POST /v1/admin/auth
  [46] PASS: POST /v1/admin/apps
  [47] PASS: created app scope and TTL
  [48] PASS: GET /v1/admin/apps
  [49] PASS: listed app identity and scope
  [50] PASS: GET /v1/admin/apps/{id}
  [51] PASS: retrieved app fields
  [52] PASS: PUT /v1/admin/apps/{id}
  [53] PASS: updated app fields
  [54] PASS: POST /v1/app/auth
  [55] PASS: app auth scope and TTL
  [56] PASS: POST /v1/app/launch-tokens within ceiling
  [57] PASS: POST /v1/app/launch-tokens above ceiling
  [58] PASS: POST /v1/app/launch-tokens (second agent)
  [59] PASS: POST /v1/register (f00-task-a)
  [60] PASS: registration TTL
  [61] PASS: issued scope and TTL
  [62] PASS: POST /v1/register (f00-task-b)
  [63] PASS: registration TTL
  [64] PASS: issued scope and TTL
  [65] PASS: POST /v1/token/renew
  [66] PASS: renewal TTL
  [67] PASS: renewal predecessor validation
  [68] PASS: renewal revokes predecessor
  [69] PASS: renewed scope and TTL
  [70] PASS: POST /v1/delegate narrower
  [71] PASS: delegation TTL and chain
  [72] PASS: delegated scope and TTL
  [73] PASS: POST /v1/delegate wider
  [74] PASS: POST /v1/token/release
  [75] PASS: released token validation
  [76] PASS: release invalidates token
  [77] PASS: released token cannot renew
  [78] PASS: GET /v1/audit/events (admin)
  [79] PASS: GET /v1/audit/events (agent token)
  [80] PASS: POST /v1/revoke without a token
  [81] PASS: DELETE /v1/admin/apps/{id}
  [82] PASS: deleted app identity/status
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Stopping 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Stopped 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Removing 
 Container aa-f00-reg-f00-reg-gxfjf2-84066-broker-1 Removed 
 Volume aa-f00-reg-f00-reg-gxfjf2-84066_broker-data Removing 
 Network aa-f00-reg-f00-reg-gxfjf2-84066_agentwrit-net Removing 
 Volume aa-f00-reg-f00-reg-gxfjf2-84066_broker-data Removed 
 Network aa-f00-reg-f00-reg-gxfjf2-84066_agentwrit-net Removed 

F00 REGRESSION: PASS (both)
  PASS f00
  SKIP fix1 (no regression.sh runner)
  SKIP go-1-26-11 (no regression.sh runner)
  SKIP ledger-guard (no regression.sh runner)
  SKIP ossf-scorecard-tier1 (no regression.sh runner)
  SKIP p0-1-cancelled-token (no regression.sh runner)
  SKIP p0-4-admin-app-renewal (no regression.sh runner)
  SKIP p0-6-only-agents-delegate (no regression.sh runner)
  SKIP p0-7-delegated-token-lifetime (no regression.sh runner)
  SKIP pre-push-guard (no regression.sh runner)
  RUN  remove-admin-launch-tokens (tests/remove-admin-launch-tokens//regression.sh)
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:18081   run id: rlreg1797425224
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
  PASS: operator token, POST: 404
  PASS: no launch_token was handed back
  PASS: app token, POST: 404
  PASS: no token at all, POST: 404
  PASS: operator token, GET: 404
  PASS: operator token, DELETE: 404
-- spec section 3: a caller that is not an app is refused on the app route
  PASS: app cannot delegate app:launch-tokens:* to its agent: 403
  PASS: the agent's own token is refused on the app route: 403
  PASS: no launch_token was handed to the agent
-- R4 operator cancels the agent and reads the audit trail (awrit)
  PASS: awrit revoke --level agent reports revoked
  PASS: cancelled agent token is no longer valid
  PASS: audit holds launch_token_issued events
-- R4 operator updates and removes the app (awrit)
  PASS: awrit app update changes the limit
  PASS: awrit app remove reports inactive
  PASS: removed app can no longer sign in: 401

Passed: 32   Failed: 0
REGRESSION: PASS
  PASS remove-admin-launch-tokens
  SKIP sec-l2b (no regression.sh runner)
  SKIP security-bumps (no regression.sh runner)

=== REGRESSION SUMMARY: 2 passed, 0 failed ===
RESULT: PASSED
[harness] gates.sh regression exit code: 0
[harness] stopped broker pid <pid>

===== docker state after run =====
CONTAINER ID   IMAGE                             COMMAND                  CREATED        STATUS                      PORTS                                                                                      NAMES
f6c5539e353c   b4d3b76f363a                      "/app/start-all.sh"      4 days ago     Up 4 days                   0.0.0.0:8888->8888/tcp, [::]:8888->8888/tcp, 0.0.0.0:9999->9999/tcp, [::]:9999->9999/tcp   hindsight
5e52b56b977d   jupyter/minimal-notebook:latest   "tini -g -- start-no…"   7 weeks ago    Created                                                                                                                lab01-jupyter
7a7fabf83396   lab01-foundations-chatbot         "python app.py"          7 weeks ago    Created                                                                                                                lab01-chatbot
890af5b6f375   curlimages/curl:latest            "sh -c 'curl -X POST…"   7 weeks ago    Created                                                                                                                lab01-ollama-setup
1fe599fd1f85   chromadb/chroma:latest            "dumb-init -- chroma…"   7 weeks ago    Exited (0) 7 weeks ago                                                                                                 lab01-chromadb
5385a2122650   ollama/ollama:latest              "/bin/ollama serve"      7 weeks ago    Exited (0) 7 weeks ago                                                                                                 lab01-ollama
934e276d0958   b4d3b76f363a                      "/app/start-all.sh"      2 months ago   Exited (0) 4 days ago                                                                                                  hindsight-openai-backup
ef5db5a467de   qdrant/qdrant                     "./entrypoint.sh"        2 months ago   Exited (255) 2 months ago   0.0.0.0:6333-6334->6333-6334/tcp                                                           goofy_elbakyan
DRIVER    VOLUME NAME
local     agentwrit-demo_broker-data
local     awrit-secbump_broker-data
local     hindsight-data
local     lab01-foundations_chroma_data
local     lab01-foundations_ollama_data
[harness] done
```

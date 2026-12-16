# P0-2 — Regression and smoke after the fix

**Who:** The security reviewer, checking that the fix broke nothing that already worked.

**What:** After both modes of the P0-2 stories passed, every earlier feature's regression runner is run again through the project's regression gate (`./scripts/gates.sh regression`, which runs each `tests/*/regression.sh`), and the core-contract smoke test (`scripts/smoke/core-contract.sh`) is run against a fresh broker of this branch.

**Why:** A security fix that quietly breaks registration, app sign-in, token checking, revocation or the audit trail would trade one problem for another, and every customer upgrading for the fix would hit it.

**How to run:** From the repo root, start a fresh bare broker of this branch (new database, key and admin secret) on 127.0.0.1:18082 for the runners that need one already up, then run `./scripts/gates.sh regression` and `bash scripts/smoke/core-contract.sh` with `BROKER_URL` and `AA_ADMIN_SECRET` pointing at it. `tests/f00/regression.sh` starts and stops its own brokers (port 18080, bare and container).

**Expected:** Every regression runner found runs and passes (zero runners would not be a pass), the summary says `RESULT: PASSED`, and the smoke prints `L2.5 SMOKE: PASS`.

## Run 2 on dd5c9e0 — output

Run at 2026-12-16T22:02:30Z, branch commit dd5c9e0.

```
$ p02_mode vps
mode: vps (work folder: $TMPDIR/p02-work-regression)
[command exit status: 0]
$ p02_check_free
nothing named p02test, no agentwrit-broker:p02prev, port 18082 free
[command exit status: 0]
$ lsof -nP -iTCP:18080 -sTCP:LISTEN || echo "port 18080 free"
port 18080 free
[command exit status: 0]
$ docker images --format '{{.Repository}}:{{.Tag}}' | sort > "$P02_WORK/images-before.txt"
[command exit status: 0]
$ go build -o $SCRATCH/edsign ./tests/sec-l2b/edsign
[command exit status: 0]
$ p02_broker new
broker version: new (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

### Regression gate: ./scripts/gates.sh regression

```
$ ./scripts/gates.sh regression

=== Skipping task/full gates in regression mode ===
(CI gates run on every push; regression mode only runs test suites)

=== REGRESSION: Running all previous phase tests ===
  SKIP app-n1-agent-ttl-under-app (no regression.sh runner)
  SKIP bp-a8-launch-token-reuse-audit (no regression.sh runner)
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
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/9349d9c6898f73fb)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/9349d9c6898f73fb)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [2] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T22:02:34Z

── Setup: Admin auth + Agent registration ──
  Admin token: eyJhbGciOi... (cut to 10 characters in the public copy)
  Launch token: 688f8aa0c5... (cut to 10 characters in the public copy)
  Nonce: e948268d4fe2b4947d8a...
  Agent token:  eyJhbGciOi... (cut to 10 characters in the public copy)
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/ac5a3b8e16b3596f

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/3adf8e576a5ec45c
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/3adf8e576a5ec45c","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"986e1c9b0d26f0e1"}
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
  Renew response: {"access_token":"eyJhbGciOi…(cut to 10 characters in the public copy)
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
 Image aa-f00-reg-f00-reg-f2nu5m-73978-broker Building 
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
#9 transferring context: 21.89MB 0.2s done
#9 DONE 0.2s

#10 [builder 2/6] WORKDIR /app
#10 CACHED

#11 [builder 3/6] COPY go.mod go.sum ./
#11 CACHED

#12 [builder 4/6] RUN go mod download
#12 CACHED

#13 [builder 5/6] COPY . .
#13 DONE 0.2s

#14 [builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o broker ./cmd/broker
#14 DONE 4.8s

#15 [broker 2/4] RUN apk --no-cache upgrade && apk --no-cache add ca-certificates sqlite curl
#15 CACHED

#16 [broker 3/4] WORKDIR /root/
#16 CACHED

#17 [broker 4/4] COPY --from=builder /app/broker .
#17 CACHED

#18 exporting to image
#18 exporting layers done
#18 exporting manifest sha256:9c20da9b089acaa84f00f36228cdc931cb0f8718389ce383061c246ac14adfec done
#18 exporting config sha256:312c5692f2b32e41c41ed415f24a50f375cd421c39458b5b31e11cde5aa66829 done
#18 exporting attestation manifest sha256:747401066b4d051e9f8fb8ca297266cda9e2e12ad125c8397c20ed063971c397 done
#18 exporting manifest list sha256:c8e7a172b325d22f7e987d88cd0b6279c0478d9432457ce0c5952b4778788901 done
#18 naming to docker.io/library/aa-f00-reg-f00-reg-f2nu5m-73978-broker:latest done
#18 unpacking to docker.io/library/aa-f00-reg-f00-reg-f2nu5m-73978-broker:latest 0.1s done
#18 DONE 0.2s

#19 resolving provenance for metadata file
#19 DONE 0.0s
 Image aa-f00-reg-f00-reg-f2nu5m-73978-broker Built 
 Network aa-f00-reg-f00-reg-f2nu5m-73978_agentwrit-net Creating 
 Volume aa-f00-reg-f00-reg-f2nu5m-73978_broker-data Creating 
 Volume aa-f00-reg-f00-reg-f2nu5m-73978_broker-data Created 
 Network aa-f00-reg-f00-reg-f2nu5m-73978_agentwrit-net Created 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Creating 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Created 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Starting 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Started 
  [42] PASS: Container broker healthy
--- existing smoke: scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/ee01840d64741297)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/ee01840d64741297)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [43] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T22:02:45Z

── Setup: Admin auth + Agent registration ──
  Admin token: eyJhbGciOi... (cut to 10 characters in the public copy)
  Launch token: c4ac00375e... (cut to 10 characters in the public copy)
  Nonce: b5cea517dd5180621ac7...
  Agent token:  eyJhbGciOi... (cut to 10 characters in the public copy)
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/f46aed087e4211cd

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/2d9d8f10c70af674
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/2d9d8f10c70af674","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"de11baa889ba724f"}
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
  Renew response: {"access_token":"eyJhbGciOi…(cut to 10 characters in the public copy)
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
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Stopping 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Stopped 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Removing 
 Container aa-f00-reg-f00-reg-f2nu5m-73978-broker-1 Removed 
 Volume aa-f00-reg-f00-reg-f2nu5m-73978_broker-data Removing 
 Network aa-f00-reg-f00-reg-f2nu5m-73978_agentwrit-net Removing 
 Volume aa-f00-reg-f00-reg-f2nu5m-73978_broker-data Removed 
 Network aa-f00-reg-f00-reg-f2nu5m-73978_agentwrit-net Removed 

F00 REGRESSION: PASS (both)
  PASS f00
  SKIP fix1 (no regression.sh runner)
  SKIP go-1-26-11 (no regression.sh runner)
  SKIP ledger-guard (no regression.sh runner)
  SKIP ossf-scorecard-tier1 (no regression.sh runner)
  SKIP p0-1-cancelled-token (no regression.sh runner)
  SKIP p0-3-session-end (no regression.sh runner)
  SKIP p0-4-admin-app-renewal (no regression.sh runner)
  SKIP p0-6-only-agents-delegate (no regression.sh runner)
  SKIP p0-7-delegated-token-lifetime (no regression.sh runner)
  SKIP p3-2-launch-token-limits (no regression.sh runner)
  SKIP pre-push-guard (no regression.sh runner)
  RUN  remove-admin-launch-tokens (tests/remove-admin-launch-tokens//regression.sh)
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:18082   run id: rlreg1797458568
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
[command exit status: 0]
```

### Core-contract smoke: scripts/smoke/core-contract.sh (against our bare broker on 18082)

```
$ bash scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18082
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/bf3d1dc90587ae82)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/bf3d1dc90587ae82)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[command exit status: 0]
```

### Cleanup

```
$ p02_vps_stop
bare broker stopped
[command exit status: 0]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" --max-time 3 "$BROKER_URL/v1/health"
HTTP 000
[command exit status: 7]
$ docker images --format '{{.Repository}}:{{.Tag}}' | sort > "$P02_WORK/images-after.txt"
[command exit status: 0]
$ diff "$P02_WORK/images-before.txt" "$P02_WORK/images-after.txt"
5a6
> aa-f00-reg-f00-reg-f2nu5m-73978-broker:latest
[command exit status: 1]
$ docker ps -a --format "{{.Names}}" | sort
(8 containers, none of them this run's or a test runner's; names in the private record)
[command exit status: 0]
$ docker volume ls --format "{{.Name}}" | sort
(5 volumes, none of them this run's or a test runner's; names in the private record)
[command exit status: 0]
```

Removing the image the f00 runner built during this run (new in the diff above; tests/f00/regression.sh does not remove its image):
```
$ docker image rm aa-f00-reg-f00-reg-f2nu5m-73978-broker:latest
Untagged: aa-f00-reg-f00-reg-f2nu5m-73978-broker:latest
Deleted: sha256:c8e7a172b325d22f7e987d88cd0b6279c0478d9432457ce0c5952b4778788901
[command exit status: 0]
$ docker images --format ... | sort | diff images-before -
[command exit status: 0]
```

## Verdict (run 2 on dd5c9e0)

PASS — The regression gate ran 2 runners, both passed (REGRESSION SUMMARY: 2 passed, 0 failed; RESULT: PASSED); the other 15 test folders have no regression.sh and were skipped by the gate.

- tests/f00/regression.sh (local, untracked copy edited for proofs): bare binary and container, 82 numbered checks all PASS, including core-contract smoke and tests/sec-l2b/integration.sh in each mode (9 pass, 1 skip each: HSTS needs TLS), and renew / delegate / release with key proofs. F00 REGRESSION: PASS (both).
- tests/remove-admin-launch-tokens/regression.sh, against our fresh bare broker on 18082: 32 passed, 0 failed.

Core-contract smoke against our fresh bare broker of dd5c9e0: all 10 steps PASS, L2.5 SMOKE: PASS.

Cleanup: our bare broker stopped (HTTP 000); the f00 runner removed its own containers, volume and network; the image it built (aa-f00-reg-f00-reg-f2nu5m-73978-broker) was removed by name; the image list is back to the list before the run; containers and volumes unchanged.

Notes: (1) tests/sec-l2b/integration.sh prints the first about 200 characters of a renewed agent token (header and part of the claims, no signature) at step R3. That is not a full token and its broker no longer exists, but the script prints more of a token than the P0-2 program would; a candidate fix for that script. (2) The f00 runner leaves its built image behind each run (earlier runs left 8 aa-f00-reg-* images that are not ours and were left alone).

Scrub: the tester's local scratch folder path in the edsign build line above was replaced with `$SCRATCH` after the run (rule: no local paths in evidence). Final scan of all 27 evidence files: full signed tokens 0; every admin secret and app client secret generated by this tester: 0 files; local scratch path: 0 files after this scrub.

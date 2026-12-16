# NEW-BP-A8 launch-token reuse audit — Regression (devflow step 10)

| | |
|---|---|
| **Who** | Security reviewer / release gate, running the project's own regression and smoke scripts. |
| **What** | After the NEW-BP-A8 change (a second attempt to use a launch token is now recorded as a security event, with a limit on how many such entries one token can produce, and a counter of every reuse attempt), re-run every older test suite that has a runner and the core smoke test against freshly started brokers. |
| **Why** | If an older suite breaks, the change may have damaged something that used to work: agents unable to join, revocation not working, the audit trail or error messages behaving differently. That must be known before merging. |
| **How to run** | From the repo root on branch `fix/bp-a8-launch-token-reuse-audit`: build `bin/broker`, `bin/awrit` and `bin/edsign`. Start a fresh broker (empty database, new signing key, new secret from `openssl rand -base64 32`). Run `./scripts/gates.sh regression` with `BROKER_URL` and `AA_ADMIN_SECRET` pointing at it. Then start another fresh broker and run `scripts/smoke/core-contract.sh`. |
| **Expected** | Every runner passes, and the smoke test prints `L2.5 SMOKE: PASS`. |

- **Date:** 2026-12-16
- **Commit:** `c897d4f` (branch `fix/bp-a8-launch-token-reuse-audit`; develop `951e161` + 3 commits). Tracked tree clean at the start.
- **Mode:** our brokers ran as the bare compiled binary (VPS mode). `tests/f00/regression.sh` also runs its own Container-mode pass, in its own compose project, which it creates and removes itself.
- **Ports:** 18080 (f00's own brokers), 18091 (regression), 18092 (smoke). Each broker had a fresh data folder and a fresh secret that was never printed.
- **Docker state:** recorded before and after the run (start and end of the log), and identical. No broker container existed beforehand. Nothing that already existed was stopped, reused or wiped.
- **Harness:** run outside the agent sandbox. The sandbox blocks the Go build cache and the smoke script's fixed `/tmp` write (see the P3-2 regression evidence).

## Verdict

| Check | Result |
|---|---|
| `./scripts/gates.sh regression` | **PASSED: 2 runners ran, 2 passed, 0 failed** (`REGRESSION SUMMARY: 2 passed, 0 failed`) |
| `tests/f00/regression.sh` | PASS in VPS and Container mode: 82 checks, which include the core smoke and SEC-L2b in each mode. `tests/f00/` is **untracked** on this branch; it ran because it is present in the working folder. |
| `tests/remove-admin-launch-tokens/regression.sh` | PASS: 32 passed, 0 failed |
| The other 13 `tests/*` folders | SKIP: no `regression.sh` runner (bp-a8-launch-token-reuse-audit, fix1, go-1-26-11, ledger-guard, ossf-scorecard-tier1, p0-1, p0-4, p0-6, p0-7, p3-2-launch-token-limits, pre-push-guard, sec-l2b, security-bumps). p3-2 having no runner is expected. |
| `scripts/smoke/core-contract.sh` | **PASS** (10/10) on its own fresh broker |

No failures. No regression found.

Note: an untracked `tests/bp-a8-launch-token-reuse-audit/` folder (stories, `env.sh`, evidence) appeared in the working folder while this run was going. It has no runner and did not affect the result. It is not tracked in the public repo, which matches the rule that security-fix tests stay private until the fix is ready to merge.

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
fix/bp-a8-launch-token-reuse-audit
c897d4f feat(obs): count every launch token reuse attempt (NEW-BP-A8)
===== build (compiled binaries) =====
built bin/broker
built bin/awrit
built bin/edsign
built edsign helper (tmp)

===== PHASE 1: ./scripts/gates.sh regression =====
[harness] fresh broker 'regression' healthy on port 18091 (pid <pid>, new DB, new key, new secret)

=== Skipping task/full gates in regression mode ===
(CI gates run on every push; regression mode only runs test suites)

=== REGRESSION: Running all previous phase tests ===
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
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/ca951e721cfbfb03)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/ca951e721cfbfb03)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [2] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T13:24:30Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/8f6be12402de39fe

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/68c275342163e532
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/68c275342163e532","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"692d16128a445e19"}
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
 Image aa-f00-reg-f00-reg-a5w3yz-18812-broker Building 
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
#4 DONE 0.8s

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
#9 transferring context: 40.53MB 0.3s done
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
#14 DONE 4.7s

#15 [broker 2/4] RUN apk --no-cache upgrade && apk --no-cache add ca-certificates sqlite curl
#15 CACHED

#16 [broker 3/4] WORKDIR /root/
#16 CACHED

#17 [broker 4/4] COPY --from=builder /app/broker .
#17 CACHED

#18 exporting to image
#18 exporting layers done
#18 exporting manifest sha256:faa824914cd4740fc7cdcae562dec74c6d0250695cd6cd315a5e68ec7ad76403 done
#18 exporting config sha256:8efd2bb46edb0ccf26621d9d45ff77d81c02cd9409e571e52acdd717fb4d0931 done
#18 exporting attestation manifest sha256:989d2004bc38f80f9506b64dbc3c9209df3f5afda6aed903ea4f3704ff07f1d1 done
#18 exporting manifest list sha256:548dcfed02cd8a106583f5757b8f7c1428cc39788d8933eb80b84beb68f21368 done
#18 naming to docker.io/library/aa-f00-reg-f00-reg-a5w3yz-18812-broker:latest done
#18 unpacking to docker.io/library/aa-f00-reg-f00-reg-a5w3yz-18812-broker:latest done
#18 DONE 0.0s

#19 resolving provenance for metadata file
#19 DONE 0.0s
 Image aa-f00-reg-f00-reg-a5w3yz-18812-broker Built 
 Network aa-f00-reg-f00-reg-a5w3yz-18812_agentwrit-net Creating 
 Volume aa-f00-reg-f00-reg-a5w3yz-18812_broker-data Creating 
 Volume aa-f00-reg-f00-reg-a5w3yz-18812_broker-data Created 
 Network aa-f00-reg-f00-reg-a5w3yz-18812_agentwrit-net Created 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Creating 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Created 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Starting 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Started 
  [42] PASS: Container broker healthy
--- existing smoke: scripts/smoke/core-contract.sh
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/45dea7be3b815678)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/45dea7be3b815678)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
  [43] PASS: scripts/smoke/core-contract.sh
--- existing security script: tests/sec-l2b/integration.sh

═══════════════════════════════════════════════════════════════
  SEC-L2b Acceptance + Regression Tests (agentwrit-core)
═══════════════════════════════════════════════════════════════
  Broker: http://127.0.0.1:18080
  Date:   2026-12-16T13:24:40Z

── Setup: Admin auth + Agent registration ──
  Admin token: <jwt-redacted>
  Launch token: <redacted>
  Nonce: <redacted>
  Agent token:  <jwt-redacted>
  Agent ID:     spiffe://agentwrit.local/agent/l2b-orch/l2b-task/9de44a1ebf87c03a

═══════════════════════════════════════════════════════════════
  B5 (SEC-L2b) Acceptance Stories
═══════════════════════════════════════════════════════════════

── S1: Validate generic error on invalid token (H3) ──
  Response: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S1: Generic error message returned

── S2: Validate generic error on revoked token (H3) ──
  Revoking agent: spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/41ab18b2d49ce36f
  Revoke response: {"revoked":true,"level":"agent","target":"spiffe://agentwrit.local/agent/l2b-rev-orch/l2b-rev-task/41ab18b2d49ce36f","count":1}
  Validate revoked: {"valid":false,"error":"token is invalid or expired"}
  ✅ PASS: S2: Revoked token returns generic error

── S3: Renew rejects tampered token without leaking details (H4) ──
  HTTP status: 401
  Body: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"a2a9f7fda0dcc49f"}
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
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Stopping 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Stopped 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Removing 
 Container aa-f00-reg-f00-reg-a5w3yz-18812-broker-1 Removed 
 Volume aa-f00-reg-f00-reg-a5w3yz-18812_broker-data Removing 
 Network aa-f00-reg-f00-reg-a5w3yz-18812_agentwrit-net Removing 
 Volume aa-f00-reg-f00-reg-a5w3yz-18812_broker-data Removed 
 Network aa-f00-reg-f00-reg-a5w3yz-18812_agentwrit-net Removed 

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
  SKIP p3-2-launch-token-limits (no regression.sh runner)
  SKIP pre-push-guard (no regression.sh runner)
  RUN  remove-admin-launch-tokens (tests/remove-admin-launch-tokens//regression.sh)
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:18091   run id: rlreg1797427483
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

===== PHASE 2: scripts/smoke/core-contract.sh =====
[harness] fresh broker 'smoke' healthy on port 18092 (pid <pid>, new DB, new key, new secret)
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:18092
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/d48cb02326161b90)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/d48cb02326161b90)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[harness] core-contract.sh exit code: 0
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

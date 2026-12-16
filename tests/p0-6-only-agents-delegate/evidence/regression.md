# P0-6 — Regression: the core contract, error handling, the P0-4 gap, and P0-4's renewal

**Who:** The developer, checking that the fix broke nothing outside delegation and permissions, and that it closed the gap P0-4 left open.

**What:** Four checks against the compiled broker from this branch. (1) The core-contract smoke test: operator sign-in, an invitation, an agent registering with a fresh key, its token checked, cancelled and checked again, and an out-of-limit registration refused. (2) The `sec-l2b` checks: generic error messages, security headers, body size limit, agent renewal. (3) The steps of `tests/p0-4-admin-app-renewal/evidence/known-gap-delegation.md`: an operator token tries to hand `admin:audit:*` to an agent — before P0-6 this worked and the result renewed forever. (4) P0-4's main story: operator and app tokens refused at renewal; an agent built on the Python package still renews.

**Why:** A change to who may delegate and which permissions may exist touches every token path. If the everyday path breaks, or P0-4's renewal rules regress, the broker is not safe to ship whatever P0-6 proves.

**How to run:** With this branch's broker running, source the P0-6 environment file and run each check.

**Expected:** Core contract all PASS; `sec-l2b` all PASS (the TLS check is skipped without a certificate); the P0-4 gap's delegation step is refused with 403 "only agents can delegate"; operator and app tokens still get 403 "only agent tokens can be renewed" and the SDK agent still renews.

## Test Output

### Container mode: core contract, sec-l2b, the P0-4 gap, P0-4 renewal
```
$ env GOTOOLCHAIN=go1.26.12 scripts/smoke/core-contract.sh | tail -12; env GOTOOLCHAIN=go1.26.12 tests/sec-l2b/integration.sh 2>&1 | grep -E "PASS:|FAIL:|SKIP:"; echo "--- P0-4 known gap: operator token delegates admin:audit:* to an agent"; p6_admin_token gapop; p6_delegate gapop a1 gapdel "[\"admin:audit:*\"]" | grep -E "HTTP|detail|token in"; echo "--- P0-4 S1: operator and app tokens at the renew door"; p6_call POST /v1/token/renew gapop | grep -E "HTTP|detail"; p6_app_token p06 rapp; p6_call POST /v1/token/renew rapp | grep -E "HTTP|detail"; echo "--- P0-4 S8: an SDK agent renews"; cat > "$P6_WORK/sdk_renew.py" <<PY
import json, os
from agentwrit import AgentWritApp
c = json.load(open(os.path.join(os.environ["P6_WORK"], "apps", "p06.json")))
a = AgentWritApp(os.environ["BROKER_URL"], c["client_id"], c["client_secret"]).create_agent(orch_id="p06-orch", task_id="p06-reg", requested_scope=["read:data:*"])
old = a.access_token; a.renew(); print("renewed: yes; token changed:", a.access_token != old)
PY
"$P6_WORK/venv/bin/python" "$P6_WORK/sdk_renew.py"
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/326bb21f65195a4d)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/326bb21f65195a4d)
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
  PASS: 9
  FAIL: 0
  SKIP: 1
--- P0-4 known gap: operator token delegates admin:audit:* to an agent
POST /v1/admin/auth -> HTTP 200 (operator token saved as gapop, expires_in=300)
POST /v1/delegate -> HTTP 403
  "detail": "only agents can delegate",
token in the answer: no
--- P0-4 S1: operator and app tokens at the renew door
POST /v1/token/renew -> HTTP 403
  "detail": "only agent tokens can be renewed",
POST /v1/app/auth -> HTTP 200 (app token saved as rapp, expires_in=1800)
POST /v1/token/renew -> HTTP 403
  "detail": "only agent tokens can be renewed",
--- P0-4 S8: an SDK agent renews
renewed: yes; token changed: True
[command exit status: 0]
```

## Verdict (container mode)

PASS — core contract 10 of 10; sec-l2b 9 pass, 0 fail, 1 skipped (no TLS certificate); the P0-4 known gap is closed (the operator token's delegation of admin:audit:* refused, 403 'only agents can delegate', no token); P0-4's renewal rules hold (operator and app tokens 403 'only agent tokens can be renewed'; an SDK agent still renews).

### Bare-binary mode: core contract, sec-l2b, the P0-4 gap, P0-4 renewal
```
$ env GOTOOLCHAIN=go1.26.12 scripts/smoke/core-contract.sh | tail -2; env GOTOOLCHAIN=go1.26.12 tests/sec-l2b/integration.sh 2>&1 | grep -E "^  (PASS|FAIL|SKIP):"; echo "--- P0-4 known gap:"; p6_admin_token gapop; p6_delegate gapop a1 gapdel "[\"admin:audit:*\"]" | grep -E "HTTP|detail|token in"; echo "--- P0-4 S1:"; p6_call POST /v1/token/renew gapop | grep -E "HTTP|detail"; p6_app_token p06 rapp; p6_call POST /v1/token/renew rapp | grep -E "HTTP|detail"; echo "--- P0-4 S8:"; "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_renew.py"

L2.5 SMOKE: PASS
  PASS: 9
  FAIL: 0
  SKIP: 1
--- P0-4 known gap:
POST /v1/admin/auth -> HTTP 200 (operator token saved as gapop, expires_in=300)
POST /v1/delegate -> HTTP 403
  "detail": "only agents can delegate",
token in the answer: no
--- P0-4 S1:
POST /v1/token/renew -> HTTP 403
  "detail": "only agent tokens can be renewed",
POST /v1/app/auth -> HTTP 200 (app token saved as rapp, expires_in=1800)
POST /v1/token/renew -> HTTP 403
  "detail": "only agent tokens can be renewed",
--- P0-4 S8:
renewed: yes; token changed: True
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — core contract PASS; sec-l2b 9 pass, 0 fail, 1 skipped (no TLS certificate); the P0-4 known gap is closed (403 'only agents can delegate', no token); P0-4's renewal rules hold (operator and app tokens 403; SDK agent renews). ./scripts/gates.sh regression still finds no tracked runners on develop (unchanged since P0-4; not a pass, the runs above carry the regression proof).

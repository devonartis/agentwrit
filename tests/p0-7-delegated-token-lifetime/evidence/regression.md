# P0-7 regression — what worked before still works [REGRESSION]

**Who:** The developer and the security reviewer.

**What:** After the change to handed-on tokens, re-run the broker's basic contract check, the earlier security-hardening checks, the earlier fixes' key stories (P0-4: only agents renew; P0-6: only agents delegate), and one new check: cancelling a whole chain still reaches a handed-on token whose life was shortened.

**Why:** A fix that breaks sign-in, cancelling, or an earlier security fix would trade one hole for another, and customers on the container would get it the moment it ships.

**How to run:** Source the P0-7 environment file, start the broker (bare binary here; the container run of S1–S10 above already exercised the same build), then run each check below in order. Output goes straight into this file.

**Expected:** Every check reports success; the cancelled handed-on token is refused.

## Test Output

### Bare binary: core contract smoke test
```
$ env GOTOOLCHAIN=go1.26.12 ./scripts/smoke/core-contract.sh 2>&1 | grep -v -i "token=\|secret" | tail -25
=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:8080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/22ae2d411f09b684)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/22ae2d411f09b684)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[command exit status: 0]
```

### Bare binary: sec-l2b error handling and headers
```
$ env GOTOOLCHAIN=go1.26.12 ./tests/sec-l2b/integration.sh 2>&1 | grep -E "PASS|FAIL|SKIP|RESULT|Total|Summary" | grep -v -i "secret\|token=" | tail -40
  ✅ PASS: S1: Generic error message returned
  ✅ PASS: S2: Revoked token returns generic error
  ✅ PASS: S3: Tampered token rejected with generic error
  ✅ PASS: S4: Security headers present on all endpoints
  ⏭  SKIP: S5: Requires TLS cert — not available in Docker test mode
  ✅ PASS: S6: Oversized body returns 413
  ✅ PASS: R2: Agent registration works
  ✅ PASS: R3: Token renewal works
  ✅ PASS: R4: Revoked token correctly rejected
  PASS: 9
  FAIL: 0
  SKIP: 1
  ✅ ALL TESTS PASSED
[command exit status: 0]
```

### Bare binary: cancelling the chain reaches a shortened handed-on token
```
$ p7_agent p07 r1 60; p7_agent p07 r2 300; p7_delegate r1 r2 rd "[\"read:data:*\"]" 86400; p7_life rd; p7_valid rd; echo "--- operator cancels the chain started by r1:"; ./bin/awrit revoke --level chain --target "$(p7_agent_id r1)"; p7_valid rd; echo "--- r2 uses the handed-on token on renew (the revoked check answers first):"; p7_call POST /v1/token/renew rd
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent r1, expires_in 60)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent r2, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-r1/0d3bc74fd74d60a9",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:38:46.73565Z",
      "signature": "faca002dfcfbe94d69f6f577daaeaed3761e2ad299c99c54f15a79259b3b12db110e8a3b5a2018a438d87b65cc3e9820f834c04495cd02c9eb91cdeb1fecaa0f"
    }
  ]
}

token in the answer: YES (saved as rd)
spiffe://agentwrit.local/agent/p07-orch/p07-task-r2/d5fcab305556a978
  lifetime (exp - iat): 60 s | ends at: 1797403186 | left now: 60 s | chain length: 1
rd: valid=true
--- operator cancels the chain started by r1:
REVOKED  LEVEL  TARGET                                                                COUNT
true     chain  spiffe://agentwrit.local/agent/p07-orch/p07-task-r1/0d3bc74fd74d60a9  1
rd: valid=false
--- r2 uses the handed-on token on renew (the revoked check answers first):
POST /v1/token/renew -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/token/renew",
  "error_code": "unauthorized",
  "request_id": "c6d32a133d3b282b"
}
[command exit status: 0]
```

### Bare binary: P0-4 S1 — operator and app tokens are still refused at renewal
```
$ curl -s --max-time 30 -o "$P7_WORK/last.body" -X POST "$BROKER_URL/v1/admin/auth" -H "Content-Type: application/json" -d "$(jq -nc --arg s "$AA_ADMIN_SECRET" "{secret:\$s}")"; jq -r ".access_token // empty" "$P7_WORK/last.body" > "$P7_WORK/tokens/op1.token"; echo "operator signed in: $( [ -s "$P7_WORK/tokens/op1.token" ] && echo yes || echo no)"; p7_renew op1; p7_renew p07-app
operator signed in: yes
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "30ea5018b3269c48"
}

new token in the answer: no
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "24a7dc2fafc09588"
}

new token in the answer: no
[command exit status: 0]
```

### Bare binary: P0-4 S8 — a Python SDK agent still renews; a separate service accepts the new token
```
$ cat "$P7_WORK/sdk_renew.py"; echo "--- run:"; "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_renew.py"; echo "--- service checks the new token:"; P7_TOKEN_FILE="$P7_WORK/tokens/r8new.token" "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_service.py"; echo "--- service checks the old token:"; P7_TOKEN_FILE="$P7_WORK/tokens/r8old.token" "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_service.py"
import json
import os

from agentwrit import AgentWritApp

work = os.environ["P7_WORK"]
creds = json.load(open(os.path.join(work, "apps", "p07.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
agent = app.create_agent(orch_id="p07-orch", task_id="p07-reg-s8", requested_scope=["read:data:*"])
print("agent created:", agent.agent_id)
old = agent.access_token
open(os.path.join(work, "tokens", "r8old.token"), "w").write(old)
agent.renew()
open(os.path.join(work, "tokens", "r8new.token"), "w").write(agent.access_token)
print("renewed: yes")
print("token changed:", agent.access_token != old)
print("new token lifetime:", agent.expires_in, "seconds")
--- run:
agent created: spiffe://agentwrit.local/agent/p07-orch/p07-reg-s8/c15875170981c032
renewed: yes
token changed: True
new token lifetime: 300 seconds
--- service checks the new token:
service decision: valid = True
--- service checks the old token:
service decision: valid = False
[command exit status: 0]
```

### Bare binary: P0-6 S1 — an app still cannot hand its own power to an agent
```
$ p7_agent p07 g1 300; p7_delegate p07-app g1 esc1 "[\"app:launch-tokens:*\"]"
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent g1, expires_in 300)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "e393135febef8f44"
}

token in the answer: no
[command exit status: 0]
```

### Bare binary: P0-6 S9 — an agent still hands a narrower permission to another agent
```
$ p7_agent p07 g2 300; p7_delegate g1 g2 g9 "[\"read:data:report-7\"]"; jq -r -R "split(\".\")[1] | gsub(\"-\";\"+\") | gsub(\"_\";\"/\") | @base64d | fromjson | {sub, scope}" < "$P7_WORK/tokens/g9.token"; echo "g2 id: $(p7_agent_id g2)"; p7_valid g9
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent g2, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-g1/f4bc92e03796dafd",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:39:18.120045Z",
      "signature": "0309f3d8a3dd86512da91fc39ec1c6ac94ff488a30496c8233b3229e3a44a84d16a5e361eb372f5c5bdb547e695634e49f005e86eaec656601e1050b438cc800"
    }
  ]
}

token in the answer: YES (saved as g9)
{
  "sub": "spiffe://agentwrit.local/agent/p07-orch/p07-task-g2/bbe9741b0dbf570c",
  "scope": [
    "read:data:report-7"
  ]
}
g2 id: spiffe://agentwrit.local/agent/p07-orch/p07-task-g2/bbe9741b0dbf570c
g9: valid=true
[command exit status: 0]
```

## Verdict (regression, bare binary)

PASS — core contract 10/10; sec-l2b 9 pass, 0 fail, 1 skip (TLS, as always); cancelling a chain made the shortened handed-on token invalid (renew then answered 401, the broker's generic answer for a revoked token); P0-4 S1: operator and app tokens still refused at renewal; P0-4 S8: a Python SDK agent still renews and a separate service accepts the new token and refuses the old; P0-6 S1: an app still cannot hand its power to an agent; P0-6 S9: an agent still hands a narrower permission to another agent. Container mode was covered by S1–S10 on the same build; the regression checks were run once, in bare-binary mode.

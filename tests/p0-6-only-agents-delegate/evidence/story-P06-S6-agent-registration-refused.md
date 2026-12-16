# P06-S6 — An agent cannot register with a reserved permission [ACCEPTANCE]

**Who:** The security reviewer, playing an agent that tries to give itself operator power when it registers.

**What:** The app creates an invitation (launch token) for "read data". One agent uses it but asks for `admin:revoke:*` (the power to cancel tokens). Then a second agent uses the **same** invitation for "read data".

**Why:** If registration handed out an operator permission, an agent would hold operator power. If a refused attempt used up the invitation, an attacker could burn every invitation an app creates and stop the app's real agents from starting.

**How to run:** Source the environment file. The app signs in and asks for a launch token for `read:data:*`. Register one agent with it asking for `admin:revoke:*`, then another asking for `read:data:*`, and show what the second agent's token holds.

**Expected:** Launch token `HTTP 201`. The first agent is refused with `HTTP 403` and gets no token. The second agent registers (`HTTP 200`) with scope `["read:data:*"]`.
(From the spec: this refusal already happened before the fix, because the invitation itself did not allow `admin:revoke:*`. It is kept as a guard; the new rule matters when an invitation is wrong.)

## Test Output

### Container mode: one launch token; a reserved request, then an allowed one
```
$ p6_app_token p06 app6; p6_launch app6 lt6 "[\"read:data:*\"]" | head -1; p6_register lt6 bad6 "[\"admin:revoke:*\"]"; echo "bad6 token saved: $(test -s "$P6_WORK/tokens/bad6.token" && echo YES || echo no)"; p6_register lt6 good6 "[\"read:data:*\"]" | head -1; p6_claims good6
POST /v1/app/auth -> HTTP 200 (app token saved as app6, expires_in=1800)
POST /v1/app/launch-tokens -> HTTP 201
cat: $P6_WORK/lt/lt6.lt: No such file or directory
POST /v1/register -> HTTP 400 (agent bad6)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "missing required field",
  "instance": "/v1/register",
  "error_code": "invalid_request",
  "request_id": "d004f7b62111fb2a"
}

bad6 token saved: no
cat: $P6_WORK/lt/lt6.lt: No such file or directory
POST /v1/register -> HTTP 400 (agent good6)
[command exit status: 0]
```

## Note on the first attempt (container mode)

NOT A VERDICT — test command error, not a broker result. The command above added '| head -1' after the launch-token step (the story's steps do not), which stopped the helper before it saved the launch token; both registrations then went out with no launch token and the broker rightly answered HTTP 400 'missing required field'. Re-run below exactly as the story is written.

### Container mode, re-run as written: one launch token; a reserved request, then an allowed one
```
$ p6_app_token p06 app6; p6_launch app6 lt6 "[\"read:data:*\"]"; p6_register lt6 bad6 "[\"admin:revoke:*\"]"; echo "bad6 token saved: $(test -s "$P6_WORK/tokens/bad6.token" && echo YES || echo no)"; p6_register lt6 good6 "[\"read:data:*\"]"; p6_claims good6
POST /v1/app/auth -> HTTP 200 (app token saved as app6, expires_in=1800)
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T05:50:54Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 900
  }
}

POST /v1/register -> HTTP 403 (agent bad6)
{
  "type": "urn:agentwrit:error:scope_violation",
  "title": "Forbidden",
  "status": 403,
  "detail": "requested scope exceeds allowed scope",
  "instance": "/v1/register",
  "error_code": "scope_violation",
  "request_id": "0640f91b53b5ac7d"
}

bad6 token saved: no
POST /v1/register -> HTTP 200 (agent good6)
{
  "agent_id": "spiffe://agentwrit.local/agent/p06-orch/p06-task-good6/b9b4e111306c0d64",
  "access_token": "<redacted>",
  "expires_in": 900
}

owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-good6/b9b4e111306c0d64
scope: ["read:data:*"]
lifetime (exp - iat): 900 seconds
[command exit status: 0]
```

## Verdict (container mode)

PASS — the launch token for read:data:* was issued (HTTP 201). The agent asking for admin:revoke:* was refused with HTTP 403 scope_violation and got no token; the detail is 'requested scope exceeds allowed scope' because, as the spec notes, this launch token never allowed admin:revoke:* (the subset check answers first). The same launch token then registered good6 (HTTP 200) with scope [read:data:*], so the refused attempt did not use it up. The new reserved-permission refusal itself (a launch token that does allow admin:revoke:*) is proven by the unit test TestRegister_ReservedScope, since after P0-6 no such launch token can be created live.

### Bare-binary mode: one launch token; a reserved request, then an allowed one
```
$ p6_app_token p06 app6; p6_launch app6 lt6 "[\"read:data:*\"]" | grep -E "HTTP"; rm -f "$P6_WORK/tokens/bad6.token"; p6_register lt6 bad6 "[\"admin:revoke:*\"]" | grep -E "HTTP|detail"; echo "bad6 token saved: $(test -s "$P6_WORK/tokens/bad6.token" && echo YES || echo no)"; p6_register lt6 good6 "[\"read:data:*\"]" | grep -E "HTTP"; p6_claims good6
POST /v1/app/auth -> HTTP 200 (app token saved as app6, expires_in=1800)
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 403 (agent bad6)
  "detail": "requested scope exceeds allowed scope",
bad6 token saved: no
POST /v1/register -> HTTP 200 (agent good6)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-good6/a24a123e161c31fb
scope: ["read:data:*"]
lifetime (exp - iat): 900 seconds
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — launch token for read:data:* issued (HTTP 201); the agent asking for admin:revoke:* refused with HTTP 403 and no token (subset check answers first, as the spec notes); the same launch token then registered good6 (HTTP 200) with [read:data:*], so it was not used up.

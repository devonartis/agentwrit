# P04-S2 — A refused renewal does not cancel the real owner's token [ACCEPTANCE]

**Who:** The security reviewer, checking that the refusal does not hurt the legitimate holder.

**What:** Right after story S1, the same operator token is used to read the audit trail, and the same app token is used for its everyday job, creating an invitation (launch token) for an agent. We also ask the broker whether the app token is still valid.

**Why:** If a refused renewal cancelled the token, anyone who got hold of a copy could lock the operator or an app out of the system just by knocking on the renew door. The fix would have turned a security hole into a denial-of-service.

**How to run:** Source the environment file. Use the operator token from S1 on the audit route. Use the app token from S1 to create a launch token. Ask the broker whether the app token is valid.

**Expected:** Audit route `HTTP 200`, launch token `HTTP 201`, and `app1: valid=true`.

## Test Output

### Bare-binary mode: the refused tokens still do their own jobs
```
$ p4_audit_route op1; p4_launch app1; p4_valid app1
GET /v1/audit/events with op1 -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T04:56:14Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

app1: valid=true
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — after their renewals were refused in S1, the operator token still opened the audit trail (HTTP 200) and the app token still created a launch token (HTTP 201) and was reported valid. The refusal cancelled nothing.

### Container mode: the refused tokens still do their own jobs
```
$ p4_audit_route op1; p4_launch app1; p4_valid app1
GET /v1/audit/events with op1 -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T05:04:43Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

app1: valid=true
[command exit status: 0]
```

## Verdict (container mode)

PASS — after the refusals, the operator token still opened the audit trail (HTTP 200), the app token still created a launch token (HTTP 201) and was reported valid.

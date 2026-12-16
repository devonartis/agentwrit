# P06-S2 — Only an agent may delegate [ACCEPTANCE]

**Who:** The security reviewer, holding a copied operator token and a copied app token.

**What:** Delegation lets an agent hand part of its work to a helper agent. It was never meant for the operator or for apps. On 15 December we proved that a stolen operator token could hand operator permissions to an agent through this door, and that agent's token could then be renewed forever. Here the reviewer tries it with both kinds of token: the operator hands "read the audit trail" (`admin:audit:*`) to agent `a1`, and the app hands `app:agents:*` to `a1`.

**Why:** If an operator or app token can delegate, a thief turns a short-lived stolen token into an agent token carrying the same power, and every other protection is bypassed.

**How to run:** Source the environment file. Get a live operator token and ask the delegate door to hand `admin:audit:*` to `a1`. Sign in as the app and ask the delegate door to hand `app:agents:*` to `a1`.

**Expected:** Both are refused with `HTTP 403`, type `forbidden`, the message "only agents can delegate", and no token comes back.

## Test Output

### Container mode: operator token, then app token, at the delegate door
```
$ p6_admin_token op1; p6_delegate op1 a1 d-op "[\"admin:audit:*\"]"; p6_app_token p06 app2; p6_delegate app2 a1 d-app "[\"app:agents:*\"]"
POST /v1/admin/auth -> HTTP 200 (operator token saved as op1, expires_in=300)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "98ced969bfcee60c"
}

token in the answer: no
POST /v1/app/auth -> HTTP 200 (app token saved as app2, expires_in=1800)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "d05d506054358b8b"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (container mode)

PASS — the operator token (handing admin:audit:*) and the app token (handing app:agents:*) were both refused at the delegate door with HTTP 403 forbidden, 'only agents can delegate', and no token. The 15 Dec path (operator power handed to an agent) is closed.

### Bare-binary mode: operator token, then app token, at the delegate door
```
$ p6_admin_token op1; p6_delegate op1 a1 d-op "[\"admin:audit:*\"]" | grep -E "HTTP|detail|token in"; p6_app_token p06 app2; p6_delegate app2 a1 d-app "[\"app:agents:*\"]" | grep -E "HTTP|detail|token in"
POST /v1/admin/auth -> HTTP 200 (operator token saved as op1, expires_in=300)
POST /v1/delegate -> HTTP 403
  "detail": "only agents can delegate",
token in the answer: no
POST /v1/app/auth -> HTTP 200 (app token saved as app2, expires_in=1800)
POST /v1/delegate -> HTTP 403
  "detail": "only agents can delegate",
token in the answer: no
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the operator token and the app token were both refused at the delegate door with HTTP 403 'only agents can delegate', no token (only the status, detail and token lines of each answer are shown).

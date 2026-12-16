# P04-S1 — Operator and app tokens are refused at renewal [ACCEPTANCE]

**Who:** The security reviewer, playing someone who has copied a live token they should not have, for example from a log file or a network capture.

**What:** The broker has a "renew" door that swaps a live token for a fresh one. It exists so that AI agents on long tasks can keep working. Until this fix it did not check whose token it was swapping. The reviewer takes a live operator token (the most powerful token in the system) and a live app token, and asks the renew door to swap each one.

**Why:** If the door swaps them, a stolen operator token can be renewed every few minutes forever. Whoever holds it can register apps, cancel everyone's tokens and read the full audit trail, and its short lifetime protects nothing.

**How to run:** Source the environment file. Get a live operator token the way the operator tool does, show who owns it, and ask the renew door to renew it. Then have the app sign in, show who owns that token, and ask the renew door to renew it.

**Expected:** The operator token's owner is `admin` and the app token's owner is `app:<app id>`. Both renewals are refused with `HTTP 403`, type `forbidden`, the message "only agent tokens can be renewed", and no new token in the answer.

## Test Output

### Bare-binary mode: operator token, then app token, at the renew door
```
$ p4_admin_token op1; p4_claims op1; p4_renew op1; p4_app_token p04 app1; p4_claims app1; p4_renew app1
POST /v1/admin/auth -> HTTP 200 (operator token saved as op1, expires_in=300)
owner (sub): admin
scope: ["admin:launch-tokens:*","admin:revoke:*","admin:audit:*"]
lifetime (exp - iat): 300 seconds
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "49483d463fe30c6b"
}

new token in the answer: no
POST /v1/app/auth -> HTTP 200 (app token saved as app1, expires_in=1800, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
owner (sub): app:app-p04-app-66b763
scope: ["app:launch-tokens:*","app:agents:*","app:audit:read"]
lifetime (exp - iat): 1800 seconds
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "260583e62f8d3c1d"
}

new token in the answer: no
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the operator token (owner admin) and the app token (owner app:app-p04-app-66b763) were each refused with HTTP 403, type forbidden, detail 'only agent tokens can be renewed', and neither answer carried a new token.

### Container mode: operator token, then app token, at the renew door
```
$ p4_admin_token op1; p4_claims op1; p4_renew op1; p4_app_token p04 app1; p4_claims app1; p4_renew app1
POST /v1/admin/auth -> HTTP 200 (operator token saved as op1, expires_in=300)
owner (sub): admin
scope: ["admin:launch-tokens:*","admin:revoke:*","admin:audit:*"]
lifetime (exp - iat): 300 seconds
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "4eab2c4f3c05e2dd"
}

new token in the answer: no
POST /v1/app/auth -> HTTP 200 (app token saved as app1, expires_in=1800, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
owner (sub): app:app-p04-app-96a9ed
scope: ["app:launch-tokens:*","app:agents:*","app:audit:read"]
lifetime (exp - iat): 1800 seconds
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "1abca51d8f5f4497"
}

new token in the answer: no
[command exit status: 0]
```

## Verdict (container mode)

PASS — in the container, the operator token (owner admin) and the app token (owner app:app-p04-app-96a9ed) were each refused with HTTP 403, type forbidden, 'only agent tokens can be renewed', and no new token.

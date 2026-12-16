# P04-S4 — The development seed operator token is refused too [ACCEPTANCE]

**Who:** The security reviewer.

**What:** For development, the broker can be started with "seed tokens" switched on, and it then prints a ready-made operator token when it starts. That token is created by a different piece of code from a normal operator sign-in. The reviewer takes it and asks the renew door to renew it.

**Why:** If the seed token were treated differently, a development broker that ends up exposed would hand out an operator token that can be kept alive forever: a back door around the fix.

**How to run:** Source the environment file. Restart the broker with seed tokens on, capture the operator token it printed (the token itself is never shown), show who owns it, and ask the renew door to renew it. Then restart the broker with its shipped settings.

**Expected:** Owner `admin`; `HTTP 403`, "only agent tokens can be renewed", no new token.

## Test Output

### Bare-binary mode: broker with seed tokens on; renew the seed operator token
```
$ p4_broker seed; p4_capture_seed; p4_claims seed; p4_renew seed; p4_broker default
broker setting: seed (mode: vps)
broker healthy (HTTP 200)
seed operator token captured (438 characters, not shown)
owner (sub): admin
scope: ["admin:launch-tokens:*","admin:revoke:*","admin:audit:*"]
lifetime (exp - iat): 3600 seconds
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "7047bb75434be1d0"
}

new token in the answer: no
broker setting: default (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the development seed operator token (owner admin, 1-hour lifetime) was refused with HTTP 403 'only agent tokens can be renewed' and no new token. The broker was returned to its shipped settings afterwards.

### Container mode: broker with seed tokens on; renew the seed operator token
```
$ p4_broker seed; p4_capture_seed; p4_claims seed; p4_renew seed; p4_broker default
broker setting: seed (mode: container)
broker healthy (HTTP 200)
seed operator token captured (438 characters, not shown)
owner (sub): admin
scope: ["admin:launch-tokens:*","admin:revoke:*","admin:audit:*"]
lifetime (exp - iat): 3600 seconds
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agent tokens can be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "364421599875f2f6"
}

new token in the answer: no
broker setting: default (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

## Verdict (container mode)

PASS — the container's seed operator token (owner admin, 1-hour lifetime) was refused with HTTP 403 'only agent tokens can be renewed' and no new token; broker returned to shipped settings.

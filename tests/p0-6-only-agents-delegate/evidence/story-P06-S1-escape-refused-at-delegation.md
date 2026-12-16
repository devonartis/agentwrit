# P06-S1 — The escape proven on 11 November is refused at the delegation step [ACCEPTANCE]

**Who:** The security reviewer, replaying the attack from 11 November with a stolen app secret.

**What:** The operator set a limit on what this app may hand to its agents: "read data" only. On 11 November we showed an app could step outside that limit. Its own sign-in token carries the power to create agent invitations (`app:launch-tokens:*`). It handed that power to one of its own agents through the "delegate" door; from there the agent could create invitations with no limit checked, and four requests later the attacker reached the operator's cancel button. Here the reviewer signs in as the app and asks the delegate door to hand that power to the app's agent `a1`.

**Why:** If this still works, anyone who steals one app's secret can climb to operator power: cancel every token in the system, register their own apps, read the whole audit trail. The operator's limit would be decoration.

**How to run:** Source the environment file. Sign in as the app (we emulate what the app does in production by sending the same request), show what its token holds, then ask the delegate door to hand `app:launch-tokens:*` to agent `a1`.

**Expected:** The app's token holds `app:launch-tokens:*`. The delegation is refused with `HTTP 403` ("only agents can delegate") and no token comes back.

## Test Output

### Container mode: the app tries to hand app:launch-tokens:* to its own agent
```
$ p6_app_token p06 app1; p6_claims app1; p6_delegate app1 a1 esc1 "[\"app:launch-tokens:*\"]"
POST /v1/app/auth -> HTTP 200 (app token saved as app1, expires_in=1800)
owner (sub): app:app-p06-app-747bb8
scope: ["app:launch-tokens:*","app:agents:*","app:audit:read"]
lifetime (exp - iat): 1800 seconds
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "7f171de2f492a53e"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (container mode)

PASS — the app's token (owner app:app-p06-app-747bb8) holds app:launch-tokens:*; its attempt to hand that to its own agent a1 was refused with HTTP 403 forbidden, 'only agents can delegate', and no token came back. Step 3 of the 11 Nov escape is closed.

### Bare-binary mode: the app tries to hand app:launch-tokens:* to its own agent
```
$ p6_app_token p06 app1; p6_claims app1; p6_delegate app1 a1 esc1 "[\"app:launch-tokens:*\"]"
POST /v1/app/auth -> HTTP 200 (app token saved as app1, expires_in=1800)
owner (sub): app:app-p06-app-e02f26
scope: ["app:launch-tokens:*","app:agents:*","app:audit:read"]
lifetime (exp - iat): 1800 seconds
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "4aa8c43b14295002"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — same as container mode: the app's attempt to hand app:launch-tokens:* to its agent a1 was refused with HTTP 403 'only agents can delegate', no token.

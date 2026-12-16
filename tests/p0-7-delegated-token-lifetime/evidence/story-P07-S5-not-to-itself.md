# P07-S5 — An agent cannot delegate to itself [ACCEPTANCE]

**Who:** The security reviewer.

**What:** Agent `a5` hands access to itself. Before this fix that gave it a second, separate token: a spare key.

**Why:** A spare key outlives a cancel of the original. An operator who cancels a misbehaving agent's token would leave the copy working.

**How to run:** Source the environment file. The app creates `a5`. `a5` asks the delegate door to hand access to its own agent id.

**Expected:** `HTTP 403`, type `forbidden`, "an agent cannot delegate to itself or back along its chain", and no token.

## Test Output

### Container: a5 tries to hand access to itself
```
$ p7_agent p07 a5 60; p7_delegate a5 a5 d5 "[\"read:data:*\"]" 30
POST /v1/app/launch-tokens -> HTTP 401 (max_ttl 60)
POST /v1/register -> HTTP 400 (agent a5, expires_in ?)
POST /v1/delegate -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "invalid authorization scheme",
  "instance": "/v1/delegate",
  "error_code": "unauthorized",
  "request_id": "e5c414ca3073fb72"
}

token in the answer: no
[command exit status: 0]
```

## Test mistake (container, first attempt)

NOT A RESULT — the setup failed before the story ran: the app's sign-in answered HTTP 429 (too many sign-ins), because the test helper signed the app in again for every agent (nine times in about a minute). The broker's limit is working as designed. The helper now signs the app in once and reuses its token. The story is run again below.

### Container (run again): a5 tries to hand access to itself
```
$ p7_agent p07 a5 60; p7_delegate a5 a5 d5 "[\"read:data:*\"]" 30
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a5, expires_in 60)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "an agent cannot delegate to itself or back along its chain",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "97ae090582a4d786"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (container)

PASS — a5 asking to hand access to itself got HTTP 403, type forbidden, detail "an agent cannot delegate to itself or back along its chain", and no token.

### Bare binary: a5 tries to hand access to itself
```
$ p7_agent p07 a5 60; p7_delegate a5 a5 d5 "[\"read:data:*\"]" 30
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a5, expires_in 60)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "an agent cannot delegate to itself or back along its chain",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "269edc0af84d4ed9"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (bare binary)

PASS — HTTP 403 forbidden, "an agent cannot delegate to itself or back along its chain", no token.

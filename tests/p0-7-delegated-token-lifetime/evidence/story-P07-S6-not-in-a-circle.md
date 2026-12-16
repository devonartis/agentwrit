# P07-S6 — Access cannot be passed in a circle [ACCEPTANCE]

**Who:** The security reviewer.

**What:** `a6` hands access to `b6`; `b6`, with that handed-on token, tries to hand it straight back to `a6`.

**Why:** A → B → A gives `a6` the same spare copy as delegating to itself.

**How to run:** Source the environment file. The app creates `a6` and `b6`. `a6` delegates to `b6`. `b6`'s handed-on token asks to delegate back to `a6`.

**Expected:** The first delegation `HTTP 200`; the second `HTTP 403` with the same wording as S5, and no token.

## Test Output

### Container: a6 to b6, then b6 tries to hand it back to a6
```
$ p7_agent p07 a6 300; p7_agent p07 b6 300; p7_delegate a6 b6 d6 "[\"read:data:*\"]" 60; p7_delegate d6 a6 d6back "[\"read:data:*\"]" 30
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a6, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b6, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a6/69c263002598bd04",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:49.063863419Z",
      "signature": "a0e9c0ed4b5ab5e03ecb5383fcfbb8c168fc9457c29060796f3e05f8dc5ac453172b2cc000d98aab18636335bf9b59bcb74c41e11672816c431e158c5fe3610e"
    }
  ]
}

token in the answer: YES (saved as d6)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "an agent cannot delegate to itself or back along its chain",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "4c7dc7f5acde6d30"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (container)

PASS — a6 handed access to b6 (HTTP 200); b6, holding that token, could not hand it back to a6: HTTP 403 forbidden with the same detail as S5, and no token.

### Bare binary: a6 to b6, then b6 tries to hand it back to a6
```
$ p7_agent p07 a6 300; p7_agent p07 b6 300; p7_delegate a6 b6 d6 "[\"read:data:*\"]" 60; p7_delegate d6 a6 d6back "[\"read:data:*\"]" 30
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a6, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b6, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a6/109352c14f456695",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:32.237878Z",
      "signature": "6c7cbc47e6d68361e68e01befb6ca9380a837fcf0853a9d70603f8b840f6ef2621d64a000ca9ac82fc25b3f20be6d411a029cd3e7b4ca98742635cb551b78b00"
    }
  ]
}

token in the answer: YES (saved as d6)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "an agent cannot delegate to itself or back along its chain",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "c10eb9543d3ef88b"
}

token in the answer: no
[command exit status: 0]
```

## Verdict (bare binary)

PASS — a6 to b6 worked (200); b6 handing it back to a6 got 403 forbidden with the same detail, no token.

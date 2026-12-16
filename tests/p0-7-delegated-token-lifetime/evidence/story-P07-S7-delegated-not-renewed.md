# P07-S7 — A delegated token cannot be renewed [ACCEPTANCE]

**Who:** The security reviewer.

**What:** `a7` hands access to `b7`. The holder of the handed-on token asks the renew door to swap it for a fresh one.

**Why:** Renewal restarts the clock. If a handed-on token could be renewed, it would outlive its source after all, and the cap would mean nothing.

**How to run:** Source the environment file. The app creates `a7` and `b7`. `a7` delegates to `b7` (60 s). Ask to renew the handed-on token. Ask whether it is still valid.

**Expected:** Renewal `HTTP 403`, type `forbidden`, "delegated tokens cannot be renewed", no new token; the handed-on token is still valid (not cancelled).

## Test Output

### Container: the holder of a handed-on token asks to renew it
```
$ p7_agent p07 a7 300; p7_agent p07 b7 300; p7_delegate a7 b7 d7 "[\"read:data:*\"]" 60; p7_renew d7; p7_valid d7
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a7, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b7, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a7/b6fd5b042c19132e",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:53.913081546Z",
      "signature": "b07abbe3d0de211c16363f5995a51f5b87bbc4a11cbab5fb5ae8ad32072ac926441d899a160e4dfa4c2aee26556e373dca229fd4a1952c5c220fc90468f2260a"
    }
  ]
}

token in the answer: YES (saved as d7)
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "delegated tokens cannot be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "098848241234097c"
}

new token in the answer: no
d7: valid=true
[command exit status: 0]
```

## Verdict (container)

PASS — renewing the handed-on token d7 got HTTP 403 forbidden, "delegated tokens cannot be renewed", no new token; d7 itself was not cancelled (valid=true).

### Bare binary: the holder of a handed-on token asks to renew it
```
$ p7_agent p07 a7 300; p7_agent p07 b7 300; p7_delegate a7 b7 d7 "[\"read:data:*\"]" 60; p7_renew d7; p7_valid d7
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a7, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b7, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a7/214fee72c1a17c88",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:37.278488Z",
      "signature": "742974b9847a9c627270545a79a0388f272445a4003ecd9c1edb22de22f59ef8e7986f56920980c3068887eccda2da13a70b8e8fd286ff8967ee01e165c1ac0b"
    }
  ]
}

token in the answer: YES (saved as d7)
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "delegated tokens cannot be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "c9a2ac8127e3340a"
}

new token in the answer: no
d7: valid=true
[command exit status: 0]
```

## Verdict (bare binary)

PASS — renewing d7 got 403 forbidden, "delegated tokens cannot be renewed", no new token; d7 still valid (not cancelled).

# P07-S2 — A shorter lifetime is given as asked [ACCEPTANCE]

**Who:** A developer whose agent hands a 30-second piece of work to a helper agent.

**What:** Agent `a2` has 300 seconds. It delegates to `b1` and asks for 30 seconds.

**Why:** The fix must only shorten requests that are too long. If it shortened everything, normal multi-agent work would break.

**How to run:** Source the environment file. The app creates `a2` (300-second token). `a2` delegates to `b1` asking for 30 seconds. Show the new token's lifetime.

**Expected:** `HTTP 200`, `expires_in` 30, and the new token lives 30 seconds.

## Test Output

### Container: a 300-second agent asks for 30 seconds
```
$ p7_agent p07 a2 300; p7_delegate a2 b1 d2 "[\"read:data:*\"]" 30; p7_life d2
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a2, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 30,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a2/149a2a5d738cf8bc",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:31:29.882264507Z",
      "signature": "6eb880c8ed62e5b697aa0b50678c6fa83c6f7f0afaf732d12d54051fe4ecdf156722b8e0c9849e7b66c96d35f0084282d2e5ddf1cf971c212c372bf15d7c910b"
    }
  ]
}

token in the answer: YES (saved as d2)
spiffe://agentwrit.local/agent/p07-orch/p07-task-b1/eb5d7d8b73023808
  lifetime (exp - iat): 30 s | ends at: 1797402719 | left now: 30 s | chain length: 1
[command exit status: 0]
```

## Verdict (container)

PASS — asked for 30 seconds inside a 300-second giver, d2 got exactly 30 seconds (expires_in 30, lifetime 30 s); the fix did not shorten it.

### Bare binary: a 300-second agent asks for 30 seconds
```
$ p7_agent p07 a2 300; p7_delegate a2 b1 d2 "[\"read:data:*\"]" 30; p7_life d2
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a2, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 30,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a2/81dc3cbcd0586a9b",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:35:32.005355Z",
      "signature": "5c8b80617575a2ec5b1a2fa42a1ac4609409a6c43bf9b2579139c9d20271555640771956e18eca3af42ba784143a61aca6ab710436ce310b6d5dcab4a8106800"
    }
  ]
}

token in the answer: YES (saved as d2)
spiffe://agentwrit.local/agent/p07-orch/p07-task-b1/da160ed4ec09566c
  lifetime (exp - iat): 30 s | ends at: 1797402962 | left now: 30 s | chain length: 1
[command exit status: 0]
```

## Verdict (bare binary)

PASS — d2 got exactly the 30 seconds asked for (expires_in 30, lifetime 30 s).

# P07-S3 — The default lifetime is also cut to what is left [ACCEPTANCE]

**Who:** A developer whose agent delegates without naming a lifetime.

**What:** When no lifetime is asked, the broker gives 60 seconds. Agent `a3` has a 60-second token and waits until about 20 seconds are left, then delegates to `b1` without asking for a lifetime.

**Why:** Without the cap, the default alone would give the helper about 40 seconds more than the giver has left.

**How to run:** Source the environment file. The app creates `a3` (60-second token). Wait 40 seconds and show how long `a3` has left. `a3` delegates to `b1` with no lifetime. Show the new token and compare end times.

**Expected:** `a3` has about 20 seconds left; the delegation answers `HTTP 200` with `expires_in` about 20 (not 60); the new token ends no later than `a3`'s.

## Test Output

### Container: a 60-second agent waits 40 s, then delegates with the default
```
$ p7_agent p07 a3 60; sleep 40; p7_life a3; p7_delegate a3 b1 d3 "[\"read:data:*\"]"; p7_life d3; p7_ends_by a3 d3
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a3, expires_in 60)
spiffe://agentwrit.local/agent/p07-orch/p07-task-a3/b03c4ee6d5587fa1
  lifetime (exp - iat): 60 s | ends at: 1797402755 | left now: 20 s | chain length: 0
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 20,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a3/b03c4ee6d5587fa1",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:15.333108042Z",
      "signature": "9ec3efff3cbd43f46dc108df7f186995dc2c81bda8e658c927065dde415d2eca831f08f40855ee4e61156b9bbbf60814b705e5d553ed2a4a249d4b85e57e1a02"
    }
  ]
}

token in the answer: YES (saved as d3)
spiffe://agentwrit.local/agent/p07-orch/p07-task-b1/eb5d7d8b73023808
  lifetime (exp - iat): 20 s | ends at: 1797402755 | left now: 20 s | chain length: 1
d3 ends no later than a3: yes (a3=1797402755, d3=1797402755)
[command exit status: 0]
```

## Verdict (container)

PASS — with 20 seconds left, a3 delegated without asking for a lifetime; d3 got 20 seconds, not the 60-second default, and ends at the same second as a3.

### Bare binary: a 60-second agent waits 40 s, then delegates with the default
```
$ p7_agent p07 a3 60; sleep 40; p7_life a3; p7_delegate a3 b1 d3 "[\"read:data:*\"]"; p7_life d3; p7_ends_by a3 d3
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a3, expires_in 60)
spiffe://agentwrit.local/agent/p07-orch/p07-task-a3/bf019ab0b9c76ee2
  lifetime (exp - iat): 60 s | ends at: 1797402997 | left now: 20 s | chain length: 0
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 20,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a3/bf019ab0b9c76ee2",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:17.294932Z",
      "signature": "ae1464c259f19796a34aec612158ae368ad807a83cf61c782987cf4037cae7735b21d73758cd27397de5c93c41b6bd6fc446b247cdd195ac153b3a8031e6b303"
    }
  ]
}

token in the answer: YES (saved as d3)
spiffe://agentwrit.local/agent/p07-orch/p07-task-b1/da160ed4ec09566c
  lifetime (exp - iat): 20 s | ends at: 1797402997 | left now: 20 s | chain length: 1
d3 ends no later than a3: yes (a3=1797402997, d3=1797402997)
[command exit status: 0]
```

## Verdict (bare binary)

PASS — with 20 seconds left and no lifetime asked, d3 got 20 seconds (not 60) and ends at the same second as a3.

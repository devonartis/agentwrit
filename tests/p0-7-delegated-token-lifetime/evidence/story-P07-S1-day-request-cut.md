# P07-S1 — A request for 24 hours is cut to the time the giver has left [ACCEPTANCE]

**Who:** The security reviewer, playing an agent that tries to outlive itself.

**What:** AgentWrit's promise is that tokens expire in minutes. An agent can hand part of its access to another agent ("delegate") and name how long the new token should last. Before this fix, a 60-second agent could ask for a day and get it. Here agent `a1` has a 60-second token, hands access to agent `b1`, and asks for 86,400 seconds (one day).

**Why:** If a 60-second agent can create day-long access, a stolen or misbehaving agent keeps access for a day after its own token is gone, and "expires in minutes" is false.

**How to run:** Source the environment file. The app creates `a1` (60-second token) and `b1`. Show `a1`'s lifetime. `a1` delegates to `b1` asking for 86,400 seconds (we emulate the agent by sending the same request). Show the new token's lifetime and compare the two end times.

**Expected:** `a1` lives 60 seconds. The delegation answers `HTTP 200` with `expires_in` of 60 or less, not 86,400, and the new token ends no later than `a1`'s.

## Test Output

### Container: a 60-second agent asks to hand on a day
```
$ p7_agent p07 a1 60; p7_agent p07 b1 300; p7_life a1; p7_delegate a1 b1 d1 "[\"read:data:*\"]" 86400; p7_life d1; p7_ends_by a1 d1
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a1, expires_in 60)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b1, expires_in 300)
spiffe://agentwrit.local/agent/p07-orch/p07-task-a1/05151c0cffe8eb8f
  lifetime (exp - iat): 60 s | ends at: 1797402744 | left now: 60 s | chain length: 0
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 59,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a1/05151c0cffe8eb8f",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:31:25.013270338Z",
      "signature": "14543d7b22fe6ab8a45139b6c06e17b54957df791ed27ac359833541d08a8df5686d5c167d0c8265fb96c26c5ea6d62088a5c048ede424e90d150158728e1300"
    }
  ]
}

token in the answer: YES (saved as d1)
spiffe://agentwrit.local/agent/p07-orch/p07-task-b1/eb5d7d8b73023808
  lifetime (exp - iat): 59 s | ends at: 1797402744 | left now: 59 s | chain length: 1
d1 ends no later than a1: yes (a1=1797402744, d1=1797402744)
[command exit status: 0]
```

## Verdict (container)

PASS — a1 lives 60 seconds; asked for a day (86400 s), the broker gave d1 59 seconds (expires_in 59) and d1 ends at the same second as a1, not later.

### Bare binary: a 60-second agent asks to hand on a day
```
$ p7_agent p07 a1 60; p7_agent p07 b1 300; p7_life a1; p7_delegate a1 b1 d1 "[\"read:data:*\"]" 86400; p7_life d1; p7_ends_by a1 d1
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a1, expires_in 60)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b1, expires_in 300)
spiffe://agentwrit.local/agent/p07-orch/p07-task-a1/0ccc0149bdfa126b
  lifetime (exp - iat): 60 s | ends at: 1797402987 | left now: 60 s | chain length: 0
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a1/0ccc0149bdfa126b",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:35:27.510963Z",
      "signature": "85bafcb01a6e8f8340e86ecd795a90dc41e6226e193aa6ad225f60834ed22859e49c9e9f89f384c56924cf075aca28f973074cf4d97fa8484f9e82320f8b4a08"
    }
  ]
}

token in the answer: YES (saved as d1)
spiffe://agentwrit.local/agent/p07-orch/p07-task-b1/da160ed4ec09566c
  lifetime (exp - iat): 60 s | ends at: 1797402987 | left now: 60 s | chain length: 1
d1 ends no later than a1: yes (a1=1797402987, d1=1797402987)
[command exit status: 0]
```

## Verdict (bare binary)

PASS — asked for a day, d1 got 60 seconds (all a1 had left, same second) and ends at the same second as a1.

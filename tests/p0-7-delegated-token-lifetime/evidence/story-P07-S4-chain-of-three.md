# P07-S4 — A chain of three ends with the first token [ACCEPTANCE]

**Who:** The security reviewer.

**What:** Agent `a4` (60 seconds) hands access to `b4` and asks for a day. `b4`, using that handed-on token, hands it on to `c4` and asks for a day again.

**Why:** If the cap held only one step deep, a second hop would restore the day-long token.

**How to run:** Source the environment file. The app creates `a4` (60 s), `b4` and `c4`. `a4` delegates to `b4` asking for 86,400; `b4`'s handed-on token delegates to `c4` asking for 86,400. Show the last token (its chain length is 2) and compare its end with `a4`'s.

**Expected:** Both delegations answer `HTTP 200`; the last token's chain length is 2; it ends no later than `a4`'s token.

## Test Output

### Container: a4 (60 s) to b4, then b4 to c4 asking for a day
```
$ p7_agent p07 a4 60; p7_agent p07 b4 300; p7_agent p07 c4 300; p7_delegate a4 b4 d4 "[\"read:data:*\"]" 86400; p7_delegate d4 c4 d4c "[\"read:data:*\"]" 86400; p7_life d4c; p7_ends_by a4 d4c
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a4, expires_in 60)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b4, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent c4, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 59,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a4/4f210574100c7f0f",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:21.342823503Z",
      "signature": "f46bdd010148d74a06e90093349a247e844b1a03b035cb71f1f82e9aefbdbcaf411206277b067cba05e5b064161a12bf532b46f0f81acdd3173774bd02de7f0b"
    }
  ]
}

token in the answer: YES (saved as d4)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 59,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a4/4f210574100c7f0f",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:21.342823503Z",
      "signature": "f46bdd010148d74a06e90093349a247e844b1a03b035cb71f1f82e9aefbdbcaf411206277b067cba05e5b064161a12bf532b46f0f81acdd3173774bd02de7f0b"
    },
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-b4/1d04f4e172b4c38d",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:21.364491253Z",
      "signature": "1853001822be640ca79f1d2d146a2ca878016c48c9a7a5cb00caa1293ab9ed90477e796b0b0e189c2c997ee814a0d44d5f0ad73ce2f55f699588dc9c6b408406"
    }
  ]
}

token in the answer: YES (saved as d4c)
spiffe://agentwrit.local/agent/p07-orch/p07-task-c4/a0c9db6fb388e0a7
  lifetime (exp - iat): 59 s | ends at: 1797402800 | left now: 59 s | chain length: 2
d4c ends no later than a4: yes (a4=1797402800, d4c=1797402800)
[command exit status: 0]
```

## Verdict (container)

PASS — both hand-ons answered 200 and both asked for a day; the third token (chain length 2) got 59 seconds and ends at the same second as the first agent's 60-second token. The second hop did not restore a long life.

### Bare binary: a4 (60 s) to b4, then b4 to c4 asking for a day
```
$ p7_agent p07 a4 60; p7_agent p07 b4 300; p7_agent p07 c4 300; p7_delegate a4 b4 d4 "[\"read:data:*\"]" 86400; p7_delegate d4 c4 d4c "[\"read:data:*\"]" 86400; p7_life d4c; p7_ends_by a4 d4c
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 60)
POST /v1/register -> HTTP 200 (agent a4, expires_in 60)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b4, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent c4, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a4/a3797c2916685c89",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:22.547536Z",
      "signature": "0e3d42db13cdd6213aa2d1bcf4455dbce3bb6d7680a87d3982c457ac80a56fe646bc71ac0801e0b24c3ef087b2cf3c2af438d12f82b4ba07563e636e3489b706"
    }
  ]
}

token in the answer: YES (saved as d4)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a4/a3797c2916685c89",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:22.547536Z",
      "signature": "0e3d42db13cdd6213aa2d1bcf4455dbce3bb6d7680a87d3982c457ac80a56fe646bc71ac0801e0b24c3ef087b2cf3c2af438d12f82b4ba07563e636e3489b706"
    },
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-b4/141d8886dc3df4ad",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:22.566899Z",
      "signature": "5d200b37542935321925003f3a3676dc251c09325622fef8c67bf155c372fd93e8f7b501b4454aee6f0b7f8ae1d7fe958ea441854d7510dbcc7e237143d13a01"
    }
  ]
}

token in the answer: YES (saved as d4c)
spiffe://agentwrit.local/agent/p07-orch/p07-task-c4/6f91e8aac939898d
  lifetime (exp - iat): 60 s | ends at: 1797403042 | left now: 60 s | chain length: 2
d4c ends no later than a4: yes (a4=1797403042, d4c=1797403042)
[command exit status: 0]
```

## Verdict (bare binary)

PASS — both hand-ons answered 200 asking for a day; the third token (chain length 2) ends at the same second as a4's 60-second token.

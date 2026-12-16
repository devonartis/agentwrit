# P07-S8 — Long work continues by delegating again [ACCEPTANCE]

**Who:** A developer whose agent's work takes longer than one handed-on token.

**What:** `a8` hands `b8` a 20-second token, which expires. `a8` renews its own (not handed-on) token and hands `b8` a new one.

**Why:** The fix takes renewal away from handed-on tokens. Long work must still be possible: the giver delegates again.

**How to run:** Source the environment file. The app creates `a8` and `b8`. `a8` delegates to `b8` for 20 seconds. Wait 22 seconds and check the old handed-on token. `a8` renews its own token. The renewed token delegates to `b8` again. Check the new handed-on token.

**Expected:** The old handed-on token is no longer valid; `a8`'s renewal answers `HTTP 200`; the new delegation `HTTP 200`; the new handed-on token is valid.

## Test Output

### Container: d8 (20 s) runs out; a8 renews its own token and delegates again
```
$ p7_agent p07 a8 300; p7_agent p07 b8 300; p7_delegate a8 b8 d8 "[\"read:data:*\"]" 20; sleep 22; p7_valid d8; p7_renew a8; p7_life a8.new; p7_delegate a8.new b8 d8b "[\"read:data:*\"]" 60; p7_valid d8b
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a8, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b8, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 20,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a8/8e34008b2f472c69",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:32:59.256595174Z",
      "signature": "4608b030b5646cb3336265db9c14bf95d9875e434053dcda7be2ecadbc1d9d1dccfea805a490afe8127660f4d580e64f33a8bc0fbb75e73ee3147281b500350f"
    }
  ]
}

token in the answer: YES (saved as d8)
d8: valid=false
POST /v1/token/renew -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 300
}

new token in the answer: YES (saved as a8.new)
spiffe://agentwrit.local/agent/p07-orch/p07-task-a8/8e34008b2f472c69
  lifetime (exp - iat): 300 s | ends at: 1797403101 | left now: 300 s | chain length: 0
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a8/8e34008b2f472c69",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:33:21.386119753Z",
      "signature": "7e2a7e91106a557358b81df468b127265f015ff0ea43fac886199f0650f08b5a9feba5d348210fcdce2be369b7153770be201df8f3f50e20f60e8b7834066c0c"
    }
  ]
}

token in the answer: YES (saved as d8b)
d8b: valid=true
[command exit status: 0]
```

## Verdict (container)

PASS — the 20-second handed-on token d8 had expired (valid=false); a8 renewed its own token (HTTP 200, 300 s) and handed b8 a new token (HTTP 200, 60 s), which is valid. Long work still works by delegating again.

### Bare binary: d8 (20 s) runs out; a8 renews its own token and delegates again
```
$ p7_agent p07 a8 300; p7_agent p07 b8 300; p7_delegate a8 b8 d8 "[\"read:data:*\"]" 20; sleep 22; p7_valid d8; p7_renew a8; p7_life a8.new; p7_delegate a8.new b8 d8b "[\"read:data:*\"]" 60; p7_valid d8b
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent a8, expires_in 300)
POST /v1/app/launch-tokens -> HTTP 201 (max_ttl 300)
POST /v1/register -> HTTP 200 (agent b8, expires_in 300)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 20,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a8/25a0791602ff820b",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:36:42.909692Z",
      "signature": "f8ef6e9b4cc36bb45937aa12e211cb0e4b7593583adb85047b146a36c68cea0a02050be7a194bb5eead2e7a36ff05ac5f3291e0027467aeb3f958e6f80bdc907"
    }
  ]
}

token in the answer: YES (saved as d8)
d8: valid=false
POST /v1/token/renew -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 300
}

new token in the answer: YES (saved as a8.new)
spiffe://agentwrit.local/agent/p07-orch/p07-task-a8/25a0791602ff820b
  lifetime (exp - iat): 300 s | ends at: 1797403324 | left now: 300 s | chain length: 0
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p07-orch/p07-task-a8/25a0791602ff820b",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T06:37:05.01728Z",
      "signature": "37db20fed7ea3014bd235737562e88af4739e2d44da243a8d760acc002c5a76881d7fb540d39cc1b5a6e0604bc2cd85ff71ede381939b35c8c98adc1426b7e08"
    }
  ]
}

token in the answer: YES (saved as d8b)
d8b: valid=true
[command exit status: 0]
```

## Verdict (bare binary)

PASS — d8 expired (valid=false); a8 renewed its own token (200, 300 s) and handed b8 a new token (200, 60 s), which is valid.

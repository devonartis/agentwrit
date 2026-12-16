# P06-S9 — An agent delegates a narrower permission to another agent [ACCEPTANCE]

**Who:** A developer whose AI agent hands one narrow piece of its work to a helper agent (emulated with the same HTTP requests the agent sends).

**What:** Agent `a1` may read all data (`read:data:*`). A second agent `a2` is registered. `a1` hands `a2` permission to read just one report (`read:data:report-7`).

**Why:** Multi-agent work depends on agents handing narrow pieces of work to each other. A security fix that broke this would break every customer's multi-agent setup.

**How to run:** Source the environment file. The app creates agent `a2`. Agent `a1` asks the delegate door to hand `read:data:report-7` to `a2`. Show who owns the new token and what it may do, and ask whether it is valid.

**Expected:** The delegation answers `HTTP 200` with a token; the new token is owned by `a2`'s agent id with scope exactly `["read:data:report-7"]`; it is valid.

## Test Output

### Container mode: agent a1 hands read:data:report-7 to agent a2
```
$ p6_register_agent p06 a2 "[\"read:data:*\"]"; p6_delegate a1 a2 d9 "[\"read:data:report-7\"]"; p6_claims d9; echo "a2 agent id: $(p6_agent_id a2)"; p6_valid d9
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent a2)
POST /v1/delegate -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 600,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/81cc1366d8bb54b4",
      "scope": [
        "read:data:*"
      ],
      "delegated_at": "2026-12-16T05:41:38.323765847Z",
      "signature": "d501a32c60a0f5015561d9961259e62377d1b3354baa1657438b215c2d1305b635236d688c1f419082b9a785125fbc474bf8bdd5d65bd2323e6695e325cb120d"
    }
  ]
}

token in the answer: YES (saved as d9)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-a2/92ee13d8254a33fe
scope: ["read:data:report-7"]
lifetime (exp - iat): 600 seconds
a2 agent id: spiffe://agentwrit.local/agent/p06-orch/p06-task-a2/92ee13d8254a33fe
d9: valid=true
[command exit status: 0]
```

## Verdict (container mode)

PASS — agent a1 (read:data:*) delegated read:data:report-7 to agent a2: HTTP 200 with a token and a delegation chain naming a1. The new token is owned by a2's agent id, holds exactly [read:data:report-7], lives 600 seconds and is valid. Agent-to-agent delegation is unchanged. (The 'signature' shown is the broker's signature over the delegation record, part of the chain every holder can see, not a credential.)

### Bare-binary mode: agent a1 hands read:data:report-7 to agent a2
```
$ p6_register_agent p06 a2 "[\"read:data:*\"]"; p6_delegate a1 a2 d9 "[\"read:data:report-7\"]" | grep -E "HTTP|token in"; p6_claims d9; echo "a2 agent id: $(p6_agent_id a2)"; p6_valid d9
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent a2)
POST /v1/delegate -> HTTP 200
token in the answer: YES (saved as d9)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-a2/c19136f41047a1af
scope: ["read:data:report-7"]
lifetime (exp - iat): 600 seconds
a2 agent id: spiffe://agentwrit.local/agent/p06-orch/p06-task-a2/c19136f41047a1af
d9: valid=true
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — a1 delegated read:data:report-7 to a2: HTTP 200, token owned by a2's agent id with exactly [read:data:report-7], 600 seconds, valid.

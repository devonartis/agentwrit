# P03-S4 — A first token longer than the session is shortened to the session [ACCEPTANCE] (AC-04)

**Mode:** both (Container section first, VPS section second)

**Who:** An app that invites its agents with long tokens (10 minutes), longer than the operator's 120-second session limit, and the agent that joins with that invitation. Both send curl requests, as they do in production.

**What:** The app makes an invitation allowing a 600-second agent token; the agent joins with it.

**Why:** Without this, the very first token would simply outlive the session, and the limit would be whatever the app asks for, not what the operator set.

**How to run:** Source the environment file. `p03_new_agent a4 600`.

**Expected:** The invitation is created (HTTP 201). The agent joins (HTTP 200) with `expires_in` at most 120 (not 600); its token ends at reg+120 s, the same moment as its session end.

## Test Output — Container mode

### container: app invites with max_ttl 600, agent joins
```
$ p03_new_agent a4 600
App: POST /v1/app/launch-tokens (max_ttl=600) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a4, 13:52:09Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a4/0219ce68724c73ef",
  "access_token": "<redacted>",
  "expires_in": 120
}

  sid=6b93c442525fc7537e065a22c8ca396c | iat=reg+0s | exp=reg+120s | session_exp=reg+120s | lifetime=120s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict

PASS (Container) — The invitation allowing a 600 s token was created (HTTP 201). The agent joined (HTTP 200) with `expires_in=120`, not 600; its token ends at reg+120 s, the same moment as its session end.


## Test Output — VPS mode

### vps: app invites with max_ttl 600, agent joins
```
$ p03_new_agent a4 600
App: POST /v1/app/launch-tokens (max_ttl=600) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a4, 14:05:26Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a4/241a0c62a7fd4f66",
  "access_token": "<redacted>",
  "expires_in": 120
}

  sid=446ebd2d1fd40af8bb1e6bc46cb54a4e | iat=reg+0s | exp=reg+120s | session_exp=reg+120s | lifetime=120s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict

PASS (VPS) — Invitation for a 600 s token created (HTTP 201); the agent joined (HTTP 200) with `expires_in=120`, token end reg+120 s equal to the session end.


## Re-run on 87d2735 — vps mode

### vps (87d2735): app asks for a 600 s agent token
```
$ p03_new_agent a4 600
App: POST /v1/app/launch-tokens (max_ttl=600) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a4, 14:25:15Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a4/336f6068db11688e",
  "access_token": "<redacted>",
  "expires_in": 120
}

  sid=10253815fcfe1c6a694687efdd15fb51 | iat=reg+0s | exp=reg+120s | session_exp=reg+120s | lifetime=120s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — The launch token asked for 600 s (HTTP 201); registration returned HTTP 200 with `expires_in` 120, and the token ends at the session end reg+120 s.

## Re-run on 87d2735 — container mode

### container (87d2735): app asks for a 600 s agent token
```
$ p03_new_agent a4 600
App: POST /v1/app/launch-tokens (max_ttl=600) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a4, 14:35:18Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a4/1c7f9e39efdc663a",
  "access_token": "<redacted>",
  "expires_in": 120
}

  sid=17373c8a6e5b336cbedea41c1430496d | iat=reg+0s | exp=reg+120s | session_exp=reg+120s | lifetime=120s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — The launch token asked for 600 s (HTTP 201); registration returned HTTP 200 with `expires_in` 120, and the token ends at the session end reg+120 s.

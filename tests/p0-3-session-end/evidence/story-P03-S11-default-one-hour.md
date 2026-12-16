# P03-S11 — The default limit applies when nothing is set [ACCEPTANCE] (AC-08)

**Mode:** both (Container section first, VPS section second)

**Who:** An operator who has never heard of the new setting, the most common case after an upgrade. The agent's requests are curl.

**What:** The broker starts with no `AA_MAX_SESSION_TTL` at all (in Container mode, compose then passes it as an empty value). An agent joins.

**Why:** If "not set" meant "no limit", every operator who did not read the release notes would still have the hole. If "empty" stopped the broker, every container user would have an outage on upgrade.

**How to run:** Source the environment file. `p03_broker new unset`, then `p03_new_agent a11 60`.

**Expected:** The broker starts healthy. The agent joins (HTTP 200, `expires_in` 60) with session end reg+3600 s, the documented one-hour default.

## Test Output — Container mode

### container: broker started with no session limit set, agent joins
```
$ p03_broker new unset
broker version: new, AA_MAX_SESSION_TTL: unset (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ docker compose exec broker sh -c "echo AA_MAX_SESSION_TTL=[\$AA_MAX_SESSION_TTL]"
AA_MAX_SESSION_TTL=[]
[command exit status: 0]
$ p03_new_agent a11 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a11, 13:58:24Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a11/a0ef46fd30c383a9",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=3ebb057fb874a57c58c403c3ba6d95cb | iat=reg+0s | exp=reg+60s | session_exp=reg+3600s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict

PASS (Container) — With the setting not given, compose passed it to the container as an empty value (`AA_MAX_SESSION_TTL=[]`) and the broker started healthy (no outage on upgrade). The agent joined (HTTP 200, `expires_in=60`) with session end reg+3600 s, the documented one-hour default: "not set" does not mean "no limit".


## Re-run on 87d2735 — container mode

### container (87d2735): start with no AA_MAX_SESSION_TTL, join
```
$ p03_broker new unset
broker version: new, AA_MAX_SESSION_TTL: unset (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_new_agent a11 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a11, 14:40:10Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a11/5823f23a79450bfe",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=0223029535972faa10862f1761b08c82 | iat=reg+0s | exp=reg+60s | session_exp=reg+3600s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — With no `AA_MAX_SESSION_TTL` set the broker started healthy and a new agent got a 60 s token with session end reg+3600 s (one hour).

## Re-run on 87d2735 — vps mode

### vps (87d2735): start with no AA_MAX_SESSION_TTL, join
```
$ p03_broker new unset
broker version: new, AA_MAX_SESSION_TTL: unset (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_new_agent a11 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a11, 14:42:45Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a11/fa7559930c3d0527",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=56821a119b8abf4cc33564c798c6fc39 | iat=reg+0s | exp=reg+60s | session_exp=reg+3600s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — With no `AA_MAX_SESSION_TTL` set the broker started healthy and a new agent got a 60 s token with session end reg+3600 s.

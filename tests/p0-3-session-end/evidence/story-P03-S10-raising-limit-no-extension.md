# P03-S10 — Raising the limit does not extend sessions that already exist [ACCEPTANCE] (AC-06)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, checking whether an operator (or an attacker who can change one setting) can stretch live sessions. The operator restarts the broker with a new limit; the agents' requests are curl.

**What:** An agent joins while the limit is 120 seconds; the operator restarts the broker with a limit of 3600 seconds (one hour); the agent renews. Then a new agent joins, to show the new limit really took effect.

**Why:** If a setting change reached into existing sessions, the end would not be fixed at joining, and anyone able to change one setting could extend every stolen token at once.

**How to run:** Source the environment file. `p03_new_agent a10 60`, `p03_broker new 3600`, `p03_renew a10`, `p03_new_agent a10b 60`.

**Expected:** a10's renewal: HTTP 200, session end still reg+120 s, token ends at or before reg+120 s. a10b joins with session end reg+3600 s (the new limit applies to new sessions only).

## Test Output — Container mode

### container: agent joins at 120 s limit, operator raises it to 3600, agent renews, a new agent joins
```
$ p03_new_agent a10 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a10, 13:58:14Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a10/462df00e217c4666",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=6725dc1b568ef7fc8ebd588ed49015a2 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_broker new 3600
broker version: new, AA_MAX_SESSION_TTL: 3600 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ docker compose exec broker printenv AA_MAX_SESSION_TTL
3600
[command exit status: 0]
$ p03_renew a10
reg+1s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=6725dc1b568ef7fc8ebd588ed49015a2 | iat=reg+1s | exp=reg+61s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a10b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a10b, 13:58:16Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a10b/921ae1b782a3fe18",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=f0dd60db1f5046cd9354a8db324b8afa | iat=reg+0s | exp=reg+60s | session_exp=reg+3600s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict

PASS (Container) — After the operator restarted the broker with `AA_MAX_SESSION_TTL=3600` (the container shows 3600), a10's renewal was HTTP 200 and its session end stayed reg+120 s (token ends reg+61 s, inside the old end). The new agent a10b joined with session end reg+3600 s: the new limit applies to new sessions only and did not stretch the existing one.


## Re-run on 87d2735 — container mode

### container (87d2735): join at 120 s, restart with 3600 s, renew; then a new agent
```
$ p03_new_agent a10 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a10, 14:40:06Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a10/12fb80132a52a24b",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=ad7404243f74a30ffd602e6b918db653 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_broker new 3600
broker version: new, AA_MAX_SESSION_TTL: 3600 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_renew a10
reg+1s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=ad7404243f74a30ffd602e6b918db653 | iat=reg+1s | exp=reg+61s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a10b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a10b, 14:40:07Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a10b/df5d18758fa69bc8",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=4b360fdd06a88835ec22aae69b42295a | iat=reg+0s | exp=reg+60s | session_exp=reg+3600s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — After the limit was raised to 3600, a10's renewal (HTTP 200) kept its end reg+120 s (token ends reg+61 s); the new agent a10b got end reg+3600 s. The new limit reaches new sessions only.

## Re-run on 87d2735 — vps mode

### vps (87d2735): join at 120 s, restart with 3600 s, renew; then a new agent
```
$ p03_new_agent a10 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a10, 14:42:39Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a10/df8dec72f2edada0",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=391b8640c7338774220133fb668b5177 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_broker new 3600
broker version: new, AA_MAX_SESSION_TTL: 3600 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_renew a10
reg+3s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=391b8640c7338774220133fb668b5177 | iat=reg+3s | exp=reg+63s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a10b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a10b, 14:42:42Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a10b/019fa6114117440f",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=aec705777183292389d9a97ecec73762 | iat=reg+0s | exp=reg+60s | session_exp=reg+3600s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — After the limit was raised to 3600, a10's renewal (HTTP 200) kept its end reg+120 s (token ends reg+63 s); the new agent a10b got end reg+3600 s.

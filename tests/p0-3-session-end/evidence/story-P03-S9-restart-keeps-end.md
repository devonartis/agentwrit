# P03-S9 — A broker restart does not reset the session [ACCEPTANCE] (AC-05)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, checking whether a restart (a crash, an upgrade, or a deliberate one by someone with access to the server) gives live sessions a fresh start. The operator restarts the broker; the agent's requests are curl.

**What:** An agent joins and renews once; the operator restarts the broker with the same settings, database and signing key; the agent renews again.

**Why:** If the session end were kept only in the broker's memory, every restart would hand every agent a new full session, and a stolen token could be kept alive by anything that restarts the broker.

**How to run:** Source the environment file. `p03_new_agent a9 60`, `p03_renew a9`, `p03_broker new 120` (restart, same data), `p03_renew a9`.

**Expected:** Both renewals HTTP 200. The second renewal's `sid` and session end are exactly those of the first (session end reg+120 s). The broker is healthy again within 15 seconds of the restart.

## Test Output — Container mode

### container: agent renews, operator restarts the broker, agent renews again
```
$ p03_new_agent a9 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a9, 13:57:56Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a9/ab7491652928977f",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=765f6296d1622f08b3722a7117a0f05c | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew a9
reg+0s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=765f6296d1622f08b3722a7117a0f05c | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_renew a9
reg+1s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=765f6296d1622f08b3722a7117a0f05c | iat=reg+1s | exp=reg+61s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### container: tester check: the restart really replaced the container
```
$ docker inspect p03test-broker-1 --format "created={{.Created}} started={{.State.StartedAt}} status={{.State.Status}}"
created=2026-12-16T13:57:56.873456543Z started=2026-12-16T13:57:57.027837293Z status=running
[command exit status: 0]
$ date -u -r "$(p03_reg a9)" +"a9 registered at %Y-%m-%dT%H:%M:%SZ"
a9 registered at 2026-12-16T13:57:56Z
[command exit status: 0]
```

### container verdict

PASS (Container) — Both renewals were HTTP 200. After the restart the renewed token carries exactly the same session id (`765f6296…`) and the same session end (reg+120 s); a reset would have shown reg+121 s or later. The broker was healthy again within the 15-second window, and the tester check shows the restart really replaced the container (created 13:57:56.87, after a9 joined at 13:57:56), on the same volume, so the end survived a new broker process.


## Re-run on 87d2735 — container mode

### container (87d2735): join, renew, operator restarts the broker, renew again
```
$ p03_new_agent a9 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a9, 14:40:04Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a9/0d6317d16d92a941",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=47b0fac95a821c0aad75de05bfb76f8b | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew a9
reg+0s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=47b0fac95a821c0aad75de05bfb76f8b | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_renew a9
reg+1s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=47b0fac95a821c0aad75de05bfb76f8b | iat=reg+1s | exp=reg+61s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — Both renewals returned HTTP 200; after the restart (healthy within 15 s) the session id (47b0fac9…) and session end (reg+120 s) are exactly those from before it.

## Re-run on 87d2735 — vps mode

### vps (87d2735): join, renew, operator restarts the broker, renew again
```
$ p03_new_agent a9 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a9, 14:42:37Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a9/0b3f2da014ff4879",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=c873f53d2e2a1095cf0380a67228e4b1 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew a9
reg+0s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=c873f53d2e2a1095cf0380a67228e4b1 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_renew a9
reg+2s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=c873f53d2e2a1095cf0380a67228e4b1 | iat=reg+2s | exp=reg+62s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — Both renewals returned HTTP 200; after the restart (healthy within 15 s) the session id (c873f53d…) and session end (reg+120 s) are unchanged.

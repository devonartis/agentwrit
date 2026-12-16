# P03-S2 — The last renewal is shortened, not extended past the end [ACCEPTANCE] (AC-02)

**Mode:** both (Container section first, VPS section second)

**Who:** A well-behaved AI agent that renews its token shortly before it runs out, as our docs teach. Its requests are sent with curl.

**What:** The agent joins with a 60-second token, renews at about 50 seconds, and renews again at about 100 seconds, when only 20 seconds of its 120-second session are left.

**Why:** If the broker handed out the full 60 seconds at 100 s, that token would live 40 seconds past the session end, and the "hard end" would really be "end plus one more token". A thief would always have that extra token.

**How to run:** Source the environment file. `p03_new_agent a2 60`, wait until reg+50 s, `p03_renew a2`, wait until reg+100 s, `p03_renew a2`.

**Expected:** First renewal: HTTP 200, `expires_in` 60, token ends about reg+110 s. Second renewal: HTTP 200 with `expires_in` about 20 (not 60), the token ends at reg+120 s, exactly the session end, and keeps the same session id as when it joined.

## Test Output — Container mode

### container: agent renews at about 50 s and 100 s
```
$ p03_new_agent a2 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a2, 13:49:58Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=2363bac2272500693b3c239adb799af7 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 50
now reg+50s
[command exit status: 0]
$ p03_renew a2
reg+51s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=2363bac2272500693b3c239adb799af7 | iat=reg+51s | exp=reg+111s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 100
now reg+100s
[command exit status: 0]
$ p03_renew a2
reg+100s  POST /v1/token/renew -> HTTP 200, expires_in=20
  sid=2363bac2272500693b3c239adb799af7 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict

PASS (Container) — The renewal at reg+51 s gave a full 60 s token (ends reg+111 s). The renewal at reg+100 s was HTTP 200 with `expires_in=20`, not 60: the token ends at reg+120 s, exactly the session end, with the same session id as at joining. The last token was shortened to the end, not extended past it.


## Test Output — VPS mode

### vps: agent renews at about 50 s and 100 s
```
$ p03_new_agent a2 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a2, 14:03:15Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=0d41fcac8b31c31cfb10e3670d3646a5 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 50
now reg+50s
[command exit status: 0]
$ p03_renew a2
reg+50s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=0d41fcac8b31c31cfb10e3670d3646a5 | iat=reg+50s | exp=reg+110s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 100
now reg+100s
[command exit status: 0]
$ p03_renew a2
reg+100s  POST /v1/token/renew -> HTTP 200, expires_in=20
  sid=0d41fcac8b31c31cfb10e3670d3646a5 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The renewal at reg+50 s gave a full 60 s token (ends reg+110 s). The renewal at reg+100 s was HTTP 200 with `expires_in=20`: the token ends at reg+120 s, exactly the session end, same session id as at joining.


## Re-run on 87d2735 — vps mode

### vps (87d2735): join with 60 s token, renew at 50 s and 100 s
```
$ p03_new_agent a2 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a2, 14:23:05Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=74e85838f1d9b59d97f5b1970ed21c06 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 50
now reg+50s
[command exit status: 0]
$ p03_renew a2
reg+50s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=74e85838f1d9b59d97f5b1970ed21c06 | iat=reg+50s | exp=reg+110s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 100
now reg+101s
[command exit status: 0]
$ p03_renew a2
reg+101s  POST /v1/token/renew -> HTTP 200, expires_in=19
  sid=74e85838f1d9b59d97f5b1970ed21c06 | iat=reg+101s | exp=reg+120s | session_exp=reg+120s | lifetime=19s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — The renewal at reg+50 s returned a 60 s token ending reg+110 s. The renewal at reg+101 s returned HTTP 200 with `expires_in` 19, not 60: the token ends exactly at the session end reg+120 s, with the same session id.

## Re-run on 87d2735 — container mode

### container (87d2735): join with 60 s token, renew at 50 s and 100 s
```
$ p03_new_agent a2 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a2, 14:33:06Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=3c8240b903395e652af3a9fb5e05bc01 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 50
now reg+50s
[command exit status: 0]
$ p03_renew a2
reg+50s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=3c8240b903395e652af3a9fb5e05bc01 | iat=reg+50s | exp=reg+110s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_wait_until a2 100
now reg+100s
[command exit status: 0]
$ p03_renew a2
reg+100s  POST /v1/token/renew -> HTTP 200, expires_in=20
  sid=3c8240b903395e652af3a9fb5e05bc01 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — The renewal at reg+50 s returned a 60 s token ending reg+110 s. The renewal at reg+100 s returned HTTP 200 with `expires_in` 20, not 60: the token ends exactly at the session end reg+120 s, with the same session id.

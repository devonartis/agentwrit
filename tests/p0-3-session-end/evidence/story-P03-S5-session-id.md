# P03-S5 — The session id stays the same through renewals and differs between registrations [ACCEPTANCE] (AC-07)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, following one agent's chain of renewals the way an investigator would after a leak. The agents' requests are sent with curl.

**What:** Two agents join separately. Each renews twice. The reviewer compares the session ids (`sid`) written in all six tokens.

**Why:** Without one id per session, one agent's renewals cannot be told apart from another agent's, and an investigation after a leak cannot follow what one stolen token did.

**How to run:** Source the environment file. `p03_new_agent a5a 60`, `p03_new_agent a5b 60`, `p03_renew_every a5a 3 2`, `p03_renew_every a5b 3 2`, `p03_history a5a`, `p03_history a5b`.

**Expected:** All four renewals HTTP 200. Agent a5a's three tokens: one distinct `sid`, never empty. The same for a5b, and a5b's `sid` is different from a5a's.

## Test Output — Container mode

### container: two agents, two renewals each, compare session ids
```
$ p03_new_agent a5a 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5a, 13:52:17Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5a/36996818800e3e7c",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=05a4cb1835f6760cf71b11503c60f002 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a5b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5b, 13:52:17Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5b/1f1b0efae77a8231",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=5d4949c91dc7adce9250063fddc6de7b | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5a 3 2
reg+3s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=05a4cb1835f6760cf71b11503c60f002 | iat=reg+3s | exp=reg+63s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+6s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=05a4cb1835f6760cf71b11503c60f002 | iat=reg+6s | exp=reg+66s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5b 3 2
reg+9s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=5d4949c91dc7adce9250063fddc6de7b | iat=reg+9s | exp=reg+69s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+12s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=5d4949c91dc7adce9250063fddc6de7b | iat=reg+12s | exp=reg+72s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_history a5a
  token 1: sid=05a4cb1835f6760cf71b11503c60f002 exp=reg+60s session_exp=reg+120s
  token 2: sid=05a4cb1835f6760cf71b11503c60f002 exp=reg+63s session_exp=reg+120s
  token 3: sid=05a4cb1835f6760cf71b11503c60f002 exp=reg+66s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+66s | every exp <= its session_exp: true
[command exit status: 0]
$ p03_history a5b
  token 1: sid=5d4949c91dc7adce9250063fddc6de7b exp=reg+60s session_exp=reg+120s
  token 2: sid=5d4949c91dc7adce9250063fddc6de7b exp=reg+69s session_exp=reg+120s
  token 3: sid=5d4949c91dc7adce9250063fddc6de7b exp=reg+72s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+72s | every exp <= its session_exp: true
[command exit status: 0]
```

### container verdict

PASS (Container) — All four renewals were HTTP 200. a5a's 3 tokens share one non-empty session id (`05a4cb18…`); a5b's 3 tokens share one non-empty session id (`5d4949c9…`), which is different from a5a's. (The helper's "reg+" times for a5b's renewals count from a5a's step order, as both agents joined in the same second; this does not affect what is checked.)


## Test Output — VPS mode

### vps: two agents, two renewals each, compare session ids
```
$ p03_new_agent a5a 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5a, 14:05:32Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5a/32aa0849471f3bf0",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=62554c141bede5a183fe28dd6badf92e | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a5b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5b, 14:05:32Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5b/0efe19f3175b96f5",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=c720f427a3b912c7f807dd25b3fd099f | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5a 3 2
reg+3s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=62554c141bede5a183fe28dd6badf92e | iat=reg+3s | exp=reg+63s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+6s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=62554c141bede5a183fe28dd6badf92e | iat=reg+6s | exp=reg+66s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5b 3 2
reg+9s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=c720f427a3b912c7f807dd25b3fd099f | iat=reg+9s | exp=reg+69s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+12s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=c720f427a3b912c7f807dd25b3fd099f | iat=reg+12s | exp=reg+72s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_history a5a
  token 1: sid=62554c141bede5a183fe28dd6badf92e exp=reg+60s session_exp=reg+120s
  token 2: sid=62554c141bede5a183fe28dd6badf92e exp=reg+63s session_exp=reg+120s
  token 3: sid=62554c141bede5a183fe28dd6badf92e exp=reg+66s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+66s | every exp <= its session_exp: true
[command exit status: 0]
$ p03_history a5b
  token 1: sid=c720f427a3b912c7f807dd25b3fd099f exp=reg+60s session_exp=reg+120s
  token 2: sid=c720f427a3b912c7f807dd25b3fd099f exp=reg+69s session_exp=reg+120s
  token 3: sid=c720f427a3b912c7f807dd25b3fd099f exp=reg+72s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+72s | every exp <= its session_exp: true
[command exit status: 0]
```

### vps verdict

PASS (VPS) — All four renewals HTTP 200. a5a: 3 tokens, one non-empty session id `62554c14…`. a5b: 3 tokens, one non-empty session id `c720f427…`, different from a5a's.


## Re-run on 87d2735 — vps mode

### vps (87d2735): two agents, two renewals each, session ids compared
```
$ p03_new_agent a5a 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5a, 14:25:15Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5a/d3e46255c5c665d7",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=35b0ef2fb8440f87b447e113f2f7f46b | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a5b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5b, 14:25:16Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5b/cf1ee6b6b67cb6a2",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=a9363f6bfc2e23aff2d0fcdaa894859d | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5a 3 2
reg+4s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=35b0ef2fb8440f87b447e113f2f7f46b | iat=reg+4s | exp=reg+64s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+7s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=35b0ef2fb8440f87b447e113f2f7f46b | iat=reg+7s | exp=reg+67s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5b 3 2
reg+9s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=a9363f6bfc2e23aff2d0fcdaa894859d | iat=reg+9s | exp=reg+69s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+12s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=a9363f6bfc2e23aff2d0fcdaa894859d | iat=reg+12s | exp=reg+72s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_history a5a
  token 1: sid=35b0ef2fb8440f87b447e113f2f7f46b exp=reg+60s session_exp=reg+120s
  token 2: sid=35b0ef2fb8440f87b447e113f2f7f46b exp=reg+64s session_exp=reg+120s
  token 3: sid=35b0ef2fb8440f87b447e113f2f7f46b exp=reg+67s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+67s | every exp <= its session_exp: true
[command exit status: 0]
$ p03_history a5b
  token 1: sid=a9363f6bfc2e23aff2d0fcdaa894859d exp=reg+60s session_exp=reg+120s
  token 2: sid=a9363f6bfc2e23aff2d0fcdaa894859d exp=reg+69s session_exp=reg+120s
  token 3: sid=a9363f6bfc2e23aff2d0fcdaa894859d exp=reg+72s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+72s | every exp <= its session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — Four renewals, all HTTP 200. a5a's three tokens share one non-empty session id (35b0ef2f…); a5b's three share another (a9363f6b…).

## Re-run on 87d2735 — container mode

### container (87d2735): two agents, two renewals each, session ids compared
```
$ p03_new_agent a5a 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5a, 14:35:19Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5a/98942b39f0d486f7",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=88b55bb3e7dd0da1621477f6adba7217 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a5b 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a5b, 14:35:19Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a5b/9fcc55aed279c38e",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=48b8a0dbfccc93f2416bc35f1aac3f90 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5a 3 2
reg+3s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=88b55bb3e7dd0da1621477f6adba7217 | iat=reg+3s | exp=reg+63s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+6s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=88b55bb3e7dd0da1621477f6adba7217 | iat=reg+6s | exp=reg+66s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a5b 3 2
reg+9s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=48b8a0dbfccc93f2416bc35f1aac3f90 | iat=reg+9s | exp=reg+69s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+12s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=48b8a0dbfccc93f2416bc35f1aac3f90 | iat=reg+12s | exp=reg+72s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_history a5a
  token 1: sid=88b55bb3e7dd0da1621477f6adba7217 exp=reg+60s session_exp=reg+120s
  token 2: sid=88b55bb3e7dd0da1621477f6adba7217 exp=reg+63s session_exp=reg+120s
  token 3: sid=88b55bb3e7dd0da1621477f6adba7217 exp=reg+66s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+66s | every exp <= its session_exp: true
[command exit status: 0]
$ p03_history a5b
  token 1: sid=48b8a0dbfccc93f2416bc35f1aac3f90 exp=reg+60s session_exp=reg+120s
  token 2: sid=48b8a0dbfccc93f2416bc35f1aac3f90 exp=reg+69s session_exp=reg+120s
  token 3: sid=48b8a0dbfccc93f2416bc35f1aac3f90 exp=reg+72s session_exp=reg+120s
  tokens: 3 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+72s | every exp <= its session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — Four renewals, all HTTP 200. a5a's three tokens share one non-empty session id (88b55bb3…); a5b's three share another (48b8a0db…).

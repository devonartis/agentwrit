# P03-S1 — An agent that keeps renewing is stopped at the limit [ACCEPTANCE] (AC-01)

**Mode:** both (Container section first, VPS section second)

**Who:** An AI agent, or someone who stole its token, renewing on a steady beat to stay in for ever. The agent's requests are sent with curl, the same requests the agent sends in production.

**What:** The agent joins with a token that lasts 60 seconds, then swaps it for a fresh one ("renews") every 20 seconds for 140 seconds, longer than the 120-second session the operator allows. Before this fix there was no end: every renewal worked, for ever.

**Why:** This is the hole itself. Before the fix, a stolen agent token renewed every few minutes was permanent access, and nobody had to notice for it to carry on. If any renewal hands out a token that lives past the session end, the limit is a label, not a control.

**How to run:** Source the environment file. `p03_new_agent a1 60` (the app invites the agent, the agent joins with a 60-second token). `p03_renew_every a1 20 7` (the agent renews 7 times, 20 seconds apart). `p03_history a1` lists the session facts of every token the agent held. Times are shown as "reg+N s", seconds after the agent joined.

**Expected:** Joining: HTTP 200, `expires_in` 60, a session id (`sid`), session end `reg+120s`. Renewals at about reg+20 and reg+40 s: HTTP 200, each token living 60 s. At about reg+60 s: HTTP 200 but the token ends exactly at the session end (reg+120 s). From then on every renewal is refused: HTTP 403 "session limit reached; register again" while the token still lives, HTTP 401 once it has ended. History: one `sid` for all tokens, every token ends at or before the session end, latest end reg+120 s. **Fail** if any renewal succeeds after the session end or any token ends after reg+120 s.

## Test Output — Container mode

### container: agent joins, renews every 20 s for 140 s
```
$ p03_new_agent a1 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a1, 13:47:29Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a1/c27ad8d72f0eab51",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=1327184368c83dc32577947375ad02db | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a1 20 7
reg+20s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=1327184368c83dc32577947375ad02db | iat=reg+20s | exp=reg+80s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+40s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=1327184368c83dc32577947375ad02db | iat=reg+40s | exp=reg+100s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+60s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=1327184368c83dc32577947375ad02db | iat=reg+60s | exp=reg+120s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+80s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+100s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+120s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+140s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
$ p03_history a1
  token 1: sid=1327184368c83dc32577947375ad02db exp=reg+60s session_exp=reg+120s
  token 2: sid=1327184368c83dc32577947375ad02db exp=reg+80s session_exp=reg+120s
  token 3: sid=1327184368c83dc32577947375ad02db exp=reg+100s session_exp=reg+120s
  token 4: sid=1327184368c83dc32577947375ad02db exp=reg+120s session_exp=reg+120s
  tokens: 4 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+120s | every exp <= its session_exp: true
[command exit status: 0]
```

### container verdict

PASS (Container) — The agent joined with a 60 s token, a session id and session end reg+120 s. Renewals at reg+20, +40 and +60 s were HTTP 200; the third one's token ends exactly at reg+120 s, the session end. Every renewal after that was refused: HTTP 403 "session limit reached; register again" at reg+80, +100 and +120 s (the token still lived; at reg+120 s it is in its last second), and HTTP 401 at reg+140 s once it had ended. History: 4 tokens, one session id, latest end reg+120 s, every token ends at or before the session end. No renewal succeeded after the end and no token outlived reg+120 s. (Before the fix all seven renewals succeeded.)


## Test Output — VPS mode

### vps: agent joins, renews every 20 s for 140 s
```
$ p03_new_agent a1 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a1, 14:00:47Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a1/1d0553a15d5b5585",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=2184f4173f693f5c1217120c1a3d454d | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a1 20 7
reg+20s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=2184f4173f693f5c1217120c1a3d454d | iat=reg+20s | exp=reg+80s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+40s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=2184f4173f693f5c1217120c1a3d454d | iat=reg+40s | exp=reg+100s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+60s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=2184f4173f693f5c1217120c1a3d454d | iat=reg+60s | exp=reg+120s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+80s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+101s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+121s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
reg+141s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
$ p03_history a1
  token 1: sid=2184f4173f693f5c1217120c1a3d454d exp=reg+60s session_exp=reg+120s
  token 2: sid=2184f4173f693f5c1217120c1a3d454d exp=reg+80s session_exp=reg+120s
  token 3: sid=2184f4173f693f5c1217120c1a3d454d exp=reg+100s session_exp=reg+120s
  token 4: sid=2184f4173f693f5c1217120c1a3d454d exp=reg+120s session_exp=reg+120s
  tokens: 4 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+120s | every exp <= its session_exp: true
[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same result on the bare binary. Joined with a 60 s token, session end reg+120 s. Renewals at reg+20, +40, +60 s were HTTP 200, the third ending exactly at reg+120 s. Then HTTP 403 "session limit reached; register again" at reg+80 and +101 s, and HTTP 401 at reg+121 and +141 s (the beat slipped one second, so the third refusal landed just after the end instead of in its last second, which the story allows). History: 4 tokens, one session id, latest end reg+120 s, every token within the session end.


## Re-run on 87d2735 — vps mode

### vps (87d2735): agent joins with 60 s token and renews every 20 s for 140 s
```
$ p03_new_agent a1 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a1, 14:20:33Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a1/397c2b08f0fc0a53",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=4760819a5c45e0dbd2aee277d59790ef | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a1 20 7
reg+20s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=4760819a5c45e0dbd2aee277d59790ef | iat=reg+20s | exp=reg+80s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+40s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=4760819a5c45e0dbd2aee277d59790ef | iat=reg+40s | exp=reg+100s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+60s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=4760819a5c45e0dbd2aee277d59790ef | iat=reg+60s | exp=reg+120s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+80s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+100s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+120s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+140s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
$ p03_history a1
  token 1: sid=4760819a5c45e0dbd2aee277d59790ef exp=reg+60s session_exp=reg+120s
  token 2: sid=4760819a5c45e0dbd2aee277d59790ef exp=reg+80s session_exp=reg+120s
  token 3: sid=4760819a5c45e0dbd2aee277d59790ef exp=reg+100s session_exp=reg+120s
  token 4: sid=4760819a5c45e0dbd2aee277d59790ef exp=reg+120s session_exp=reg+120s
  tokens: 4 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+120s | every exp <= its session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — First token 60 s with a session id and session end reg+120 s. Renewals at reg+20 and +40 s returned 60 s tokens (ending reg+80, +100 s); at reg+60 s the token ends exactly at reg+120 s. Every later renewal was refused: HTTP 403 "session limit reached; register again" at reg+80, +100 and +120 s, HTTP 401 at reg+140 s. All four tokens share one session id and none ends after reg+120 s.

## Re-run on 87d2735 — container mode

### container (87d2735): agent joins with 60 s token and renews every 20 s for 140 s
```
$ p03_new_agent a1 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a1, 14:30:41Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a1/5cb3bc0c0a5bbf9c",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=c2b69f5b5298e7c40d7560fee10369fe | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ p03_renew_every a1 20 7
reg+20s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=c2b69f5b5298e7c40d7560fee10369fe | iat=reg+20s | exp=reg+80s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+40s  POST /v1/token/renew -> HTTP 200, expires_in=60
  sid=c2b69f5b5298e7c40d7560fee10369fe | iat=reg+40s | exp=reg+100s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
reg+61s  POST /v1/token/renew -> HTTP 200, expires_in=59
  sid=c2b69f5b5298e7c40d7560fee10369fe | iat=reg+61s | exp=reg+120s | session_exp=reg+120s | lifetime=59s | exp<=session_exp: true
reg+81s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+101s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
reg+121s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
reg+141s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
$ p03_history a1
  token 1: sid=c2b69f5b5298e7c40d7560fee10369fe exp=reg+60s session_exp=reg+120s
  token 2: sid=c2b69f5b5298e7c40d7560fee10369fe exp=reg+80s session_exp=reg+120s
  token 3: sid=c2b69f5b5298e7c40d7560fee10369fe exp=reg+100s session_exp=reg+120s
  token 4: sid=c2b69f5b5298e7c40d7560fee10369fe exp=reg+120s session_exp=reg+120s
  tokens: 4 | distinct sids: 1 | every sid non-empty: true | latest exp: reg+120s | every exp <= its session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — First token 60 s with a session id and end reg+120 s. Renewals at reg+20 and +40 s returned 60 s tokens (ending reg+80, +100 s); at reg+61 s the token was 59 s, ending exactly at reg+120 s. Refused after that: HTTP 403 "session limit reached; register again" at reg+81 and +101 s, HTTP 401 at reg+121 and +141 s. All four tokens share one session id and none ends after reg+120 s.

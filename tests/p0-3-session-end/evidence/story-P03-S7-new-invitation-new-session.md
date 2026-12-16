# P03-S7 — The app gives the agent a new launch token and a new session starts [ACCEPTANCE] (AC-11)

**Mode:** both (Container section first, VPS section second) · **Needs:** P03-S3 (a2's session has ended)

**Who:** A developer whose agent's honest long task outlasted its session; the app issues a new invitation and the agent joins again. Both use curl, as in production.

**What:** Agent a2 was refused in P03-S3. Its app makes a new invitation and the agent joins again (recorded as a7).

**Why:** The fix must not leave honest long work stranded: the supported way to carry on is a new session, with the app's permission. If this failed, operators would raise the limit to hours to avoid outages, which would undo the fix.

**How to run:** Source the environment file. `p03_claims a2` (the old session's facts), then `p03_new_agent a7 60`.

**Expected:** The new registration succeeds (HTTP 200). Its `sid` differs from a2's, and its session end is reg+120 s counted from a7's own registration (a new, later end). a7's agent id also differs from a2's.

## Test Output — Container mode

### container: a2's session over; the app invites again and the agent joins as a7
```
$ p03_claims a2
  sid=2363bac2272500693b3c239adb799af7 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
$ p03_agent_id a2
spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c
[command exit status: 0]
$ p03_new_agent a7 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a7, 13:52:48Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a7/43d4bd4cbdfee420",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=0eb9fb090303d86932c553e67af9eb89 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ echo "a2 session end (unix): $(p03_payload "$P03_WORK/tokens/a2.token" | jq .session_exp)  a7 session end (unix): $(p03_payload "$P03_WORK/tokens/a7.token" | jq .session_exp)"
a2 session end (unix): 1797429118  a7 session end (unix): 1797429288
[command exit status: 0]
```

### container verdict

PASS (Container) — With a2's session over (ended reg+120 s, refused in P03-S3), the app made a new invitation (HTTP 201) and the agent joined again (HTTP 200). The new session id `0eb9fb09…` differs from a2's `2363bac2…`; the new session end is reg+120 s counted from a7's own joining, 170 seconds later in clock time than a2's (1797429288 vs 1797429118). The agent id differs too. Honest long work can carry on through a new invitation.


## Test Output — VPS mode

### vps: a2's session over; the app invites again and the agent joins as a7
```
$ p03_claims a2
  sid=0d41fcac8b31c31cfb10e3670d3646a5 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
$ p03_agent_id a2
spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8
[command exit status: 0]
$ p03_new_agent a7 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a7, 14:06:00Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a7/3f65dfc7c0fe6870",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=0292ecfac613f84f458717a1d588e448 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ echo "a2 session end (unix): $(p03_payload "$P03_WORK/tokens/a2.token" | jq .session_exp)  a7 session end (unix): $(p03_payload "$P03_WORK/tokens/a7.token" | jq .session_exp)"
a2 session end (unix): 1797429915  a7 session end (unix): 1797430080
[command exit status: 0]
```

### vps verdict

PASS (VPS) — New invitation HTTP 201, new registration HTTP 200. New session id `0292ecfa…` differs from a2's `0d41fcac…`; the new session end is reg+120 s from a7's own joining, 165 s later in clock time than a2's (1797430080 vs 1797429915). New agent id.


## Re-run on 87d2735 — vps mode

### vps (87d2735): new invitation after the session end (a7); last command compares agent ids
```
$ p03_claims a2
  sid=74e85838f1d9b59d97f5b1970ed21c06 | iat=reg+101s | exp=reg+120s | session_exp=reg+120s | lifetime=19s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a7 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a7, 14:25:38Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a7/420585818bc79585",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=c3c64d28bf39487d90483bacc067c3f2 | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ jq -r .agent_id "$P03_WORK/agents/a2.json" "$P03_WORK/agents/a7.json"
spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577
spiffe://agentwrit.local/agent/p03-orch/p03-task-a7/420585818bc79585
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — After a2's session ended, a7 registered (HTTP 200) with a new session id (c3c64d28…, a2's is 74e85838…), its own session end reg+120 s counted from 14:25:38Z (a2 registered 14:23:05Z, so a later end), and a new agent id.

## Re-run on 87d2735 — container mode

### container (87d2735): new invitation after the session end (a7); last command compares agent ids
```
$ p03_claims a2
  sid=3c8240b903395e652af3a9fb5e05bc01 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
$ p03_new_agent a7 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a7, 14:35:33Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a7/26e30f9decc46c4c",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=7cf0474f7c150b9e2d9f6122f90441ef | iat=reg+0s | exp=reg+60s | session_exp=reg+120s | lifetime=60s | exp<=session_exp: true
[command exit status: 0]
$ jq -r .agent_id "$P03_WORK/agents/a2.json" "$P03_WORK/agents/a7.json"
spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1
spiffe://agentwrit.local/agent/p03-orch/p03-task-a7/26e30f9decc46c4c
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — After a2's session ended, a7 registered (HTTP 200) with a new session id (7cf0474f…, a2's is 3c8240b9…), its own session end reg+120 s counted from 14:35:33Z (a2 registered 14:33:06Z, so a later end), and a new agent id.

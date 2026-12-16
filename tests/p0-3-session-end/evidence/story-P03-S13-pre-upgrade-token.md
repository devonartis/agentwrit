# P03-S13 — A token from before the upgrade cannot be renewed, and still works until it ends [ACCEPTANCE] (beyond AC-01..12, plan D-F)

**Mode:** both (Container section first, VPS section second)

**Who:** An AI agent that joined on the previous version of the broker and is still running when the operator upgrades (agent requests are curl), and the operator who upgrades the broker and reads the audit trail with `awrit`.

**What:** The operator runs the previous version (the `develop` commit this fix was cut from); an agent joins, and its token has no session end in it. The operator upgrades in place (same database and signing key); the agent tries to renew.

**Why:** A token from before the upgrade has no end written in it. If the new broker renewed it, every agent running at upgrade time would keep the old unlimited renewal: the hole would survive the fix. If the refusal also cancelled the token, the upgrade would cut running work off mid-task instead of letting it finish its current token.

**How to run:** Source the environment file. Build the previous version (recorded commit), `p03_broker prev 120`, `p03_new_agent a13 60`, `p03_broker new 120` (upgrade in place), `p03_valid a13`, `p03_renew a13`, `p03_valid a13`, then the operator lists `token_renewal_failed` for a13 with `awrit`, and the current version is left running.

**Expected:** The agent joins on the old version with no `sid` and no session end. After the upgrade its token is still valid. The renewal is refused with HTTP 401, detail "token renewal failed". The token is still valid afterwards (all within its 60 seconds). The operator sees a `token_renewal_failed` entry, outcome `denied`, for a13, whose detail says the token has no session.

## Test Output — Container mode

### container: step 1: build the previous version (develop commit this fix was cut from)
```
$ echo "P03_PREV_COMMIT=$P03_PREV_COMMIT"
P03_PREV_COMMIT=22fcc67
[command exit status: 0]
$ bash "$SP/build_prev.sh"
previous source exported from commit 22fcc67 (Merge pull request #119 from <owner>/fix/bp-a8-launch-token-reuse-audit)
built ./bin/broker-prev
built image agentwrit-broker:p03prev (2989ea886941)
previous source mentions AA_MAX_SESSION_TTL: no (pre-fix)
[command exit status: 0]
```

### container: steps 2-9: agent joins on the old version, operator upgrades in place, agent tries to renew
```
$ p03_broker prev 120
broker version: prev, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ docker inspect p03test-broker-1 --format "running image: {{.Config.Image}}"
running image: agentwrit-broker:p03prev
[command exit status: 0]
$ p03_new_agent a13 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a13, 14:00:19Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/952c55a6c408dcf9",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=(none) | iat=reg+0s | exp=reg+60s | session_exp=(none) | lifetime=60s | exp<=session_exp: n/a
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ docker inspect p03test-broker-1 --format "running image: {{.Config.Image}}"
running image: p03test-broker
[command exit status: 0]
$ p03_valid a13
reg+0s  a13 current token: valid=true
[command exit status: 0]
$ p03_renew a13
reg+0s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token renewal failed"}
[command exit status: 0]
$ p03_valid a13
reg+0s  a13 current token: valid=true
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)"
ID          TIMESTAMP                       EVENT TYPE            AGENT ID                                                               OUTCOME  DETAIL
evt-000083  2026-12-16T14:00:19.724591971Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/952c55a6c408dcf9  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)" | jq -r ".events[] | [.event_type, .outcome, .detail] | @tsv"
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/952c55a6c408dcf9: token has no session (issued before the session limit)
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

### container verdict

PASS (Container) — The previous version (develop 22fcc67, no session limit in its source) ran as image `agentwrit-broker:p03prev`; the agent joined on it and its token has no session id and no session end. The operator upgraded in place (same volume; running image now `p03test-broker`, built from 49e90c2). The old token was still valid; its renewal was refused with HTTP 401 "token renewal failed"; it was still valid afterwards (not cancelled; all within its first second, well inside its 60 s). The operator sees one `token_renewal_failed` entry, outcome `denied`, for a13, whose detail says "token has no session (issued before the session limit)". The current version was left running.


## Re-run on 87d2735 — container mode

### container (87d2735): step 1: build the previous version (exported with git archive)
```
$ echo "P03_PREV_COMMIT=$P03_PREV_COMMIT"
P03_PREV_COMMIT=22fcc67
[command exit status: 0]
$ bash "$SP/r/build_prev.sh"
previous source exported from commit 22fcc67 (Merge pull request #119 from <owner>/fix/bp-a8-launch-token-reuse-audit)
built ./bin/broker-prev
built image agentwrit-broker:p03prev (5fe723f506de)
previous source mentions AA_MAX_SESSION_TTL: no (pre-fix)
[command exit status: 0]
```

### container (87d2735): steps 2-9: agent joins on the old version, operator upgrades in place, agent tries to renew
```
$ p03_broker prev 120
broker version: prev, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ docker inspect p03test-broker-1 --format "running image: {{.Config.Image}}"
running image: agentwrit-broker:p03prev
[command exit status: 0]
$ p03_new_agent a13 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a13, 14:42:14Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/a27987fe82d9c439",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=(none) | iat=reg+0s | exp=reg+60s | session_exp=(none) | lifetime=60s | exp<=session_exp: n/a
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ docker inspect p03test-broker-1 --format "running image: {{.Config.Image}}"
running image: p03test-broker
[command exit status: 0]
$ p03_valid a13
reg+1s  a13 current token: valid=true
[command exit status: 0]
$ p03_renew a13
reg+1s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token renewal failed"}
[command exit status: 0]
$ p03_valid a13
reg+1s  a13 current token: valid=true
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)"
ID          TIMESTAMP                       EVENT TYPE            AGENT ID                                                               OUTCOME  DETAIL
evt-000083  2026-12-16T14:42:15.965764052Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/a27987fe82d9c439  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)" | jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv'
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/a27987fe82d9c439: token has no session (issued before the session limit)
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — The previous version (22fcc67, no session limit in its source) ran as image `agentwrit-broker:p03prev`; a13's token had no session id and no session end. After the upgrade in place (running image `p03test-broker`, built from 87d2735) the token was still valid, its renewal was refused with HTTP 401 "token renewal failed", and it stayed valid. The audit entry (evt-000083, `denied`) says "token has no session (issued before the session limit)". The current version was left running.

## Re-run on 87d2735 — vps mode

### vps (87d2735): step 1: previous version
```
$ echo "P03_PREV_COMMIT=$P03_PREV_COMMIT (./bin/broker-prev as built from it in this run's container section)"
P03_PREV_COMMIT=22fcc67 (./bin/broker-prev as built from it in this run's container section)
[command exit status: 0]
$ ls -l bin/broker-prev bin/broker | awk '{print $6, $7, $8, $9}'
Dec 16 09:20 bin/broker
Dec 16 09:42 bin/broker-prev
[command exit status: 0]
```

### vps (87d2735): steps 2-9: agent joins on the old version, operator upgrades in place, agent tries to renew
```
$ p03_broker prev 120
broker version: prev, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_new_agent a13 60
App: POST /v1/app/launch-tokens (max_ttl=60) -> HTTP 201
Agent: POST /v1/register -> HTTP 200 (agent a13, 14:44:45Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/e35cde73979cc788",
  "access_token": "<redacted>",
  "expires_in": 60
}

  sid=(none) | iat=reg+0s | exp=reg+60s | session_exp=(none) | lifetime=60s | exp<=session_exp: n/a
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_valid a13
reg+2s  a13 current token: valid=true
[command exit status: 0]
$ p03_renew a13
reg+2s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token renewal failed"}
[command exit status: 0]
$ p03_valid a13
reg+2s  a13 current token: valid=true
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)"
ID          TIMESTAMP                    EVENT TYPE            AGENT ID                                                               OUTCOME  DETAIL
evt-000027  2026-12-16T14:44:47.529765Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/e35cde73979cc788  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)" | jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv'
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a13/e35cde73979cc788: token has no session (issued before the session limit)
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — a13 joined on `./bin/broker-prev` (22fcc67) with no session id or end. After the upgrade in place the token was still valid, renewal was refused with HTTP 401 "token renewal failed", and it stayed valid. The audit entry (evt-000027, `denied`) says "token has no session (issued before the session limit)". The current version was left running.

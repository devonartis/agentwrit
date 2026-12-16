# A8-S1 — A second use of an invitation is refused and written to the log [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app invites one agent. Then a second party, holding a copy of the same invitation (taken from a log, a build setting or a process listing), tries to join with it a few seconds later. The operator then checks the audit log.

**What:** An AI agent joins AgentWrit with a one-time invitation (a "launch token") that its app creates. The first agent joins. The second presents the same invitation while it is still within its 30 seconds. Before this fix the broker refused the second attempt but wrote nothing down; now it must write one security entry naming the app.

**Why:** A copied invitation being tried is the clearest sign that it leaked. Before this fix the refusal was silent: the attacker learned nothing was watching, and the operator never knew an invitation had escaped. If this story fails, a stolen invitation can be tried with no trace.

**How to run:** Source the environment file. The app signs in and asks for an invitation (curl). We emulate what an agent does in production: fetch a challenge, sign it with a fresh key, present it with the invitation (curl, through the `a8_register_agent` helper). We do that twice with the same invitation and two different keys, as a thief would. Then the operator counts and lists the reuse entries with `awrit`.

**Expected:** The invitation is created (HTTP 201). The first agent joins (HTTP 200, an agent id). The second is refused with HTTP 401 and the same message as before the fix ("launch token: launch token already consumed"). The operator now sees exactly 1 `launch_token_reused` entry, outcome `denied`, with no agent id, naming the app from PC2 and the time the invitation was first used (within a second or two of the first agent joining).

## Test Output — Container mode

### container: app makes an invitation, two agents present it, operator reads the log
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:55:59Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:56:29Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1a
POST /v1/register -> HTTP 200 (sent 2026-12-16T12:55:59Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/5c51e33254825f34",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:55:59Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "49c1b856702ced2e"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 1
[command exit status: 0]
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T12:55:59.987348629Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, event_type, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T12:55:59.987348629Z","event_type":"launch_token_reused","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:55:59Z"}
[command exit status: 0]
```

### container verdict

PASS (Container) — The invitation was created (HTTP 201). The first agent joined (HTTP 200, agent a8-task-s1a). The second agent, same invitation and a new key, was refused with HTTP 401 "launch token: launch token already consumed", the unchanged answer. The operator's count went from 0 to 1, and that one entry is launch_token_reused, outcome denied, no agent id, detail "launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:55:59Z": the app from PC2, first used in the same second the first agent joined. Tester note: the `jq` line is an extra view of the same entry, because the awrit table cuts the detail column short.

## Test Output — VPS mode

### vps: app makes an invitation, two agents present it, operator reads the log
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:58:16Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:58:46Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1a
POST /v1/register -> HTTP 200 (sent 2026-12-16T12:58:16Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/566bc83d37ffca4d",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:58:16Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "7e6e0c5a9a47adf8"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 1
[command exit status: 0]
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T12:58:16.221689Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, event_type, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T12:58:16.221689Z","event_type":"launch_token_reused","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:16Z"}
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The invitation was created (HTTP 201). The first agent joined (HTTP 200, agent a8-task-s1a). The second agent, same invitation and a new key, was refused with HTTP 401 "launch token: launch token already consumed", the unchanged answer. The count went from 0 to 1; the entry is launch_token_reused, outcome denied, no agent id, detail "launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:16Z": this mode's app from PC2, first used in the same second the first agent joined.

---

# Run on f244dba

The banner at the top of this file applies unchanged. With f244dba the entry's detail also ends with `suppressed=<n>`, the number of attempts with this invitation that were counted but not written since its last entry; for a first reuse that is 0.

## Test Output — Container mode (f244dba)

### container (f244dba): app makes an invitation, two agents present it, operator reads the log
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:09:47Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:10:17Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1a
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:09:47Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/c28d96b638bec4f8",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:09:47Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "f8072c1a7c1ee4f4"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 1
[command exit status: 0]
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T13:09:47.592439929Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-7bd65c first...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, event_type, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:09:47.592439929Z","event_type":"launch_token_reused","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:47Z suppressed=0"}
[command exit status: 0]
```

### container (f244dba) verdict

PASS (Container, f244dba) — Invitation created (HTTP 201); first agent joined (HTTP 200); second agent refused with HTTP 401 "launch token: launch token already consumed", unchanged. Count 0 to 1; the entry is denied, no agent id, detail "launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:47Z suppressed=0": this run's app, first used in the second the first agent joined.

## Test Output — VPS mode (f244dba)

### vps (f244dba): app makes an invitation, two agents present it, operator reads the log
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:12:25Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:12:55Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1a
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:12:25Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/7c4d5f9c4da71cdb",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:12:25Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "eca318bdcfa44ea7"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 1
[command exit status: 0]
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T13:12:25.678788Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-8da63f first...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, event_type, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:12:25.678788Z","event_type":"launch_token_reused","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:25Z suppressed=0"}
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — Invitation created (HTTP 201); first agent joined (HTTP 200); second refused with HTTP 401 "launch token: launch token already consumed", unchanged. Count 0 to 1; the entry is denied, no agent id, "launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:25Z suppressed=0".

---

# Run on c897d4f

The banner at the top of this file applies unchanged. On c897d4f only PC2, S1 and S7 are run; S1 runs as written.

## Test Output — Container mode (c897d4f)

### container (c897d4f): app makes an invitation, two agents present it, operator reads the log
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:20:29Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:20:59Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1a
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:20:29Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/058971202236c4e0",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:20:29Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "3ac7b650db28dd88"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 1
[command exit status: 0]
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T13:20:29.197587461Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-bf6538 first...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, event_type, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:20:29.197587461Z","event_type":"launch_token_reused","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-bf6538 first_used_at=2026-12-16T13:20:29Z suppressed=0"}
[command exit status: 0]
```

### container (c897d4f) verdict

PASS (Container, c897d4f) — Invitation created (HTTP 201); first agent joined (HTTP 200); second refused with HTTP 401 "launch token: launch token already consumed", unchanged. Count 0 to 1; entry denied, no agent id, "launch token reuse refused app_id=app-a8-app-bf6538 first_used_at=2026-12-16T13:20:29Z suppressed=0".

## Test Output — VPS mode (c897d4f)

### vps (c897d4f): app makes an invitation, two agents present it, operator reads the log
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:22:04Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:22:34Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1a
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:22:04Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/c8dfe4edbb4e4f4f",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s1b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:22:04Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "b35a51120e3c0051"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 1
[command exit status: 0]
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T13:22:04.468612Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-9050a4 first...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, event_type, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:22:04.468612Z","event_type":"launch_token_reused","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-9050a4 first_used_at=2026-12-16T13:22:04Z suppressed=0"}
[command exit status: 0]
```

### vps (c897d4f) verdict

PASS (VPS, c897d4f) — Invitation created (HTTP 201); first agent joined (HTTP 200); second refused with HTTP 401 "launch token: launch token already consumed", unchanged. Count 0 to 1; entry denied, no agent id, "launch token reuse refused app_id=app-a8-app-9050a4 first_used_at=2026-12-16T13:22:04Z suppressed=0".

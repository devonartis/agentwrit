# A8-S2 — A late reuse, after the invitation ran out, is still logged as reuse [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app invites an agent with a 5-second invitation and the agent joins. A second party finds the invitation later (in a log, say) and tries it after it has run out. The operator then counts reuse entries.

**What:** The first agent joins at once; the second presents the same invitation 7 seconds later, when it has expired. The broker answers "expired", as before, but must still record that an already-used invitation was tried again.

**Why:** Invitations live at most 30 seconds, so a thief who copies one from a log usually tries it after it has run out. The broker answers "expired" in that case. If only the "already used" answer were logged, most real leaks would still go unseen.

**How to run:** Source the environment file. The app signs in and asks for a 5-second invitation (curl). We emulate the first agent joining at once, wait 7 seconds, then emulate a second agent with a new key presenting the same invitation (curl, through `a8_register_agent`). The operator counts reuse entries with `awrit`.

**Expected:** The invitation is created (HTTP 201). The first agent joins (HTTP 200). The late attempt is refused with HTTP 401 "launch token: launch token expired", the same answer as before the fix. The operator now sees 2 `launch_token_reused` entries (one more than after S1).

## Test Output — Container mode

### container: 5-second invitation, used once, tried again 7 seconds later
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-late","allowed_scope":["read:data:*"],"ttl":5}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:56:13Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:56:18Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2a
POST /v1/register -> HTTP 200 (sent 2026-12-16T12:56:13Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/09d075a6fe6e573d",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ sleep 7
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:56:20Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "990bbc2ff2314b23"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T12:55:59.987348629Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:55:59Z"}
{"timestamp":"2026-12-16T12:56:20.39613593Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:56:13Z"}
[command exit status: 0]
```

### container verdict

PASS (Container) — The 5-second invitation was created (HTTP 201, expires 12:56:18) and the first agent joined at 12:56:13 (HTTP 200). Seven seconds later, after it had run out, a second agent with a new key was refused with HTTP 401 "launch token: launch token expired", the unchanged answer. The count went from 1 to 2; the new entry is denied, no agent id, names app-a8-app-314056 and first_used_at=2026-12-16T12:56:13Z, the second the first agent joined. A late reuse of a used invitation is now visible.

## Test Output — VPS mode

### vps: 5-second invitation, used once, tried again 7 seconds later
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-late","allowed_scope":["read:data:*"],"ttl":5}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:58:27Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:58:32Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2a
POST /v1/register -> HTTP 200 (sent 2026-12-16T12:58:27Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/62735d46130289dd",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ sleep 7
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:58:34Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "cfd20b65f26cba20"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T12:58:16.221689Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:16Z"}
{"timestamp":"2026-12-16T12:58:34.198119Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:27Z"}
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The 5-second invitation was created (HTTP 201, expires 12:58:32) and the first agent joined at 12:58:27 (HTTP 200). Seven seconds later, after it had run out, a second agent was refused with HTTP 401 "launch token: launch token expired", the unchanged answer. The count went from 1 to 2; the new entry is denied, no agent id, names app-a8-app-b092d7 and first_used_at=2026-12-16T12:58:27Z, the second the first agent joined.

---

# Run on f244dba

The banner at the top of this file applies unchanged (expected count after this story: 2).

## Test Output — Container mode (f244dba)

### container (f244dba): 5-second invitation, used once, tried again 7 seconds later
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-late","allowed_scope":["read:data:*"],"ttl":5}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:09:52Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:09:57Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2a
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:09:52Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/d901c75c64262273",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ sleep 7
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:09:59Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "ca530fd08001817a"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:09:47.592439929Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:47Z suppressed=0"}
{"timestamp":"2026-12-16T13:09:59.20494717Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:52Z suppressed=0"}
[command exit status: 0]
```

### container (f244dba) verdict

PASS (Container, f244dba) — 5-second invitation created (HTTP 201), first agent joined at 13:09:52 (HTTP 200); 7 seconds later a second agent was refused with HTTP 401 "launch token: launch token expired", unchanged. Count 1 to 2; the new entry is denied, no agent id, app-a8-app-7bd65c, first_used_at=2026-12-16T13:09:52Z suppressed=0.

## Test Output — VPS mode (f244dba)

### vps (f244dba): 5-second invitation, used once, tried again 7 seconds later
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-late","allowed_scope":["read:data:*"],"ttl":5}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:12:29Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:12:34Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2a
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:12:29Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/31cc3e27f17143b4",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ sleep 7
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s2b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:12:36Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "52b097c3d2dcbe2b"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:12:25.678788Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:25Z suppressed=0"}
{"timestamp":"2026-12-16T13:12:36.935917Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:29Z suppressed=0"}
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — 5-second invitation created (HTTP 201), first agent joined at 13:12:29 (HTTP 200); 7 seconds later a second agent was refused with HTTP 401 "launch token: launch token expired", unchanged. Count 1 to 2; new entry denied, no agent id, app-a8-app-8da63f, first_used_at=2026-12-16T13:12:29Z suppressed=0.

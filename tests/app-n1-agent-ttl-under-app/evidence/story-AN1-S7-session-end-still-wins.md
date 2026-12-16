# AN1-S7 — A long app limit still stops at the session end [ACCEPTANCE]

Who: The app "an1-long", whose operator allows two-hour tokens; the agent joining is acted out with curl.

What: The app asks for an invitation at its full limit (7200 seconds) and an agent joins. The broker runs with the shipped session end of one hour.

Why: The app's limit is a ceiling, not a promise: the session end must still win. If a long app limit lifted the agent past it, the earlier session-end fix would be undone for every trusted app.

How to run: Source the environment file and run the commands below.

Expected: The invitation is accepted with 7200. The agent's token lasts at most 3600 seconds, ending exactly at the session end, never 7200.

## Container mode

```
$ an1_app_login an1-long
App an1-long: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=7200)
```

```
$ an1_launch an1-long '{"agent_name":"an1-long","allowed_scope":["read:data:*"],"max_ttl":7200}'
App an1-long: POST /v1/app/launch-tokens {"agent_name":"an1-long","allowed_scope":["read:data:*"],"max_ttl":7200} -> HTTP 201 (sent 2026-12-16T16:42:32Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:43:02Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 7200
  }
}

```

```
$ an1_register s7
Agent s7: POST /v1/register -> HTTP 200 (expires_in=3600)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s7/a78d2ee49f069966",
  "access_token": "<redacted>",
  "expires_in": 3600
}

  token lifetime (exp - iat) = 3600 s, session_exp - iat = 3600 s
```

### Verdict

PASS - The 7200-second invitation was accepted, and the agent's token lasted exactly 3600 seconds, the session end (exp - iat = session_exp - iat = 3600), not 7200.

## Bare binary (VPS) mode

```
$ an1_app_login an1-long
App an1-long: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=7200)
```

```
$ an1_launch an1-long '{"agent_name":"an1-long","allowed_scope":["read:data:*"],"max_ttl":7200}'
App an1-long: POST /v1/app/launch-tokens {"agent_name":"an1-long","allowed_scope":["read:data:*"],"max_ttl":7200} -> HTTP 201 (sent 2026-12-16T16:44:06Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:44:36Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 7200
  }
}

```

```
$ an1_register s7
Agent s7: POST /v1/register -> HTTP 200 (expires_in=3600)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s7/c48657ef539ba31c",
  "access_token": "<redacted>",
  "expires_in": 3600
}

  token lifetime (exp - iat) = 3600 s, session_exp - iat = 3600 s
```

### Verdict

PASS - Bare broker: 7200 accepted, agent token exactly 3600 s, ending at the session end.

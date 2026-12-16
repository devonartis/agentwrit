# AN1-S3 — When the app does not say, the agent's token is cut to the app's limit [ACCEPTANCE]

Who: A developer who writes the shortest request (no lifetime at all), first for the 60-second app, then for the app with the normal lifetime.

What: Each app asks for an invitation without saying how long the agent's token may last, and an agent joins with it.

Why: Leaving the field out must not be a way around the limit: the usual default (300 seconds) is five times what "an1-short" allows. For an ordinary app nothing may change.

How to run: Source the environment file and run the commands below.

Expected: The 60-second app's invitation says 60 (not 300) and its agent's token lasts 60 seconds. The ordinary app (30-minute sign-in) still gets 300 seconds.

## Container mode

```
$ an1_app_login an1-short
App an1-short: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=60)
```

```
$ an1_launch an1-short '{"agent_name":"an1-default-short","allowed_scope":["read:data:*"]}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-default-short","allowed_scope":["read:data:*"]} -> HTTP 201 (sent 2026-12-16T16:41:04Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:41:35Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 60
  }
}

```

```
$ an1_register s3a
Agent s3a: POST /v1/register -> HTTP 200 (expires_in=60)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s3a/f776e034408295c2",
  "access_token": "<redacted>",
  "expires_in": 60
}

  token lifetime (exp - iat) = 60 s, session_exp - iat = 3600 s
```

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=1800)
```

```
$ an1_launch an1-std '{"agent_name":"an1-default-std","allowed_scope":["read:data:*"]}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-default-std","allowed_scope":["read:data:*"]} -> HTTP 201 (sent 2026-12-16T16:41:05Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:41:35Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

```

```
$ an1_register s3b
Agent s3b: POST /v1/register -> HTTP 200 (expires_in=300)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s3b/ef322e20338994bf",
  "access_token": "<redacted>",
  "expires_in": 300
}

  token lifetime (exp - iat) = 300 s, session_exp - iat = 3600 s
```

### Verdict

PASS - With no lifetime given, the 60-second app's invitation was cut to 60 and the agent's token lasted 60 seconds; the ordinary app kept the default of 300 seconds.

## Bare binary (VPS) mode

```
$ an1_app_login an1-short
App an1-short: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=60)
```

```
$ an1_launch an1-short '{"agent_name":"an1-default-short","allowed_scope":["read:data:*"]}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-default-short","allowed_scope":["read:data:*"]} -> HTTP 201 (sent 2026-12-16T16:42:52Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:43:22Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 60
  }
}

```

```
$ an1_register s3a
Agent s3a: POST /v1/register -> HTTP 200 (expires_in=60)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s3a/0f04260c46e01cd8",
  "access_token": "<redacted>",
  "expires_in": 60
}

  token lifetime (exp - iat) = 60 s, session_exp - iat = 3600 s
```

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=1800)
```

```
$ an1_launch an1-std '{"agent_name":"an1-default-std","allowed_scope":["read:data:*"]}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-default-std","allowed_scope":["read:data:*"]} -> HTTP 201 (sent 2026-12-16T16:42:52Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:43:22Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

```

```
$ an1_register s3b
Agent s3b: POST /v1/register -> HTTP 200 (expires_in=300)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s3b/44b2b938731f4f2c",
  "access_token": "<redacted>",
  "expires_in": 300
}

  token lifetime (exp - iat) = 300 s, session_exp - iat = 3600 s
```

### Verdict

PASS - Bare broker: omitted lifetime cut to 60 for the 60-second app (agent token 60 s); ordinary app unchanged at 300.

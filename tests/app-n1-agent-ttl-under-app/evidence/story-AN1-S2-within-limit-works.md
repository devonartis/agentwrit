# AN1-S2 — Invitations within the app's limit still work, and the agent gets exactly that [ACCEPTANCE]

Who: The app "an1-short" doing its everyday job; the agent joining is acted out with curl.

What: The app asks for an invitation at exactly its limit (60 seconds) and an agent joins; then one below it (30 seconds) and a second agent joins. A resource server then asks whether the first agent's token is good.

Why: A limit that also blocked requests at or below it would stop every short-lived app's agents from starting.

How to run: Source the environment file and run the commands below, each agent joining right after its invitation (an invitation lives 30 seconds).

Expected: Both invitations accepted (HTTP 201) with 60 and 30 seconds; both agents join (HTTP 200) with tokens of exactly 60 and 30 seconds; the first token is reported valid.

## Container mode

```
$ an1_app_login an1-short
App an1-short: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=60)
```

```
$ an1_launch an1-short '{"agent_name":"an1-at","allowed_scope":["read:data:*"],"max_ttl":60}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-at","allowed_scope":["read:data:*"],"max_ttl":60} -> HTTP 201 (sent 2026-12-16T16:41:01Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:41:31Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 60
  }
}

```

```
$ an1_register s2a
Agent s2a: POST /v1/register -> HTTP 200 (expires_in=60)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s2a/84161b6d2e89672d",
  "access_token": "<redacted>",
  "expires_in": 60
}

  token lifetime (exp - iat) = 60 s, session_exp - iat = 3600 s
```

```
$ an1_launch an1-short '{"agent_name":"an1-below","allowed_scope":["read:data:*"],"max_ttl":30}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-below","allowed_scope":["read:data:*"],"max_ttl":30} -> HTTP 201 (sent 2026-12-16T16:41:02Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:41:32Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 30
  }
}

```

```
$ an1_register s2b
Agent s2b: POST /v1/register -> HTTP 200 (expires_in=30)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s2b/2332572c0646ab71",
  "access_token": "<redacted>",
  "expires_in": 30
}

  token lifetime (exp - iat) = 30 s, session_exp - iat = 3600 s
```

```
$ an1_valid s2a
agent s2a token: valid=true
```

### Verdict

PASS - 60 and 30 second invitations were accepted (201); the agents joined (200) with tokens of exactly 60 and 30 seconds, and the first token was reported valid.

## Bare binary (VPS) mode

```
$ an1_app_login an1-short
App an1-short: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=60)
```

```
$ an1_launch an1-short '{"agent_name":"an1-at","allowed_scope":["read:data:*"],"max_ttl":60}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-at","allowed_scope":["read:data:*"],"max_ttl":60} -> HTTP 201 (sent 2026-12-16T16:42:49Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:43:19Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 60
  }
}

```

```
$ an1_register s2a
Agent s2a: POST /v1/register -> HTTP 200 (expires_in=60)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s2a/80638d7295d5cb81",
  "access_token": "<redacted>",
  "expires_in": 60
}

  token lifetime (exp - iat) = 60 s, session_exp - iat = 3600 s
```

```
$ an1_launch an1-short '{"agent_name":"an1-below","allowed_scope":["read:data:*"],"max_ttl":30}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-below","allowed_scope":["read:data:*"],"max_ttl":30} -> HTTP 201 (sent 2026-12-16T16:42:49Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:43:19Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 30
  }
}

```

```
$ an1_register s2b
Agent s2b: POST /v1/register -> HTTP 200 (expires_in=30)
{
  "agent_id": "spiffe://agentwrit.local/agent/an1-orch/an1-task-s2b/368150a985808bf4",
  "access_token": "<redacted>",
  "expires_in": 30
}

  token lifetime (exp - iat) = 30 s, session_exp - iat = 3600 s
```

```
$ an1_valid s2a
agent s2a token: valid=true
```

### Verdict

PASS - Bare broker: 60 and 30 accepted, agent tokens of exactly 60 and 30 seconds, first token valid.

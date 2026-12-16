# AN1-S1 — An app limited to 60-second tokens cannot get a day-long agent token [ACCEPTANCE]

Who: The app "an1-short", whose operator wants every token it deals in to last at most a minute. We send the same request the app would send. Realistic cause: a bug, a copied example, or an attacker who controls the app's code.

What: The app asks for an invitation whose agent token lasts a whole day (86,400 seconds), then for 61 seconds (one second over its limit).

Why: The operator chose 60 seconds so a stolen token is useless within a minute. If the app can hand its agents day-long tokens, one leaked agent token works for a day and the operator's setting means nothing.

How to run: Source the environment file, sign the app in, then send the two requests below.

Expected: Sign-in shows 60 seconds. Both requests are refused (HTTP 400 "invalid_request", "max_ttl must be between 1 and 60 seconds (the app's token_ttl)") and no invitation is handed out.

## Container mode

```
$ an1_app_login an1-short
App an1-short: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=60)
```

```
$ an1_launch an1-short '{"agent_name":"an1-day","allowed_scope":["read:data:*"],"max_ttl":86400}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-day","allowed_scope":["read:data:*"],"max_ttl":86400} -> HTTP 400 (sent 2026-12-16T16:40:59Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 60 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "45b25c63d33b3c2c"
}

```

```
$ an1_launch an1-short '{"agent_name":"an1-edge","allowed_scope":["read:data:*"],"max_ttl":61}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-edge","allowed_scope":["read:data:*"],"max_ttl":61} -> HTTP 400 (sent 2026-12-16T16:40:59Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 60 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "0a5ef7ff117effdc"
}

```

### Verdict

PASS - The 60-second app was refused both a day-long (86400) and a 61-second agent token: HTTP 400 invalid_request with the expected message, and no launch_token in either answer.

## Bare binary (VPS) mode

```
$ an1_app_login an1-short
App an1-short: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=60)
```

```
$ an1_launch an1-short '{"agent_name":"an1-day","allowed_scope":["read:data:*"],"max_ttl":86400}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-day","allowed_scope":["read:data:*"],"max_ttl":86400} -> HTTP 400 (sent 2026-12-16T16:42:46Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 60 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "73b5ceff8f319a46"
}

```

```
$ an1_launch an1-short '{"agent_name":"an1-edge","allowed_scope":["read:data:*"],"max_ttl":61}'
App an1-short: POST /v1/app/launch-tokens {"agent_name":"an1-edge","allowed_scope":["read:data:*"],"max_ttl":61} -> HTTP 400 (sent 2026-12-16T16:42:46Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 60 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "17acfe50d0b0d172"
}

```

### Verdict

PASS - Same result on the bare broker: 86400 and 61 both refused with HTTP 400 and the expected message, no launch_token.

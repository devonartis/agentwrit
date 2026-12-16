# AN1-S4 — A zero or negative agent-token lifetime is refused [ACCEPTANCE]

Who: The app "an1-std".

What: The app asks for an invitation with a lifetime of 0 seconds, then minus 5.

Why: A nonsense lifetime must be refused, not quietly turned into some default the caller never asked for.

How to run: Source the environment file, sign the app in, then send the two requests below.

Expected: Both refused (HTTP 400 "invalid_request", "max_ttl must be between 1 and 1800 seconds (the app's token_ttl)"), no invitation handed out. (Plan decision D-B is in force in the code tested.)

## Container mode

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=1800)
```

```
$ an1_launch an1-std '{"agent_name":"an1-zero","allowed_scope":["read:data:*"],"max_ttl":0}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-zero","allowed_scope":["read:data:*"],"max_ttl":0} -> HTTP 400 (sent 2026-12-16T16:41:07Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 1800 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "7dffbbdcfd8935d9"
}

```

```
$ an1_launch an1-std '{"agent_name":"an1-neg","allowed_scope":["read:data:*"],"max_ttl":-5}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-neg","allowed_scope":["read:data:*"],"max_ttl":-5} -> HTTP 400 (sent 2026-12-16T16:41:07Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 1800 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "d0f2bf419a659176"
}

```

### Verdict

PASS - Both 0 and -5 were refused with HTTP 400 invalid_request and the expected message; no invitation was handed out.

## Bare binary (VPS) mode

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=1800)
```

```
$ an1_launch an1-std '{"agent_name":"an1-zero","allowed_scope":["read:data:*"],"max_ttl":0}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-zero","allowed_scope":["read:data:*"],"max_ttl":0} -> HTTP 400 (sent 2026-12-16T16:42:55Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 1800 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "aa6ec394b69b0eab"
}

```

```
$ an1_launch an1-std '{"agent_name":"an1-neg","allowed_scope":["read:data:*"],"max_ttl":-5}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-neg","allowed_scope":["read:data:*"],"max_ttl":-5} -> HTTP 400 (sent 2026-12-16T16:42:55Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 1800 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "fcf730dd0ba09bd9"
}

```

### Verdict

PASS - Bare broker: 0 and -5 refused with HTTP 400 and the expected message, no invitation.

# P32-S2 — Any lifetime outside 1 to 30 seconds is refused [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app. We emulate it by sending the same requests it would send.

**What:** The app asks for invitations that live 31 seconds (one over the limit), 300 seconds (the value an old README example used), 0 seconds, and minus 5 seconds.

**Why:** The limit must hold at its edge, not only for absurd values. An invitation that quietly lives 5 minutes instead of 30 seconds gives a leak ten times the window. Zero and negative values must not slip through as "use some default".

**How to run:** Source the environment file. The app signs in, then sends one request per lifetime value (31, 300, 0, -5) and we read each answer.

**Expected:** All four are refused: HTTP 400 `invalid_request`, "ttl must be between 1 and 30 seconds", with no invitation in the answer. Nothing is quietly shortened and created.

## Test Output — container mode

### container: sign in, then ttl 31, 300, 0, -5
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":31}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:35:02Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "640bb832fa4f86af"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":300}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:35:03Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "e59fe81ff9f9ea0e"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":0}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:35:03Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "d0265f89f24c9f9f"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":-5}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:35:03Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "a72e904608431689"
}

[command exit status: 0]
```

### container verdict

PASS (Container) — All four lifetimes (31, 300, 0, -5 seconds) were refused with HTTP 400 invalid_request, detail "ttl must be between 1 and 30 seconds"; no answer contains a launch token, so nothing was quietly shortened and created.

## Test Output — vps mode

### vps: sign in, then ttl 31, 300, 0, -5
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":31}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:42Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "5fbc3bc89131b897"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":300}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:42Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "7dcfc0a221ea5af5"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":0}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:42Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "b39725656bc2371d"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":-5}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:42Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "4c453f0a6ef1a6c8"
}

[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same on the bare binary: 31, 300, 0 and -5 seconds each refused with HTTP 400 invalid_request, "ttl must be between 1 and 30 seconds", no launch token in any answer.

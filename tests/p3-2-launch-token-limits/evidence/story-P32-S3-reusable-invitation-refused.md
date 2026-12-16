# P32-S3 — A reusable invitation is refused [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app. Our own docs used to tell orchestrators to ask for reusable invitations, so a real app may still send this. We emulate it by sending the same request.

**What:** The app asks for an invitation marked reusable (`single_use` false), with an allowed lifetime of 30 seconds, so only the reuse rule is tested.

**Why:** A reusable invitation lets a second, unknown party join with the same pass as the intended agent, and nobody can tell which agent was meant. One invitation, one agent.

**How to run:** Source the environment file. The app signs in and sends the reusable request; we read the answer.

**Expected:** Refused: HTTP 400 `invalid_request`, detail "launch tokens are single use; single_use:false is not allowed", and no invitation in the answer.

## Test Output — container mode

### container: sign in, then ask for a reusable 30-second invitation
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-reuse","allowed_scope":["read:data:*"],"ttl":30,"single_use":false}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:35:12Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "launch tokens are single use; single_use:false is not allowed",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "fe6865faa9df821a"
}

[command exit status: 0]
```

### container verdict

PASS (Container) — The reusable 30-second request was refused with HTTP 400 invalid_request, detail "launch tokens are single use; single_use:false is not allowed", and no launch token in the answer.

## Test Output — vps mode

### vps: sign in, then ask for a reusable 30-second invitation
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-reuse","allowed_scope":["read:data:*"],"ttl":30,"single_use":false}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:45Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "launch tokens are single use; single_use:false is not allowed",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "13e5d670d6ecda91"
}

[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same on the bare binary: HTTP 400 invalid_request, "launch tokens are single use; single_use:false is not allowed", no launch token.

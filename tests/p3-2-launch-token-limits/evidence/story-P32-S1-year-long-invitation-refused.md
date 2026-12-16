# P32-S1 — A year-long invitation is refused [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app, the software that creates invitations ("launch tokens") for its agents. We emulate it by sending the same request it would send. Realistic cause: a bug, a copied example, or an attacker who controls the app's code.

**What:** The app asks for an invitation that lives one year (31,536,000 seconds), exactly as in the 16 Dec reproduction, which the broker accepted that day. Then it asks again, this time also marking the invitation as reusable.

**Why:** A year-long invitation that leaks (in a log, a build setting, a chat message) lets anyone sign up agents for this app for a year. That is a standing back door with this app's permissions.

**How to run:** Source the environment file. The app signs in. Send the one-year request, then the one-year reusable request, to the launch-token address, and read the answers.

**Expected:** Both are refused: HTTP 400 `invalid_request` with the detail "ttl must be between 1 and 30 seconds", and no invitation (`launch_token`) in either answer. (Before the fix: HTTP 201 with an expiry one year away.)

## Test Output — container mode

### container: steps 1 to 3
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-year","allowed_scope":["read:data:*"],"ttl":31536000}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:34:51Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "396b778c2cf41437"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-year","allowed_scope":["read:data:*"],"ttl":31536000,"single_use":false}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:34:51Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "461067d3a7421bdc"
}

[command exit status: 0]
```

### container verdict

PASS (Container) — Both one-year requests (plain and reusable) were refused with HTTP 400 invalid_request, detail "ttl must be between 1 and 30 seconds", and neither answer contains a launch token. The app's own sign-in worked (HTTP 200), so the refusals are the new limit, not a login problem.

## Test Output — vps mode

### vps: steps 1 to 3
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-year","allowed_scope":["read:data:*"],"ttl":31536000}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:38Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "e3698ab126c90e28"
}

[command exit status: 0]
$ p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-year","allowed_scope":["read:data:*"],"ttl":31536000,"single_use":false}'
POST /v1/app/launch-tokens -> HTTP 400 (sent 2026-12-16T12:37:38Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "ttl must be between 1 and 30 seconds",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "5e5e5508a46b58dc"
}

[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same result on the bare binary: both one-year requests refused with HTTP 400 invalid_request, "ttl must be between 1 and 30 seconds", no launch token in either answer.

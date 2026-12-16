# A8-S3 — Refusals that are not reuse are not logged as reuse [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** (a) An agent that starts too late, with an invitation nobody used. (b) Someone sending a made-up invitation. The operator then counts reuse entries.

**What:** (a) The app makes a 2-second invitation; nobody uses it; an agent presents it after 4 seconds. (b) An agent presents 64 random characters that were never an invitation. Both are refused as before, and neither may raise the reuse alarm.

**Why:** The reuse alarm must mean reuse. If a slow agent raised it, operators would learn to ignore it. If made-up strings raised it, anyone on the network could fill the audit log without holding any secret.

**How to run:** Source the environment file. The app signs in and asks for a 2-second invitation (curl). We wait 4 seconds, then emulate an agent presenting it (curl, through `a8_register_agent`). The developer then makes 64 random hex characters with `openssl` and we emulate an agent presenting those. The operator counts reuse entries with `awrit`.

**Expected:** The invitation is created (HTTP 201). The late, never-used invitation is refused with HTTP 401 "launch token: launch token expired". The made-up one is refused with HTTP 401 "launch token: launch token not found". The reuse count stays at 2, unchanged since S2.

## Test Output — Container mode

### container: an expired unused invitation, then a made-up one
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-unused","allowed_scope":["read:data:*"],"ttl":2}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:56:32Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:56:34Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ sleep 4
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3a
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:56:36Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "95cfcc1ba4e9bfa5"
}

[command exit status: 0]
$ openssl rand -hex 32 -out "$A8_WORK/launch.token"
rand: Extra option: "32"
rand: Use -help for summary.
[command exit status: 1]
$ a8_register_agent '["read:data:*"]' a8-task-s3b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:56:36Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "d586ae3e0b251a3a"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
```

**Tester note (re-run of steps 5 to 7):** OpenSSL 4.1 refuses the story's `openssl rand -hex 32 -out FILE` ("Extra option"), so no made-up string was written and the step-6 attempt above re-sent the expired, never-used invitation (refused as expired, not logged, count still 2). Steps 5 to 7 are run again below with the options before the byte count (`openssl rand -hex -out FILE 32`). What the story checks is unchanged.

### container: steps 5 to 7 again, made-up invitation (options before the count)
```
$ openssl rand -hex -out "$A8_WORK/launch.token" 32
[command exit status: 0]
$ wc -c < "$A8_WORK/launch.token"
      65
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:56:45Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token not found",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "805b16e06b6b2cd8"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
```

### container (after re-run) verdict

PASS (Container) — The 2-second invitation was created (HTTP 201) and never used; presented 4 seconds later it was refused with HTTP 401 "launch token: launch token expired". A made-up 64-character string (the corrected openssl command, 64 hex characters plus a newline) was refused with HTTP 401 "launch token: launch token not found". The reuse count stayed at 2 through all of it, including the extra expired attempt caused by the failed openssl step. Neither a slow agent nor a guesser raises the reuse alarm.

## Test Output — VPS mode

### vps: an expired unused invitation, then a made-up one
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-unused","allowed_scope":["read:data:*"],"ttl":2}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:58:38Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:58:40Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ sleep 4
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3a
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:58:42Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "7e71d28c516eff0b"
}

[command exit status: 0]
(Tester: step 5 uses the options-before-count order, `openssl rand -hex -out FILE 32`, because OpenSSL 4.1 refuses the story text; see the Container section.)
$ openssl rand -hex -out "$A8_WORK/launch.token" 32
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:58:42Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token not found",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "8e6a40795bb3aeb3"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The 2-second invitation was created (HTTP 201) and never used; presented 4 seconds later it was refused with HTTP 401 "launch token: launch token expired". A made-up 64-character string was refused with HTTP 401 "launch token: launch token not found". The reuse count stayed at 2, unchanged since S2.

---

# Run on f244dba

The banner at the top of this file applies unchanged. Step 5 now uses the corrected story text, `openssl rand -hex -out FILE 32` (expected count after this story: still 2).

## Test Output — Container mode (f244dba)

### container (f244dba): an expired unused invitation, then a made-up one
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-unused","allowed_scope":["read:data:*"],"ttl":2}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:10:03Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:10:05Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ sleep 4
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3a
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:10:07Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "fe40748f658f0f70"
}

[command exit status: 0]
$ openssl rand -hex -out "$A8_WORK/launch.token" 32
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:10:07Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token not found",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "f23205008bc5c5ae"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
```

### container (f244dba) verdict

PASS (Container, f244dba) — The never-used 2-second invitation, presented after 4 seconds, was refused with HTTP 401 "launch token: launch token expired"; the made-up string with HTTP 401 "launch token: launch token not found". The count stayed at 2.

## Test Output — VPS mode (f244dba)

### vps (f244dba): an expired unused invitation, then a made-up one
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-unused","allowed_scope":["read:data:*"],"ttl":2}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:12:41Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:12:43Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ sleep 4
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3a
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:12:45Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "5fd86bde53988a7a"
}

[command exit status: 0]
$ openssl rand -hex -out "$A8_WORK/launch.token" 32
[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s3b
POST /v1/register -> HTTP 401 (sent 2026-12-16T13:12:45Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token not found",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "84893284a7f039b8"
}

[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — The never-used 2-second invitation, presented after 4 seconds, was refused with HTTP 401 "launch token: launch token expired"; the made-up string with HTTP 401 "launch token: launch token not found". The count stayed at 2.

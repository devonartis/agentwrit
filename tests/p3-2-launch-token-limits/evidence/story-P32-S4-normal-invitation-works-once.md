# P32-S4 — A normal invitation still works, and only once [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app, doing its everyday job: inviting one agent for one task. The app's requests are sent with curl; the agent joining is emulated with curl by sending what an agent sends in production (fetch a challenge, sign it with a fresh key, present it with the invitation).

**What:** The app asks for an invitation of 30 seconds, marked one-use; an agent joins with it; then a second agent tries to join with the same invitation. Then the app asks for an invitation with no lifetime and no flag at all, the shortest request a developer can write.

**Why:** A fix that breaks normal invitations stops every customer's agents from starting. And if the second agent gets in, the invitation was not really single-use, which is the leak this fix closes.

**How to run:** Source the environment file. The app signs in. Ask for the 30-second one-use invitation, immediately register an agent with it, immediately register a second agent with the same invitation, then ask for an invitation with neither lifetime nor flag. Compare each `expires_at` with the "sent" time printed next to the request.

**Expected:** The 30-second invitation is created (HTTP 201), expiring no more than 30 seconds after it was sent. The first agent joins (HTTP 200, an agent id and a token, shown as `<redacted>`). The second agent is turned away (HTTP 401 `unauthorized`, saying the invitation was already used). The no-options invitation is created (HTTP 201) and expires about 30 seconds after it was sent.

## Test Output — container mode

### container: steps 1 to 5
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_new_launch_token '{"agent_name":"p32-normal","allowed_scope":["read:data:*"],"ttl":30,"single_use":true}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:35:23Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:35:53Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ p32_register_agent '["read:data:*"]' p32-task-s4a
POST /v1/register -> HTTP 200 (sent 2026-12-16T12:35:23Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p32-orch/p32-task-s4a/2c7693c3732c9dec",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ p32_register_agent '["read:data:*"]' p32-task-s4b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:35:23Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "2a48c3413276be48"
}

[command exit status: 0]
$ p32_new_launch_token '{"agent_name":"p32-default","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:35:23Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:35:53Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
```

### container verdict

PASS (Container) — The 30-second one-use invitation was created (HTTP 201, sent 12:35:23Z, expires 12:35:53Z: exactly 30 s). The first agent joined (HTTP 200, agent id spiffe://agentwrit.local/agent/p32-orch/p32-task-s4a/..., token redacted). The second agent with the same invitation was turned away (HTTP 401 unauthorized, "launch token: launch token already consumed"). The no-options invitation was created (HTTP 201, sent 12:35:23Z, expires 12:35:53Z: the 30 s default).

## Test Output — vps mode

### vps: steps 1 to 5
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_new_launch_token '{"agent_name":"p32-normal","allowed_scope":["read:data:*"],"ttl":30,"single_use":true}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:37:48Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:38:18Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ p32_register_agent '["read:data:*"]' p32-task-s4a
POST /v1/register -> HTTP 200 (sent 2026-12-16T12:37:48Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/p32-orch/p32-task-s4a/e23a17239f4d6bac",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ p32_register_agent '["read:data:*"]' p32-task-s4b
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:37:48Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token already consumed",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "b5ea5a428784f3ae"
}

[command exit status: 0]
$ p32_new_launch_token '{"agent_name":"p32-default","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:37:48Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:38:18Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same on the bare binary: 30-second one-use invitation created (HTTP 201, sent 12:37:48Z, expires 12:38:18Z); first agent joined (HTTP 200, agent id .../p32-task-s4a/..., token redacted); second agent turned away (HTTP 401, "launch token: launch token already consumed"); no-options invitation created (HTTP 201, sent 12:37:48Z, expires 12:38:18Z: 30 s).

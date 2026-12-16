# P32-S5 — An invitation not used in time stops working [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app, inviting an agent that starts too late. The app's request is sent with curl; the agent joining is emulated with curl by sending what an agent sends in production.

**What:** The app asks for an invitation that lives 5 seconds. The agent waits 7 seconds, then tries to join.

**Why:** The short lifetime is only worth something if the broker really stops honouring the invitation when it ends. Otherwise the 30-second limit is a label, not a control.

**How to run:** Source the environment file. The app signs in and asks for a 5-second invitation. Wait 7 seconds. Register an agent with that invitation and read the answer.

**Expected:** The invitation is created (HTTP 201) expiring 5 seconds after it was sent. The late agent is turned away (HTTP 401 `unauthorized`, saying the invitation expired), with no agent id in the answer.

## Test Output — container mode

### container: steps 1 to 4
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_new_launch_token '{"agent_name":"p32-late","allowed_scope":["read:data:*"],"ttl":5}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:35:33Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:35:38Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ sleep 7
[command exit status: 0]
$ p32_register_agent '["read:data:*"]' p32-task-s5
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:35:40Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "ece57de91d1df6c3"
}

[command exit status: 0]
```

### container verdict

PASS (Container) — The 5-second invitation was created (HTTP 201, sent 12:35:33Z, expires 12:35:38Z). After waiting 7 s the agent was turned away (HTTP 401 unauthorized, "launch token: launch token expired"), with no agent id in the answer.

## Test Output — vps mode

### vps: steps 1 to 4
```
$ p32_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted>...)
[command exit status: 0]
$ p32_new_launch_token '{"agent_name":"p32-late","allowed_scope":["read:data:*"],"ttl":5}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T12:37:52Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T12:37:57Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ sleep 7
[command exit status: 0]
$ p32_register_agent '["read:data:*"]' p32-task-s5
POST /v1/register -> HTTP 401 (sent 2026-12-16T12:37:59Z)
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "launch token: launch token expired",
  "instance": "/v1/register",
  "error_code": "unauthorized",
  "request_id": "1f345e33d2bb5279"
}

[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same on the bare binary: 5-second invitation created (HTTP 201, sent 12:37:52Z, expires 12:37:57Z); after 7 s the agent was turned away (HTTP 401, "launch token: launch token expired"), no agent id.

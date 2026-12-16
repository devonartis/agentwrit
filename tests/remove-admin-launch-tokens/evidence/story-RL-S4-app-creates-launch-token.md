# RL-S4 — The app creates a launch token and an agent joins [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app, the real production caller. It runs unattended, holds its own credentials, and starts agents for its tasks. We emulate it by sending exactly the requests it would send.

**What:** The app signs in with the credentials the operator gave it in RL-S3, writes a one-time invitation (launch token) for one agent inside its limit (read data), and the agent uses it to join and receive its own short-lived token. A third party (any service the agent calls) then asks the broker whether that token is genuine.

**Why:** This is now the only way an agent gets in. If it fails, every customer's agents are locked out.

**How to run:** Source the environment file. The app signs in. The app asks `POST /v1/app/launch-tokens` for an invitation for agent `rl-reader` with `read:data:*`; the invitation is saved to a private file. Straight away (the invitation lives about a minute) the agent fetches a challenge, signs it with a fresh key and registers. Finally the third party sends the agent's token to `POST /v1/token/validate`. Token values are shown as `<redacted>`.

**Expected:** App sign-in HTTP 200. Launch token creation **HTTP 201** with a launch token. Agent registration succeeds with an agent id and an expiry. Validation answers `valid: true`. Same request, answer shape and status codes as before the change.

## Test Output — Container mode

### Container: app signs in, creates the invitation, agent registers, third party validates
```
$ rl_app_login; rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-reader","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; jq -r .launch_token "$RL_WORK/last.body" > "$RL_WORK/launch.token"; rl_register_agent "$(cat "$RL_WORK/launch.token")" '["read:data:*"]' rl-task-s4; rl_call POST /v1/token/validate none "$(jq -nc --rawfile t "$RL_WORK/agent.token" '{token:($t|rtrimstr("\n"))}')"
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted-token>)
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T11:26:05Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

POST /v1/register -> HTTP 200
{
  "agent_id": "spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8",
  "access_token": "<redacted>",
  "expires_in": 300
}

POST /v1/token/validate -> HTTP 200
{
  "valid": true,
  "claims": {
    "iss": "",
    "sub": "spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8",
    "exp": 1797420605,
    "nbf": 1797420305,
    "iat": 1797420305,
    "jti": "5ac2bd459f6ef0b8ba4627cee534a3a7",
    "scope": [
      "read:data:*"
    ],
    "task_id": "rl-task-s4",
    "orch_id": "rl-orch"
  }
}

[command exit status: 0]
```

## Verdict (container)

PASS — app sign-in HTTP 200; the app's invitation HTTP 201 with a launch token (redacted) and policy `read:data:*`, max 300 s; the agent registered (HTTP 200, agent id `spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8`, expires in 300 s); the third party's validation answered `valid: true` with scope `read:data:*`.

## Test Output — VPS mode

### VPS: app signs in, creates the invitation, agent registers, third party validates
```
$ rl_app_login; rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-reader","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; jq -r .launch_token "$RL_WORK/last.body" > "$RL_WORK/launch.token"; rl_register_agent "$(cat "$RL_WORK/launch.token")" '["read:data:*"]' rl-task-s4; rl_call POST /v1/token/validate none "$(jq -nc --rawfile t "$RL_WORK/agent.token" '{token:($t|rtrimstr("\n"))}')"
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted-token>)
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T11:36:06Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

POST /v1/register -> HTTP 200
{
  "agent_id": "spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada",
  "access_token": "<redacted>",
  "expires_in": 300
}

POST /v1/token/validate -> HTTP 200
{
  "valid": true,
  "claims": {
    "iss": "",
    "sub": "spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada",
    "exp": 1797421206,
    "nbf": 1797420906,
    "iat": 1797420906,
    "jti": "db2844bfe451e535c830e014801f56f2",
    "scope": [
      "read:data:*"
    ],
    "task_id": "rl-task-s4",
    "orch_id": "rl-orch"
  }
}

[command exit status: 0]
```

## Verdict (VPS)

PASS — app sign-in HTTP 200; launch token HTTP 201 (redacted) with policy `read:data:*`, max 300 s; the agent registered (HTTP 200, `spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada`, 300 s); validation `valid: true`.

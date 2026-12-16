# RL-S2 — The escalation proven on 11 Nov is closed at the operator door [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, replaying the attack that was proven live on 11 Nov.

**What:** On 11 Nov an attacker with the operator's login asked the old operator address for an agent invitation carrying the operator's own "cancel anyone's access" permission (`admin:revoke:*`), registered an agent with it, and used that agent to cancel other tokens. The reviewer replays the first step with the same request, and then tries the only other address that creates invitations (the app's), still holding the operator's token.

**Why:** An agent holding the operator's cancel permission can switch off any other agent's access, at will and without being the operator. If any address hands out that invitation to an operator token, the 11 Nov hole is still open.

**How to run:** Source the environment file. Sign in as the operator. Send the 11 Nov request to the old operator address, then the same request to the app's address `POST /v1/app/launch-tokens`. Then read the audit trail with `awrit` for launch-token-issued and agent-registered events.

**Expected:** The old address answers **HTTP 404**. The app's address answers **HTTP 403** `insufficient_scope` (the operator is not an app). Both audit reads show `total` 0: no invitation was issued, so no agent could register. This closes the operator door only; the delegation path (SEC-DELEG) is a separate matter, closed since by P0-6.

## Test Output — Container mode

### Container: replay of the 11 Nov request at both doors
```
$ rl_admin_login; rl_call POST /v1/admin/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-escalate","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'; rl_call POST /v1/app/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-escalate","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'
POST /v1/admin/auth -> HTTP 200 (operator token starts: <redacted-token>)
POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "8ebbb3614ea78228"
}

[command exit status: 0]
```

### Container: operator reads the audit trail
```
$ ./bin/awrit --json audit events --event-type launch_token_issued; ./bin/awrit --json audit events --event-type agent_registered
{
  "events": [],
  "total": 0,
  "offset": 0,
  "limit": 100
}

{
  "events": [],
  "total": 0,
  "offset": 0,
  "limit": 100
}

[command exit status: 0]
```

## Verdict (container)

PASS — the 11 Nov request for an invitation carrying `admin:revoke:*` got HTTP 404 at the old operator address and HTTP 403 `insufficient_scope` ("token lacks required scope: app:launch-tokens:*") at the app address. Both audit reads show `total: 0`: no invitation issued, no agent registered. This closes the operator door only; the delegation path (SEC-DELEG) is not what this story tests.

## Test Output — VPS mode

### VPS: replay of the 11 Nov request at both doors, then the audit trail
```
$ rl_admin_login; rl_call POST /v1/admin/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-escalate","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'; rl_call POST /v1/app/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-escalate","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'; ./bin/awrit --json audit events --event-type launch_token_issued; ./bin/awrit --json audit events --event-type agent_registered
POST /v1/admin/auth -> HTTP 200 (operator token starts: <redacted-token>)
POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "7058c80a28f730cc"
}

{
  "events": [],
  "total": 0,
  "offset": 0,
  "limit": 100
}

{
  "events": [],
  "total": 0,
  "offset": 0,
  "limit": 100
}

[command exit status: 0]
```

## Verdict (VPS)

PASS — the 11 Nov request got HTTP 404 at the old operator address and HTTP 403 `insufficient_scope` at the app address; both audit reads show `total: 0`. Closes the operator door only; the delegation path (SEC-DELEG) is not what this story tests.

# RL-S6 — The operator's token is still refused on the app route [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer. Removing one door must not quietly open the other.

**What:** The reviewer signs in as the operator and presents the operator's token at the app's invitation address, asking for an ordinary read-data invitation.

**Why:** If the operator's token worked here, the operator would be back to writing invitations with no limit, just through the other door, and the removal would mean nothing.

**How to run:** Source the environment file. Sign in as the operator. Send `POST /v1/app/launch-tokens` with the operator's token.

**Expected:** **HTTP 403** `insufficient_scope`, naming the missing app permission. Nothing created.

## Test Output — Container mode

### Container: operator token at the app's invitation address
```
$ rl_admin_login; rl_call POST /v1/app/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-op-on-app","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; echo "launch tokens issued so far: $(./bin/awrit --json audit events --event-type launch_token_issued | jq .total)"
POST /v1/admin/auth -> HTTP 200 (operator token starts: <redacted-token>)
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "acc6b6358b5ea1fc"
}

launch tokens issued so far: 1
[command exit status: 0]
```

## Verdict (container)

PASS — the operator's token got HTTP 403 `insufficient_scope`, "token lacks required scope: app:launch-tokens:*". No invitation was created: the issued count is still 1 (RL-S4's).

## Test Output — VPS mode

### VPS: operator token at the app's invitation address
```
$ rl_admin_login; rl_call POST /v1/app/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-op-on-app","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; echo "launch tokens issued so far: $(./bin/awrit --json audit events --event-type launch_token_issued | jq .total)"
POST /v1/admin/auth -> HTTP 200 (operator token starts: <redacted-token>)
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "6b223fe4369f993a"
}

launch tokens issued so far: 1
[command exit status: 0]
```

## Verdict (VPS)

PASS — the operator's token got HTTP 403 `insufficient_scope`, "token lacks required scope: app:launch-tokens:*"; issued count still 1 (RL-S4's).

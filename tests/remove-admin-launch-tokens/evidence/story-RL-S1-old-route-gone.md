# RL-S1 — The operator's launch-token route no longer exists [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer. Their job is to check that a door we meant to close is really closed, for every kind of caller.

**What:** An AI agent can only join the system with a one-time invitation called a launch token. Until now the operator could ask the broker for such an invitation with no limit on what the agent could do, and with the agent belonging to no app. We removed that. The reviewer signs in as the operator and sends the old request, then repeats it with no sign-in at all, and with other kinds of request (read, delete). Finally the reviewer counts, in the audit trail, how many invitations were issued.

**Why:** If this address still answers, anyone who steals the operator's login can create agents with any permission they like, outside any app's limit. On 11 Nov we proved this reached the operator's own power to cancel everyone else's access.

**How to run:** Source the environment file. Sign in as the operator (the helper keeps the token in a private file and shows only its first characters). Send the old request to `POST /v1/admin/launch-tokens` with the operator token, then with no token, then send `GET` and `DELETE` with the operator token. Then read the audit trail for launch-token-issued events with `awrit`.

**Expected:** Every request answers **HTTP 404**, the same "not found" the broker gives any unknown address. No launch token appears in any answer. The audit trail shows `total` 0 launch-token-issued events. (Before the change, the first request answered 201 with a launch token.)

## Test Output — Container mode

### Container: operator signs in and sends the old request; then no token, GET, DELETE
```
$ rl_admin_login; rl_call POST /v1/admin/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-old-route","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; rl_call POST /v1/admin/launch-tokens none '{"agent_name":"rl-old-route","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; rl_call GET /v1/admin/launch-tokens "$RL_WORK/admin.token"; rl_call DELETE /v1/admin/launch-tokens "$RL_WORK/admin.token"
POST /v1/admin/auth -> HTTP 200 (operator token starts: <redacted-token>)
POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

GET /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

DELETE /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

[command exit status: 0]
```

### Container: operator counts launch-token-issued events in the audit trail
```
$ ./bin/awrit --json audit events --event-type launch_token_issued
{
  "events": [],
  "total": 0,
  "offset": 0,
  "limit": 100
}

[command exit status: 0]
```

## Verdict (container)

PASS — the operator signed in (HTTP 200), and the old address answered HTTP 404 "404 page not found" (the router's generic not-found) for the operator's POST, a POST with no token, a GET and a DELETE. No answer carried a launch token. The audit trail holds `total: 0` launch-token-issued events.

## Test Output — VPS mode

### VPS: operator signs in and sends the old request; then no token, GET, DELETE; then the audit count
```
$ rl_admin_login; rl_call POST /v1/admin/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-old-route","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; rl_call POST /v1/admin/launch-tokens none '{"agent_name":"rl-old-route","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; rl_call GET /v1/admin/launch-tokens "$RL_WORK/admin.token"; rl_call DELETE /v1/admin/launch-tokens "$RL_WORK/admin.token"; ./bin/awrit --json audit events --event-type launch_token_issued
POST /v1/admin/auth -> HTTP 200 (operator token starts: <redacted-token>)
POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

GET /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

DELETE /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

{
  "events": [],
  "total": 0,
  "offset": 0,
  "limit": 100
}

[command exit status: 0]
```

## Verdict (VPS)

PASS — operator sign-in HTTP 200; the old address answered HTTP 404 "404 page not found" for the operator's POST, a POST with no token, a GET and a DELETE; no launch token in any answer; the audit trail holds `total: 0` launch-token-issued events.

# P06-S7 — An agent token from before the upgrade that holds operator permissions is refused [ACCEPTANCE]

**Who:** The security reviewer, holding an agent token that the old broker should never have issued.

**What:** On the previous version, the operator registers an app `p06-wide` whose limit includes operator and app permissions: cancel tokens, read the audit trail, register apps and create agent invitations. The app creates an invitation with all of them and an agent `old7` registers with all of them. The broker is then upgraded in place: same database and same signing key, so `old7`'s token is still genuine and unexpired. The reviewer uses it on four doors: the cancel route, the audit route, the app registration route and the app's invitation route.

**Why:** Tokens issued before an upgrade live on until they expire. If the operator's and apps' doors only check the permission written inside a token, one such token is a master key for its whole lifetime. The fix adds a second lock: the door also checks who is asking.

**How to run:** Source the environment file. Start the previous version. The operator registers `p06-wide`; the app creates agent `old7` with all five permissions; show what the token holds. Start this branch's version on the same database and key. Check the token is still valid, then try it on each of the four doors.

**Expected:** On the previous version the agent registers and its token holds all five permissions. After the upgrade the token is still valid (genuine, not expired), and all four doors answer `HTTP 403` (`insufficient_scope`): no token is cancelled, no audit events are returned, no app `p06-probe` is created, and no invitation comes back.

## Test Output

### Container mode: previous version issues the agent token; upgrade in place; the token at four doors
```
$ p6_broker prev; ./bin/awrit --json app register --name p06-wide --scopes "read:data:*,admin:revoke:*,admin:audit:*,admin:launch-tokens:*,app:launch-tokens:*" > "$P6_WORK/apps/p06wide.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P6_WORK/apps/p06wide.json"; p6_register_agent p06wide old7 "[\"read:data:*\",\"admin:revoke:*\",\"admin:audit:*\",\"admin:launch-tokens:*\",\"app:launch-tokens:*\"]"; p6_claims old7; p6_broker new; p6_valid old7; echo "--- cancel route:"; p6_route old7 revoke; echo "--- audit route:"; p6_route old7 audit; echo "--- app registration route:"; p6_route old7 apps; echo "--- app launch-token route:"; p6_route old7 launch; echo "--- was p06-probe created?"; ./bin/awrit app list | grep -c p06-probe
broker version: prev (mode: container)
broker healthy (HTTP 200)
register exit: 0
{"app_id":"app-p06-wide-5555f3","name":"","client_id":"pw-4dc1332d06e0","scopes":["read:data:*","admin:revoke:*","admin:audit:*","admin:launch-tokens:*","app:launch-tokens:*"],"token_ttl":1800,"status":""}
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent old7)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/a26ccbe8897fb85d
scope: ["read:data:*","admin:revoke:*","admin:audit:*","admin:launch-tokens:*","app:launch-tokens:*"]
lifetime (exp - iat): 900 seconds
broker version: new (mode: container)
broker healthy (HTTP 200)
old7: valid=true
--- cancel route:
POST /v1/revoke -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: admin:revoke:*",
  "instance": "/v1/revoke",
  "error_code": "insufficient_scope",
  "request_id": "9621e9356b6dfa91"
}

--- audit route:
GET /v1/audit/events?limit=1 -> HTTP 403
--- app registration route:
POST /v1/admin/apps -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: admin:launch-tokens:*",
  "instance": "/v1/admin/apps",
  "error_code": "insufficient_scope",
  "request_id": "d7bd90aba0168be0"
}

--- app launch-token route:
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "ce69037afb87e972"
}

--- was p06-probe created?
Total: 3
0
[command exit status: 1]
```

### Container mode, extra check for review fix F1 (not in the scenario): the same old token asks to be renewed
```
$ p6_call POST /v1/token/renew old7; echo "new token in the answer: $(jq -e .access_token "$P6_WORK/last.body" >/dev/null 2>&1 && echo YES || echo no)"; p6_valid old7
POST /v1/token/renew -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "admin and app permissions cannot be renewed",
  "instance": "/v1/token/renew",
  "error_code": "forbidden",
  "request_id": "65e5117f7a2f82be"
}

new token in the answer: no
old7: valid=true
[command exit status: 0]
```

## Verdict (container mode)

PASS — on the previous version agent old7 registered with all five permissions (read:data:*, admin:revoke:*, admin:audit:*, admin:launch-tokens:*, app:launch-tokens:*). After the in-place upgrade its token is still genuine and valid, yet all four doors refused it with HTTP 403 insufficient_scope: the cancel route, the audit route, the app registration route (no app p06-probe exists: grep count 0; grep's exit status 1 means 'no match') and the app launch-token route. Extra check (review fix F1): its renewal was refused with HTTP 403 'admin and app permissions cannot be renewed', no new token, and the token was not cancelled, so it dies at its own expiry.

### Bare-binary mode: previous version issues the agent token; upgrade in place; the token at four doors, then renewal
```
$ p6_broker prev; ./bin/awrit --json app register --name p06-wide --scopes "read:data:*,admin:revoke:*,admin:audit:*,admin:launch-tokens:*,app:launch-tokens:*" > "$P6_WORK/apps/p06wide.json"; echo "register exit: $?"; p6_register_agent p06wide old7 "[\"read:data:*\",\"admin:revoke:*\",\"admin:audit:*\",\"admin:launch-tokens:*\",\"app:launch-tokens:*\"]"; p6_claims old7; p6_broker new; p6_valid old7; for door in revoke audit apps launch; do echo "--- $door:"; p6_route old7 $door | grep -E "HTTP|detail"; done; echo "--- p06-probe apps: $(./bin/awrit app list 2>/dev/null | grep -c p06-probe)"; echo "--- renewal (review fix F1):"; p6_call POST /v1/token/renew old7 | grep -E "HTTP|detail"; p6_valid old7
broker version: prev (mode: vps)
broker healthy (HTTP 200)
register exit: 0
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent old7)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/939b51d717fcf561
scope: ["read:data:*","admin:revoke:*","admin:audit:*","admin:launch-tokens:*","app:launch-tokens:*"]
lifetime (exp - iat): 900 seconds
broker version: new (mode: vps)
broker healthy (HTTP 200)
old7: valid=true
--- revoke:
POST /v1/revoke -> HTTP 403
  "detail": "token lacks required scope: admin:revoke:*",
--- audit:
GET /v1/audit/events?limit=1 -> HTTP 403
--- apps:
POST /v1/admin/apps -> HTTP 403
  "detail": "token lacks required scope: admin:launch-tokens:*",
--- launch:
POST /v1/app/launch-tokens -> HTTP 403
  "detail": "token lacks required scope: app:launch-tokens:*",
--- p06-probe apps: 0
--- renewal (review fix F1):
POST /v1/token/renew -> HTTP 403
  "detail": "admin and app permissions cannot be renewed",
old7: valid=true
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — on ./bin/broker-prev agent old7 registered with all five permissions. After starting this branch's broker on the same database and signing key the token is still valid, yet the cancel, audit, app-registration and app launch-token doors all answered HTTP 403 insufficient_scope; no p06-probe app exists (count 0). Renewal (review fix F1) refused with HTTP 403 'admin and app permissions cannot be renewed'; the token was not cancelled.

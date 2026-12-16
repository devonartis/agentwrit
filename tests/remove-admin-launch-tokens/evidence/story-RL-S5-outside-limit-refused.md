# RL-S5 — A launch token outside the app's limit is still refused and recorded [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The app, asking for more than the operator allowed. Realistic: a bug, or a compromised app trying to widen its reach.

**What:** The app's limit is "read data, write logs". It asks for an invitation carrying the operator's cancel permission (`admin:revoke:*`), then for one carrying a data permission it was never given (`delete:data:*`, alongside an allowed one).

**Why:** The limit is the safety rail between "an app" and "the whole system". If it stops holding, one buggy or stolen app can give agents powers nobody approved.

**How to run:** Source the environment file. Using the app's token from RL-S4, send the two requests to `POST /v1/app/launch-tokens`. Then the operator reads the audit trail with `awrit` for "scope ceiling exceeded" events.

**Expected:** Both requests answer **HTTP 403** `forbidden`, naming the app's allowed scopes, with no launch token. The audit trail shows two `scope_ceiling_exceeded` events with outcome `denied`, for this app.

## Test Output — Container mode

### Container: two requests beyond the limit, then the audit trail
```
$ rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-greedy","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'; rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-greedy","allowed_scope":["read:data:*","delete:data:*"],"max_ttl":300,"ttl":60}'; ./bin/awrit audit events --event-type scope_ceiling_exceeded
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "admin and app permissions cannot be given to agents",
  "instance": "/v1/app/launch-tokens",
  "error_code": "forbidden",
  "request_id": "d02fde981290db8b"
}

POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "requested scopes exceed app ceiling; allowed: [read:data:* write:logs:*]",
  "instance": "/v1/app/launch-tokens",
  "error_code": "forbidden",
  "request_id": "40b8c8626ed5ffe8"
}

ID          TIMESTAMP                       EVENT TYPE              AGENT ID                    OUTCOME  DETAIL
evt-000017  2026-12-16T11:25:16.352078131Z  scope_ceiling_exceeded  app:app-rl-pipeline-2247d0  denied   app=app-rl-pipeline-2247d0 requested=[read:data:* delete:...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

### Container (extra check): where the first refusal was recorded
```
$ ./bin/awrit --json audit events --event-type launch_token_denied | jq -c ".events[] | {id, event_type, agent_id, outcome, detail}"; ./bin/awrit --json audit events --event-type launch_token_issued | jq .total
{"id":"evt-000016","event_type":"launch_token_denied","agent_id":"app:app-rl-pipeline-2247d0","outcome":"denied","detail":"launch token denied for agent=rl-greedy by=app:app-rl-pipeline-2247d0 reason=reserved permission \"admin:revoke:*\""}
1
[command exit status: 0]
```

## Verdict (container)

PASS, with a deviation from the written expectation (recorded, not hidden). Both requests were refused with HTTP 403 `forbidden` and no launch token; launch-token-issued is still 1 (the RL-S4 agent only).
- The `delete:data:*` request was refused exactly as written: detail "requested scopes exceed app ceiling; allowed: [read:data:* write:logs:*]", audited as `scope_ceiling_exceeded`, outcome `denied`, against `app:app-rl-pipeline-2247d0` (evt-000017).
- The `admin:revoke:*` request was refused one check earlier, by the P0-6 rule that no agent may ever carry an operator or app permission: detail "admin and app permissions cannot be given to agents" (it does not name the app's scopes), audited as `launch_token_denied`, outcome `denied`, reason `reserved permission "admin:revoke:*"` (evt-000016). So the trail holds one `scope_ceiling_exceeded` event, not two. The story was written on 11 Nov, before P0-6; its 16 Dec note covers this same P0-6 effect for RL-S2 and RL-S7 but not RL-S5. The protection the story asks for (refused, nothing issued, recorded as denied for this app) holds; the wording of the expectation needs the owner's update.

## Test Output — VPS mode

### VPS: two requests beyond the limit, then the audit trail (plus where the first refusal was recorded)
```
$ rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-greedy","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'; rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-greedy","allowed_scope":["read:data:*","delete:data:*"],"max_ttl":300,"ttl":60}'; ./bin/awrit audit events --event-type scope_ceiling_exceeded; ./bin/awrit --json audit events --event-type launch_token_denied | jq -c ".events[] | {id, event_type, agent_id, outcome, detail}"; ./bin/awrit --json audit events --event-type launch_token_issued | jq .total
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "admin and app permissions cannot be given to agents",
  "instance": "/v1/app/launch-tokens",
  "error_code": "forbidden",
  "request_id": "76c228d091f78e8c"
}

POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "requested scopes exceed app ceiling; allowed: [read:data:* write:logs:*]",
  "instance": "/v1/app/launch-tokens",
  "error_code": "forbidden",
  "request_id": "477991c62ee3bb27"
}

ID          TIMESTAMP                    EVENT TYPE              AGENT ID                    OUTCOME  DETAIL
evt-000017  2026-12-16T11:35:12.986332Z  scope_ceiling_exceeded  app:app-rl-pipeline-690f6b  denied   app=app-rl-pipeline-690f6b requested=[read:data:* delete:...
Showing 1 of 1 events (offset=0, limit=100)
{"id":"evt-000016","event_type":"launch_token_denied","agent_id":"app:app-rl-pipeline-690f6b","outcome":"denied","detail":"launch token denied for agent=rl-greedy by=app:app-rl-pipeline-690f6b reason=reserved permission \"admin:revoke:*\""}
1
[command exit status: 0]
```

## Verdict (VPS)

PASS, with the same recorded deviation as in container mode. Both requests HTTP 403 `forbidden`, no launch token, issued count still 1. `delete:data:*`: "requested scopes exceed app ceiling; allowed: [read:data:* write:logs:*]", audited `scope_ceiling_exceeded`, `denied`, for `app:app-rl-pipeline-690f6b` (evt-000017). `admin:revoke:*`: refused first by the P0-6 rule, "admin and app permissions cannot be given to agents", audited `launch_token_denied`, `denied`, reason `reserved permission "admin:revoke:*"` (evt-000016). One `scope_ceiling_exceeded` event, not the two the 11 Nov wording expects.

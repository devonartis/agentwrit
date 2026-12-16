# P01-S4 — A renewal that cannot be saved is refused cleanly, and works after recovery [ACCEPTANCE]

**Persona:** Developer, emulating the agent that renews its token (curl); Operator for the audit trail (`awrit`) · **Tool:** `curl`, `awrit` · **Mode:** both · **Draft scenarios:** AC-08, AC-09 · **Decisions:** D2, D3

Who: An agent in the middle of long work that renews its token, as the docs tell it to.

What: Renewal works by cancelling the old token and then issuing a new one. With the database locked, the old token cannot be cancelled for good. Before the fix the broker could hand out a new token while the old one came back after a restart (two live tokens). Now the broker must answer 503, hand out no new token, and leave the agent's current token valid so the agent can retry. Other renewal failures (a garbage token) must still answer 401, not 503. After the database recovers the renewal succeeds, and after a restart the old token is not valid and the new one is.

Why: If a busy disk makes renewal hand out a second token while the first still works, one agent holds two live credentials and a revocation can silently miss one. If a busy disk answered 401 ("your token is dead") a healthy agent would give up on work in progress; 503 tells it to retry.

How to run: 
  1. App: `ct_register_agent s4 '["read:data:*"]'`, then `ct_valid s4` (valid=true).
  2. `ct_lock_db`.
  3. Developer: `ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"`.
  4. `grep -c access_token "$CT_WORK/last.body"`.
  5. Developer: `ct_valid s4`.
  6. Developer: write a nonsense token with `echo "not-a-real-token" > "$CT_WORK/agents/garbage.token"`, then `ct_call POST /v1/token/renew "$CT_WORK/agents/garbage.token"`.
  7. Operator: `ct_audit token_renewed agent s4`.
  8. `ct_unlock_db`.
  9. Developer: `ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"`, then `ct_keep_new_token s4`.
  10. Developer: `ct_valid s4.new`, then `ct_valid s4` (the old one).
  11. `ct_restart`.
  12. Developer: `ct_valid s4.new`, then `ct_valid s4`.
  13. Operator: `ct_audit token_renewed agent s4`.

Expected: 
  - Step 3: HTTP 503, type `service_unavailable`, text "cancellation was not saved; retry". Not 200, not 401.
  - Step 4: prints `0` (no new token in the answer).
  - Step 5: `s4: valid=true` (the current token still works).
  - Step 6: the nonsense token is refused with HTTP 401, not 503. (Only the save failure becomes 503.)
  - Step 7: no event rows (no `token_renewed` success while unsaved).
  - Step 9: HTTP 200, a new token (shown redacted) and `expires_in`; the helper prints "new token saved as s4.new".
  - Step 10: `s4.new: valid=true`, `s4: valid=false`.
  - Step 12, after the restart: `s4.new: valid=true`, `s4: valid=false`.
  - Step 13: exactly one `token_renewed` event (from step 9).
- **If it fails:** a new token in step 3, `valid=false` for the current token in step 5, 503 in step 6, `s4: valid=true` in step 12, or `s4.new` not valid in step 12 each fail the story.

## Test Output

### Container mode, step 1: app creates the agent
```
$ ct_register_agent s4 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s4, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, step 1: token valid before anything
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Container mode, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, step 3: the agent renews while the database is locked
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/renew",
  "error_code": "service_unavailable",
  "request_id": "d8b3a9400ab19adc"
}
[command exit status: 0]
```

### Container mode, step 4: is there a new token in the answer? (expect 0)
```
$ -e grep -c access_token "$CT_WORK/last.body"
0
[command exit status: 1]
```

### Container mode, step 5: does the current token still work?
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Container mode, step 6: write a nonsense token
```
$ -e echo "not-a-real-token" > "$CT_WORK/agents/garbage.token"

[command exit status: 0]
```

### Container mode, step 6: renew with the nonsense token (expect 401, not 503)
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/garbage.token"
POST /v1/token/renew -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/token/renew",
  "error_code": "unauthorized",
  "request_id": "3f055b72236cc285"
}
[command exit status: 0]
```

### Container mode, step 7: audit record of successful renewals for this agent (expect none)
```
$ ct_audit token_renewed agent s4
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode, step 8: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode, step 9: the agent renews again
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 900
}
[command exit status: 0]
```

### Container mode, step 9: keep the new token
```
$ ct_keep_new_token s4
new token saved as s4.new
[command exit status: 0]
```

### Container mode, step 10: new token valid?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Container mode, step 10: old token valid?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Container mode, step 11: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode, step 12: new token valid after the restart?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Container mode, step 12: old token valid after the restart?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Container mode, step 13: audit record of successful renewals (expect one)
```
$ ct_audit token_renewed agent s4
ID          TIMESTAMP                       EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000076  2026-12-03T08:42:18.104373842Z  token_renewed  spiffe://agentwrit.local/agent/p01-orch/p01-task-s4/01b7ae99347a90cd  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

## Verdict (container mode)

PASS — every expectation held:
- Step 3: with the database locked the renewal answered HTTP 503, type `service_unavailable`, "cancellation was not saved; retry". Not 200, not 401.
- Step 4: `0`. No new token was handed out.
- Step 5: `s4: valid=true`. The agent's current token still worked, so it can retry (D2).
- Step 6: a nonsense token was refused with HTTP 401, not 503. Only the save failure becomes 503.
- Step 7: no `token_renewed` entry while the cancel of the old token was unsaved.
- Step 9: after the unlock the renewal answered HTTP 200 with a new token (shown redacted) lasting 900 seconds.
- Steps 10 and 12: the new token valid and the old one refused, before and after the restart. One agent never held two live tokens.
- Step 13: exactly one `token_renewed` success, from step 9.
### Bare-binary mode, step 1: app creates the agent
```
$ ct_register_agent s4 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s4, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, step 1: token valid before anything
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, step 3: the agent renews while the database is locked
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/renew",
  "error_code": "service_unavailable",
  "request_id": "514e0b100230cf7a"
}
[command exit status: 0]
```

### Bare-binary mode, step 4: is there a new token in the answer? (expect 0)
```
$ -e grep -c access_token "$CT_WORK/last.body"
0
[command exit status: 1]
```

### Bare-binary mode, step 5: does the current token still work?
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 6: write a nonsense token
```
$ -e echo "not-a-real-token" > "$CT_WORK/agents/garbage.token"

[command exit status: 0]
```

### Bare-binary mode, step 6: renew with the nonsense token (expect 401, not 503)
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/garbage.token"
POST /v1/token/renew -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/token/renew",
  "error_code": "unauthorized",
  "request_id": "c16f45b2659fb11c"
}
[command exit status: 0]
```

### Bare-binary mode, step 7: audit record of successful renewals for this agent (expect none)
```
$ ct_audit token_renewed agent s4
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Bare-binary mode, step 8: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Bare-binary mode, step 9: the agent renews again
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 900
}
[command exit status: 0]
```

### Bare-binary mode, step 9: keep the new token
```
$ ct_keep_new_token s4
new token saved as s4.new
[command exit status: 0]
```

### Bare-binary mode, step 10: new token valid?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 10: old token valid?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 11: restart the broker
```
$ ct_restart
bare broker stopped
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode, step 12: new token valid after the restart?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 12: old token valid after the restart?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 13: audit record of successful renewals (expect one)
```
$ ct_audit token_renewed agent s4
ID          TIMESTAMP                    EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000058  2026-12-03T08:47:45.069877Z  token_renewed  spiffe://agentwrit.local/agent/p01-orch/p01-task-s4/ed14e44df99f2cb5  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the same as container mode: HTTP 503 with no new token (steps 3, 4); the current token still valid (step 5); the nonsense token refused with 401, not 503 (step 6); no `token_renewed` entry while unsaved (step 7); the retry answered 200 with a new 900-second token (step 9); new token valid and old token refused before and after the restart (steps 10, 12); exactly one `token_renewed` success (step 13).
### Container mode, re-check after the review fix, step 1: app creates the agent
```
$ ct_register_agent s4 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s4, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 1: token valid before anything
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 3: the agent renews while the database is locked
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/renew",
  "error_code": "service_unavailable",
  "request_id": "ad67c6cb776aa3e5"
}
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 4: is there a new token in the answer? (expect 0)
```
$ -e grep -c access_token "$CT_WORK/last.body"
0
[command exit status: 1]
```

### Container mode, re-check after the review fix, step 5: does the current token still work?
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 6: write a nonsense token
```
$ -e echo "not-a-real-token" > "$CT_WORK/agents/garbage.token"

[command exit status: 0]
```

### Container mode, re-check after the review fix, step 6: renew with the nonsense token (expect 401, not 503)
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/garbage.token"
POST /v1/token/renew -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/token/renew",
  "error_code": "unauthorized",
  "request_id": "802f76f7ceeb36ec"
}
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 7: audit record of successful renewals for this agent (expect none)
```
$ ct_audit token_renewed agent s4
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 8: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 9: the agent renews again
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 900
}
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 9: keep the new token
```
$ ct_keep_new_token s4
new token saved as s4.new
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 10: new token valid?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 10: old token valid?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 11: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 12: new token valid after the restart?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 12: old token valid after the restart?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 13: audit record of successful renewals (expect one)
```
$ ct_audit token_renewed agent s4
ID          TIMESTAMP                       EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000089  2026-12-03T10:43:06.851855252Z  token_renewed  spiffe://agentwrit.local/agent/p01-orch/p01-task-s4/937b4aee0a17803a  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode re-check: the audit entry for the refused renewal shows no internal detail
```
$ ct_audit token_renewal_failed agent s4
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode, review-fix check: app creates a fresh agent
```
$ ct_register_agent s4x ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s4x, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, review-fix check: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, review-fix check: the agent renews while locked
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4x.token"
POST /v1/token/renew -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/renew",
  "error_code": "service_unavailable",
  "request_id": "86ef5913bafdf901"
}
[command exit status: 0]
```

### Container mode, review-fix check: the full audit entry for that refused renewal (JSON, read while locked)
```
$ -e ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(ct_val agent s4x)"
{
  "events": [
    {
      "id": "evt-000089",
      "timestamp": "2026-12-03T10:43:40.367264546Z",
      "event_type": "token_renewal_failed",
      "agent_id": "spiffe://agentwrit.local/agent/p01-orch/p01-task-s4x/48e967d623d26557",
      "task_id": "p01-task-s4x",
      "orch_id": "p01-orch",
      "detail": "token renewal failed for agent=spiffe://agentwrit.local/agent/p01-orch/p01-task-s4x/48e967d623d26557: cancellation of the old token was not saved",
      "outcome": "denied",
      "hash": "5492552c8a80add8a5674b789d3dcf306fa88c2f31aed4d88c9cae2c4b791839",
      "prev_hash": "03e3fbf3b89fd77b156f1a96e8522c72bf02efbc8b8a38d97ae74379ec1a5d64"
    }
  ],
  "total": 1,
  "offset": 0,
  "limit": 100
}
[command exit status: 0]
```

### Container mode, review-fix check: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

## Verdict (container mode, re-check after the review fix)

PASS — the full story again on the fixed build, with the same results as before on every step (503 with no new token and the current token valid; nonsense token 401; no success entry while unsaved; retry 200; old token refused and new token valid across the restart; one `token_renewed` success).

Review-fix check (an extra live check, not a story step): read in full while the database was still locked, the audit entry for the refused renewal says "token renewal failed for agent=…: cancellation of the old token was not saved". No database name, file path or store message. Before the fix it carried the store's text. Note: the first attempt to look at that entry after the restart found nothing, because an entry written while the database is locked is held in memory only and is gone after a restart (the known P1-3 gap). Also in passing: the entry's id repeats an id issued before the restart (the known P1-3 duplicate-id problem).
### Bare-binary mode, re-check after the review fix: start the rebuilt compiled broker
```
$ ct_vps_start
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode re-check: operator registers a new app name for this run (saved to a file)
```
$ -e ./bin/awrit --json app register --name p01-recheck-b --scopes "read:data:*" > "$CT_WORK/app.json"

[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 1: app creates the agent
```
$ ct_register_agent s4 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s4, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 1: token valid before anything
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 3: the agent renews while the database is locked
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/renew",
  "error_code": "service_unavailable",
  "request_id": "0131305e82c5ad1c"
}
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 4: is there a new token in the answer? (expect 0)
```
$ -e grep -c access_token "$CT_WORK/last.body"
0
[command exit status: 1]
```

### Bare-binary mode, re-check after the review fix, step 5: does the current token still work?
```
$ ct_valid s4
s4: valid=true
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 6: write a nonsense token
```
$ -e echo "not-a-real-token" > "$CT_WORK/agents/garbage.token"

[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 6: renew with the nonsense token (expect 401, not 503)
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/garbage.token"
POST /v1/token/renew -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/token/renew",
  "error_code": "unauthorized",
  "request_id": "6a7064047faa1ae3"
}
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 7: audit record of successful renewals for this agent (expect none)
```
$ ct_audit token_renewed agent s4
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 8: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 9: the agent renews again
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"
POST /v1/token/renew -> HTTP 200
{
  "access_token": "<redacted>",
  "expires_in": 900
}
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 9: keep the new token
```
$ ct_keep_new_token s4
new token saved as s4.new
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 10: new token valid?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 10: old token valid?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 11: restart the broker
```
$ ct_restart
bare broker stopped
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 12: new token valid after the restart?
```
$ ct_valid s4.new
s4.new: valid=true
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 12: old token valid after the restart?
```
$ ct_valid s4
s4: valid=false
[command exit status: 0]
```

### Bare-binary mode, re-check after the review fix, step 13: audit record of successful renewals (expect one)
```
$ ct_audit token_renewed agent s4
ID          TIMESTAMP                    EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000068  2026-12-03T10:44:27.400402Z  token_renewed  spiffe://agentwrit.local/agent/p01-orch/p01-task-s4/12a6ff4504c2d292  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

### Bare-binary mode, review-fix check: app creates a fresh agent
```
$ ct_register_agent s4x ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s4x, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, review-fix check: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, review-fix check: the agent renews while locked
```
$ -e ct_call POST /v1/token/renew "$CT_WORK/agents/s4x.token"
POST /v1/token/renew -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/renew",
  "error_code": "service_unavailable",
  "request_id": "c90386702ef9f36c"
}
[command exit status: 0]
```

### Bare-binary mode, review-fix check: the full audit entry for that refused renewal (JSON, read while locked)
```
$ -e ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(ct_val agent s4x)"
{
  "events": [
    {
      "id": "evt-000069",
      "timestamp": "2026-12-03T10:44:44.356174Z",
      "event_type": "token_renewal_failed",
      "agent_id": "spiffe://agentwrit.local/agent/p01-orch/p01-task-s4x/25de850be9200770",
      "task_id": "p01-task-s4x",
      "orch_id": "p01-orch",
      "detail": "token renewal failed for agent=spiffe://agentwrit.local/agent/p01-orch/p01-task-s4x/25de850be9200770: cancellation of the old token was not saved",
      "outcome": "denied",
      "hash": "beb56895b81413cca1b61fec144aea3d39a175ebbc2e50b9117b2211e249999e",
      "prev_hash": "14dd54ca358f0c3903b68a5aea6021e49215bcf637ef9b502136c84856214b21"
    }
  ],
  "total": 1,
  "offset": 0,
  "limit": 100
}
[command exit status: 0]
```

### Bare-binary mode, review-fix check: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

## Verdict (bare-binary mode, re-check after the review fix)

PASS — the full story again on the rebuilt compiled broker, same results on every step. Review-fix check: read in full while the database was locked, the refused renewal's audit entry says "cancellation of the old token was not saved", with no database name, file path or store message. (A fresh app name was registered for this run because a duplicate name is refused with a 500; see PC8.)

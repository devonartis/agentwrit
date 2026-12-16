# P01-S3 — An agent whose release could not be saved is told, and can try again [ACCEPTANCE]

**Persona:** Developer, emulating the agent that gives its token back (curl); Operator for the audit trail (`awrit`) · **Tool:** `curl`, `awrit` · **Mode:** both · **Draft scenario:** AC-07 · **Decisions:** D2, D3

Who: An agent that has finished its task and hands its own token back, as the docs tell it to.

What: The database is locked when the agent releases. Before the fix the broker answered "204 done" and wrote a success entry in the audit record, but after a restart the token worked again. Now the broker must answer 503, must not write a "released" success entry and must not count a release, and the token must stay valid so the agent can retry. After the database recovers the agent releases again and gets 204; a restart does not bring the token back.

Why: An agent that is told "done" when it is not leaves a live credential behind, and the audit trail says that credential was handed back. A security review reading that trail would trust a record that is wrong.

How to run: 
  1. App: `ct_register_agent s3 '["read:data:*"]'`, then `ct_valid s3` (valid=true).
  2. `ct_metric_release` (record the count, call it M).
  3. `ct_lock_db`.
  4. Developer: `ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"`.
  5. Developer: `ct_valid s3`.
  6. Operator: `ct_audit token_released agent s3`.
  7. `ct_metric_release`.
  8. `ct_unlock_db`.
  9. Developer: `ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"`.
  10. Operator: `ct_audit token_released agent s3`.
  11. `ct_metric_release`.
  12. Developer: `ct_valid s3`.
  13. `ct_restart`.
  14. Developer: `ct_valid s3`.

Expected: 
  - Step 4: HTTP 503, type `service_unavailable`, text "cancellation was not saved; retry". **Never 204.** The answer has no file path, database name, SQL text or stack trace.
  - Step 5: `s3: valid=true` (D2: left valid so the agent can retry).
  - Step 6: no event rows. Step 7: same count as step 2.
  - Step 9: HTTP 204 (the helper prints an empty body).
  - Step 10: exactly one `token_released` event with outcome `success`. Step 11: count is one higher than in step 2.
  - Step 12: `valid=false`. Step 14, after the restart: `valid=false`.
- **If it fails:** a 204 in step 4, `valid=false` in step 5, any row in step 6, a changed count in step 7, or `valid=true` in step 14 each fail the story.

## Test Output

### Container mode, step 1: app creates the agent
```
$ ct_register_agent s3 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s3, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, step 1: token valid before anything
```
$ ct_valid s3
s3: valid=true
[command exit status: 0]
```

### Container mode, step 2: releases counted so far (call it M)
```
$ ct_metric_release
releases counted: 
[command exit status: 0]
```

### Container mode, step 3: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, step 4: the agent releases its own token while the database is locked
```
$ -e ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"
POST /v1/token/release -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/release",
  "error_code": "service_unavailable",
  "request_id": "f14267cdbcd47eef"
}
[command exit status: 0]
```

### Container mode, step 5: is the token still valid, so the agent can retry?
```
$ ct_valid s3
s3: valid=true
[command exit status: 0]
```

### Container mode, step 6: audit record of successful releases for this agent (expect none)
```
$ ct_audit token_released agent s3
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode, step 7: releases counted (expect the same as step 2)
```
$ ct_metric_release
releases counted: 
[command exit status: 0]
```

### Container mode, step 8: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode, step 9: the agent releases again
```
$ -e ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"
POST /v1/token/release -> HTTP 204
[command exit status: 0]
```

### Container mode, step 10: audit record of successful releases (expect one)
```
$ ct_audit token_released agent s3
ID          TIMESTAMP                       EVENT TYPE      AGENT ID                                                              OUTCOME  DETAIL
evt-000072  2026-12-03T08:41:39.687967088Z  token_released  spiffe://agentwrit.local/agent/p01-orch/p01-task-s3/865378c0627e9e8b  success  token released | jti=fdcf2857…
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode, step 11: releases counted (expect one more than step 2)
```
$ ct_metric_release
releases counted: 1
[command exit status: 0]
```

### Container mode, step 12: token valid?
```
$ ct_valid s3
s3: valid=false
[command exit status: 0]
```

### Container mode, step 13: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode, step 14: token valid after the restart?
```
$ ct_valid s3
s3: valid=false
[command exit status: 0]
```

## Verdict (container mode)

PASS — every expectation held:
- Step 4: with the database locked the release answered HTTP 503, type `service_unavailable`, "cancellation was not saved; retry". Not 204. No file path, database name, SQL text or stack trace in the answer.
- Step 5: `s3: valid=true`. The token was left valid so the agent can retry (D2).
- Step 6: no `token_released` entry. Steps 2 and 7: the release counter was absent both times (the helper prints nothing when no release has been counted yet), so nothing was counted for the failed release.
- Step 9: after the unlock the retry answered HTTP 204.
- Steps 10 and 11: exactly one `token_released` success, and the counter went from absent to 1.
- Steps 12 and 14: `valid=false` before and after the restart.
### Bare-binary mode, step 1: app creates the agent
```
$ ct_register_agent s3 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s3, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, step 1: token valid before anything
```
$ ct_valid s3
s3: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 2: releases counted so far (call it M)
```
$ ct_metric_release
releases counted: 
[command exit status: 0]
```

### Bare-binary mode, step 3: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, step 4: the agent releases its own token while the database is locked
```
$ -e ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"
POST /v1/token/release -> HTTP 503
{
  "type": "urn:agentwrit:error:service_unavailable",
  "title": "Service Unavailable",
  "status": 503,
  "detail": "cancellation was not saved; retry",
  "instance": "/v1/token/release",
  "error_code": "service_unavailable",
  "request_id": "c0ad76db82a7ed52"
}
[command exit status: 0]
```

### Bare-binary mode, step 5: is the token still valid, so the agent can retry?
```
$ ct_valid s3
s3: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 6: audit record of successful releases for this agent (expect none)
```
$ ct_audit token_released agent s3
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Bare-binary mode, step 7: releases counted (expect the same as step 2)
```
$ ct_metric_release
releases counted: 
[command exit status: 0]
```

### Bare-binary mode, step 8: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Bare-binary mode, step 9: the agent releases again
```
$ -e ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"
POST /v1/token/release -> HTTP 204
[command exit status: 0]
```

### Bare-binary mode, step 10: audit record of successful releases (expect one)
```
$ ct_audit token_released agent s3
ID          TIMESTAMP                   EVENT TYPE      AGENT ID                                                              OUTCOME  DETAIL
evt-000052  2026-12-03T08:47:21.42801Z  token_released  spiffe://agentwrit.local/agent/p01-orch/p01-task-s3/7b82d5280ad58b53  success  token released | jti=6d092d62…
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

### Bare-binary mode, step 11: releases counted (expect one more than step 2)
```
$ ct_metric_release
releases counted: 1
[command exit status: 0]
```

### Bare-binary mode, step 12: token valid?
```
$ ct_valid s3
s3: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 13: restart the broker
```
$ ct_restart
bare broker stopped
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode, step 14: token valid after the restart?
```
$ ct_valid s3
s3: valid=false
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the same as container mode: HTTP 503 "cancellation was not saved; retry", never 204, nothing internal shown (step 4); token still valid for the retry (step 5); no `token_released` entry and the counter unchanged, absent before and after (steps 2, 6, 7); retry HTTP 204 (step 9); exactly one success entry and the counter at 1 (steps 10, 11); `valid=false` before and after the restart (steps 12, 14).

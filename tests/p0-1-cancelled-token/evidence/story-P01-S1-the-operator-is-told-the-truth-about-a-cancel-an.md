# P01-S1 — The operator is told the truth about a cancel, and the retry makes it permanent [ACCEPTANCE]

**Persona:** Operator (`awrit`); Developer for the "is it valid" questions (curl, through the helper) · **Tool:** `awrit`, `curl` · **Mode:** both · **Draft scenarios:** AC-01, AC-02, AC-03, AC-04, AC-05 · **Decisions:** D1, D3

Who: The operator, in the middle of an incident: a token has leaked and must be killed now. A resource server somewhere asks the broker whether that token is still good.

What: The database is locked, so the broker cannot save. The operator cancels the leaked token. Before the fix the tool printed a table saying "REVOKED true" and the operator walked away, but the token would work again after the next restart. Now the tool must say plainly that the cancel was not saved and to retry, and end with a failure code. The token must already be blocked while the operator retries (D1). The audit record must not claim a cancel succeeded. The error must not reveal file names, database names or SQL. The database then recovers, the operator retries, the tool reports success, and a restart does not bring the token back.

Why: If "done" is shown when it is not saved, the operator believes a stolen token is dead, leaves, and the next deploy or crash revives it. Everything the stolen token could read is exposed again with nobody watching. If the error text reveals internals, we are giving an attacker a map of the system.

How to run: 
  1. App: `ct_register_agent s1 '["read:data:*"]'`, then `ct_valid s1` (must print `valid=true`).
  2. `ct_lock_db`.
  3. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"`.
  4. Leak check on what the operator saw: `grep -c -i -E "sqlite|\.db|/data|select |insert |goroutine|panic|locked" "$CT_WORK/last.out"`.
  5. Developer: `ct_valid s1`.
  6. Operator: `ct_audit token_revoked jti s1` (the trail is read from memory, so it works while locked; see "Not confirmed" 3).
  7. `ct_unlock_db`.
  8. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"`.
  9. Developer: `ct_valid s1`.
  10. `ct_restart`.
  11. Developer: `ct_valid s1`.
  12. Operator: `ct_audit token_revoked jti s1`.

Expected: 
  - Step 3: exit code is not 0. The output says HTTP 503, names the type `service_unavailable` and says "cancellation was not saved; retry". It does **not** print a table with `REVOKED` and `true`.
  - Step 4: prints `0`. (Nothing internal shown.)
  - Step 5: `s1: valid=false`. The token is already blocked while the operator retries.
  - Step 6: no event rows (`Showing 0 of 0 events`). A failed cancel is not written down as a success.
  - Step 8: exit code 0 and a table with `REVOKED true`, level `token`, count 1.
  - Step 9: `valid=false`. Step 11 (after the restart): `valid=false`. This is the line the fix is for.
  - Step 12: exactly one `token_revoked` event with outcome `success` (from step 8 only).
- **If it fails:** a step 3 exit code of 0, a table in step 3, a row in step 6, anything but 0 in step 4, or `valid=true` in step 11 each fail the story. Record which one.

## Test Output

### Container mode, step 1: app creates the agent
```
$ ct_register_agent s1 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s1, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, step 1: token valid before anything
```
$ ct_valid s1
s1: valid=true
[command exit status: 0]
```

### Container mode, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, step 3: operator cancels the token while the database is locked
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"
Error: HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"1161be89ef5de53d"}

Usage:
  awrit revoke [flags]

Flags:
  -h, --help            help for revoke
      --level string    revocation level: token|agent|task|chain (required)
      --target string   revocation target (required)

Global Flags:
      --json   output raw JSON

HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"1161be89ef5de53d"}

exit code: 1
[command exit status: 0]
```

### Container mode, step 4: leak check on what the operator saw (expect 0)
```
$ -e grep -c -i -E "sqlite|\.db|/data|select |insert |goroutine|panic|locked" "$CT_WORK/last.out"
0
[command exit status: 1]
```

### Container mode, step 5: is the token blocked while the operator retries?
```
$ ct_valid s1
s1: valid=false
[command exit status: 0]
```

### Container mode, step 6: audit record of successful cancels for this token (expect none)
```
$ ct_audit token_revoked jti s1
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Container mode, step 7: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode, step 8: operator retries the cancel
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  b1331e77…  1
exit code: 0
[command exit status: 0]
```

### Container mode, step 9: token valid?
```
$ ct_valid s1
s1: valid=false
[command exit status: 0]
```

### Container mode, step 10: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode, step 11: token valid after the restart? (the line this fix is for)
```
$ ct_valid s1
s1: valid=false
[command exit status: 0]
```

### Container mode, step 12: audit record of successful cancels for this token (expect one)
```
$ ct_audit token_revoked jti s1
ID          TIMESTAMP                       EVENT TYPE     AGENT ID                          OUTCOME  DETAIL
evt-000022  2026-12-03T08:38:11.854704881Z  token_revoked  b1331e77…  success  revoked at level=token target=b1331e77e80a550de0b0107a36d...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

## Verdict (container mode)

PASS — every expectation held:
- Step 3: with the database locked, `awrit revoke` ended with exit code 1 and printed HTTP 503, type `service_unavailable`, "cancellation was not saved; retry". No `REVOKED true` table.
- Step 4: `0`. Nothing internal (no sqlite, file, SQL or "locked" text) reached the operator.
- Step 5: `s1: valid=false`. The token was already blocked while the operator retried (D1).
- Step 6: no `token_revoked` entries. The failed cancel was not written down as a success.
- Step 8: after the unlock the retry printed `REVOKED true`, level `token`, count 1, exit code 0.
- Steps 9 and 11: `valid=false` before and after the restart. The cancelled token did not come back, which is the bug P0-1 fixes.
- Step 12: exactly one `token_revoked` success, from step 8.
### Bare-binary mode, step 1: app creates the agent
```
$ ct_register_agent s1 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s1, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, step 1: token valid before anything
```
$ ct_valid s1
s1: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, step 3: operator cancels the token while the database is locked
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"
Error: HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"b4d528aef3142e09"}

Usage:
  awrit revoke [flags]

Flags:
  -h, --help            help for revoke
      --level string    revocation level: token|agent|task|chain (required)
      --target string   revocation target (required)

Global Flags:
      --json   output raw JSON

HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"b4d528aef3142e09"}

exit code: 1
[command exit status: 0]
```

### Bare-binary mode, step 4: leak check on what the operator saw (expect 0)
```
$ -e grep -c -i -E "sqlite|\.db|/data|select |insert |goroutine|panic|locked" "$CT_WORK/last.out"
0
[command exit status: 1]
```

### Bare-binary mode, step 5: is the token blocked while the operator retries?
```
$ ct_valid s1
s1: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 6: audit record of successful cancels for this token (expect none)
```
$ ct_audit token_revoked jti s1
ID  TIMESTAMP  EVENT TYPE  AGENT ID  OUTCOME  DETAIL
Showing 0 of 0 events (offset=0, limit=100)
[command exit status: 0]
```

### Bare-binary mode, step 7: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Bare-binary mode, step 8: operator retries the cancel
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  009b11b4…  1
exit code: 0
[command exit status: 0]
```

### Bare-binary mode, step 9: token valid?
```
$ ct_valid s1
s1: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 10: restart the broker
```
$ ct_restart
bare broker stopped
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode, step 11: token valid after the restart? (the line this fix is for)
```
$ ct_valid s1
s1: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 12: audit record of successful cancels for this token (expect one)
```
$ ct_audit token_revoked jti s1
ID          TIMESTAMP                    EVENT TYPE     AGENT ID                          OUTCOME  DETAIL
evt-000017  2026-12-03T08:45:01.166516Z  token_revoked  009b11b4…  success  revoked at level=token target=009b11b4c47fda6e79573dafe70...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the same as container mode on every step: exit code 1 with HTTP 503 "cancellation was not saved; retry" and no table (step 3); leak check 0 (step 4); `valid=false` while the operator retries (step 5); no `token_revoked` entry (step 6); the retry printed `REVOKED true`, count 1, exit code 0 (step 8); `valid=false` before and after the restart of the compiled broker (steps 9 and 11); exactly one `token_revoked` success (step 12).

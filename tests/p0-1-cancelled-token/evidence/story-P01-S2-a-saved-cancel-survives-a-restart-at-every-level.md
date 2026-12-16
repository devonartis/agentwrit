# P01-S2 — A saved cancel survives a restart at every level [ACCEPTANCE]

**Persona:** Operator (`awrit`); Developer for the "is it valid" questions · **Tool:** `awrit`, `curl` · **Mode:** both · **Draft scenario:** AC-06

Who: The operator, who can cancel one token, everything one agent holds, everything one task holds, or everything handed down from one delegating agent.

What: Five live tokens are created: one to cancel by token, one by agent, one by task, one handed down from a delegating agent (cancel by chain), and one that is never cancelled. The operator cancels each of the first four with the matching level, the database is healthy. The broker is restarted. The question "is this token valid?" is asked about all five.

Why: The fix changes how every cancel level is saved. If one level quietly stops being saved, a deploy or crash revives exactly those tokens, and nobody will notice, because the other three levels work. The fifth token proves the cancels are precise and not a blanket refusal of everything.

How to run: 
  1. App: `ct_register_agent s2a '["read:data:*"]'` (cancelled by token).
  2. App: `ct_register_agent s2b '["read:data:*"]'` (cancelled by agent).
  3. App: `ct_register_agent s2c '["read:data:*"]'` (cancelled by task).
  4. App: `ct_register_agent s2d '["read:data:*"]'` (the delegating agent), `ct_register_agent s2e '["read:data:*"]'` (receives the handed-down token), then `ct_delegate s2d s2e s2f '["read:data:customer-1"]'` (token `s2f` is the handed-down one; cancel by chain targets `s2d`).
  5. App: `ct_register_agent s2g '["read:data:*"]'` (never cancelled).
  6. Developer: `ct_valid s2a`, `ct_valid s2b`, `ct_valid s2c`, `ct_valid s2f`, `ct_valid s2g` (all five must print `valid=true`).
  7. Operator: `./bin/awrit revoke --level token --target "$(ct_val jti s2a)"`.
  8. Operator: `./bin/awrit revoke --level agent --target "$(ct_val agent s2b)"`.
  9. Operator: `./bin/awrit revoke --level task --target "$(ct_val task s2c)"`.
  10. Operator: `./bin/awrit revoke --level chain --target "$(ct_val agent s2d)"`.
  11. Developer: the same five `ct_valid` commands as step 6.
  12. `ct_restart`.
  13. Developer: the same five `ct_valid` commands again.

Expected: Steps 7 to 10 each print a table with `REVOKED true` and count 1 or more. Step 6: five times `valid=true`. Step 11 and step 13 are identical: `s2a`, `s2b`, `s2c`, `s2f` print `valid=false`; `s2g` prints `valid=true`. Run the whole story inside the token lifetime printed at registration (about two minutes of work; if time is short, shorten the story by starting again).
- **If it fails:** any of the four cancelled tokens valid after step 13, or `s2g` not valid, fails the story. Name the level.

## Test Output

### Container mode, steps 1-5: app creates agent s2a
```
$ ct_register_agent s2a ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2a, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, steps 1-5: app creates agent s2b
```
$ ct_register_agent s2b ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2b, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, steps 1-5: app creates agent s2c
```
$ ct_register_agent s2c ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2c, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, steps 1-5: app creates agent s2d
```
$ ct_register_agent s2d ["read:data:*"]
POST /v1/app/auth -> HTTP 429
POST /v1/app/launch-tokens -> HTTP 401
jq: error (at <stdin>:1): null (null) cannot be matched, as it is not a string
POST /v1/register -> HTTP 400 (agent s2d, token lasts null seconds)
[command exit status: 0]
```

### Container mode, steps 1-5: app creates agent s2e
```
$ ct_register_agent s2e ["read:data:*"]
POST /v1/app/auth -> HTTP 429
POST /v1/app/launch-tokens -> HTTP 401
jq: error (at <stdin>:1): null (null) cannot be matched, as it is not a string
POST /v1/register -> HTTP 400 (agent s2e, token lasts null seconds)
[command exit status: 0]
```

### Container mode, steps 1-5: app creates agent s2g
```
$ ct_register_agent s2g ["read:data:*"]
POST /v1/app/auth -> HTTP 429
POST /v1/app/launch-tokens -> HTTP 401
jq: error (at <stdin>:1): null (null) cannot be matched, as it is not a string
POST /v1/register -> HTTP 400 (agent s2g, token lasts null seconds)
[command exit status: 0]
```

### Container mode, step 4: agent s2d hands a narrower token to s2e (saved as s2f)
```
$ ct_delegate s2d s2e s2f ["read:data:customer-1"]
jq: error (at <stdin>:1): null (null) cannot be matched, as it is not a string
POST /v1/delegate -> HTTP 401 (delegated token saved as s2f)
[command exit status: 0]
```

### Container mode, step 6: valid before? s2a
```
$ ct_valid s2a
s2a: valid=true
[command exit status: 0]
```

### Container mode, step 6: valid before? s2b
```
$ ct_valid s2b
s2b: valid=true
[command exit status: 0]
```

### Container mode, step 6: valid before? s2c
```
$ ct_valid s2c
s2c: valid=true
[command exit status: 0]
```

### Container mode, step 6: valid before? s2f
```
$ ct_valid s2f
s2f: valid=null
[command exit status: 0]
```

### Container mode, step 6: valid before? s2g
```
$ ct_valid s2g
s2g: valid=null
[command exit status: 0]
```

### Container mode, step 7: cancel by token (s2a)
```
$ -e ./bin/awrit revoke --level token --target "$(ct_val jti s2a)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  d852cc9f…  1
[command exit status: 0]
```

### Container mode, step 8: cancel by agent (s2b)
```
$ -e ./bin/awrit revoke --level agent --target "$(ct_val agent s2b)"
REVOKED  LEVEL  TARGET                                                                 COUNT
true     agent  spiffe://agentwrit.local/agent/p01-orch/p01-task-s2b/a136615fc0ff54e7  1
[command exit status: 0]
```

### Container mode, step 9: cancel by task (s2c)
```
$ -e ./bin/awrit revoke --level task --target "$(ct_val task s2c)"
REVOKED  LEVEL  TARGET        COUNT
true     task   p01-task-s2c  1
[command exit status: 0]
```

### Container mode, step 10: cancel by chain (rooted at s2d, reaches s2f)
```
$ -e ./bin/awrit revoke --level chain --target "$(ct_val agent s2d)"
REVOKED  LEVEL  TARGET  COUNT
true     chain  null    1
[command exit status: 0]
```

### Container mode, step 11: valid after the cancels? s2a
```
$ ct_valid s2a
s2a: valid=false
[command exit status: 0]
```

### Container mode, step 11: valid after the cancels? s2b
```
$ ct_valid s2b
s2b: valid=false
[command exit status: 0]
```

### Container mode, step 11: valid after the cancels? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Container mode, step 11: valid after the cancels? s2f
```
$ ct_valid s2f
s2f: valid=null
[command exit status: 0]
```

### Container mode, step 11: valid after the cancels? s2g
```
$ ct_valid s2g
s2g: valid=null
[command exit status: 0]
```

### Container mode, step 12: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode, step 13: valid after the restart? s2a
```
$ ct_valid s2a
s2a: valid=false
[command exit status: 0]
```

### Container mode, step 13: valid after the restart? s2b
```
$ ct_valid s2b
s2b: valid=false
[command exit status: 0]
```

### Container mode, step 13: valid after the restart? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Container mode, step 13: valid after the restart? s2f
```
$ ct_valid s2f
s2f: valid=null
[command exit status: 0]
```

### Container mode, step 13: valid after the restart? s2g
```
$ ct_valid s2g
s2g: valid=null
[command exit status: 0]
```

## Verdict (container mode, first attempt)

INCOMPLETE — not a pass and not a fail of the fix. Three of the four levels were proven: the tokens cancelled by token (s2a), by agent (s2b) and by task (s2c) were valid before, refused after the cancel, and still refused after the restart.

The other two parts were never set up. After three agents, the app's own sign-in (POST /v1/app/auth) was refused with HTTP 429: the broker allows an app to sign in 10 times a minute with a burst of 3, and the helper signs the app in again for every agent. So agents s2d, s2e and s2g were not created, the delegation for the chain test failed (401), and `valid=null` for s2f and s2g means there was no token to ask about. The chain cancel in step 10 ran against "null" and proves nothing.

Next: run the story again with a pause between agent registrations, commands unchanged. The helper's repeated sign-in is noted for the test-author.

## Re-run (Container mode re-run), with a 7-second pause before each agent registration

### Container mode re-run, steps 1-5: app creates agent s2a
```
$ ct_register_agent s2a ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2a, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode re-run, steps 1-5: app creates agent s2b
```
$ ct_register_agent s2b ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2b, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode re-run, steps 1-5: app creates agent s2c
```
$ ct_register_agent s2c ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2c, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode re-run, steps 1-5: app creates agent s2d
```
$ ct_register_agent s2d ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2d, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode re-run, steps 1-5: app creates agent s2e
```
$ ct_register_agent s2e ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2e, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode re-run, steps 1-5: app creates agent s2g
```
$ ct_register_agent s2g ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2g, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode re-run, step 4: agent s2d hands a narrower token to s2e (saved as s2f)
```
$ ct_delegate s2d s2e s2f ["read:data:customer-1"]
POST /v1/delegate -> HTTP 200 (delegated token saved as s2f)
[command exit status: 0]
```

### Container mode re-run, step 6: valid before? s2a
```
$ ct_valid s2a
s2a: valid=true
[command exit status: 0]
```

### Container mode re-run, step 6: valid before? s2b
```
$ ct_valid s2b
s2b: valid=true
[command exit status: 0]
```

### Container mode re-run, step 6: valid before? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Container mode re-run, step 6: valid before? s2f
```
$ ct_valid s2f
s2f: valid=true
[command exit status: 0]
```

### Container mode re-run, step 6: valid before? s2g
```
$ ct_valid s2g
s2g: valid=true
[command exit status: 0]
```

### Container mode re-run, step 7: cancel by token (s2a)
```
$ -e ./bin/awrit revoke --level token --target "$(ct_val jti s2a)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  1f0ae91b…  1
[command exit status: 0]
```

### Container mode re-run, step 8: cancel by agent (s2b)
```
$ -e ./bin/awrit revoke --level agent --target "$(ct_val agent s2b)"
REVOKED  LEVEL  TARGET                                                                 COUNT
true     agent  spiffe://agentwrit.local/agent/p01-orch/p01-task-s2b/754d2a8d1ccb63fa  1
[command exit status: 0]
```

### Container mode re-run, step 9: cancel by task (s2c)
```
$ -e ./bin/awrit revoke --level task --target "$(ct_val task s2c)"
REVOKED  LEVEL  TARGET        COUNT
true     task   p01-task-s2c  1
[command exit status: 0]
```

### Container mode re-run, step 10: cancel by chain (rooted at s2d, reaches s2f)
```
$ -e ./bin/awrit revoke --level chain --target "$(ct_val agent s2d)"
REVOKED  LEVEL  TARGET                                                                 COUNT
true     chain  spiffe://agentwrit.local/agent/p01-orch/p01-task-s2d/a73d67d0333087c8  1
[command exit status: 0]
```

### Container mode re-run, step 11: valid after the cancels? s2a
```
$ ct_valid s2a
s2a: valid=false
[command exit status: 0]
```

### Container mode re-run, step 11: valid after the cancels? s2b
```
$ ct_valid s2b
s2b: valid=false
[command exit status: 0]
```

### Container mode re-run, step 11: valid after the cancels? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Container mode re-run, step 11: valid after the cancels? s2f
```
$ ct_valid s2f
s2f: valid=false
[command exit status: 0]
```

### Container mode re-run, step 11: valid after the cancels? s2g
```
$ ct_valid s2g
s2g: valid=true
[command exit status: 0]
```

### Container mode re-run, step 12: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode re-run, step 13: valid after the restart? s2a
```
$ ct_valid s2a
s2a: valid=false
[command exit status: 0]
```

### Container mode re-run, step 13: valid after the restart? s2b
```
$ ct_valid s2b
s2b: valid=false
[command exit status: 0]
```

### Container mode re-run, step 13: valid after the restart? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Container mode re-run, step 13: valid after the restart? s2f
```
$ ct_valid s2f
s2f: valid=false
[command exit status: 0]
```

### Container mode re-run, step 13: valid after the restart? s2g
```
$ ct_valid s2g
s2g: valid=true
[command exit status: 0]
```

## Verdict (container mode, first attempt and re-run together)

PASS, with one expectation not met as written and explained.

- Cancel by token (s2a) and by agent (s2b): valid before, refused after the cancel, still refused after the restart. Shown in both runs.
- Cancel by chain (rooted at s2d, reaching the handed-down token s2f): in the re-run s2f was valid before, refused after the cancel and still refused after the restart.
- Cancel by task (s2c): in the first attempt s2c was valid before, refused after the cancel and still refused after the restart.
- The never-cancelled token (s2g) stayed valid through the cancels and the restart, so the refusals are precise, not a blanket block.

Not met as written: in the re-run, step 6 expected all five tokens valid, but s2c was already refused. The helper gives every agent named s2c the same task id (`p01-task-s2c`), and the task-level cancel from the first attempt was still in force: it had been saved and had survived the restart in between. That refusal is itself evidence the task cancel was saved, but it means the re-run could not show the valid-to-refused change for the task level; the first attempt shows it.

For the test-author (story design, not the fix): the helper signs the app in for every agent, which hits the app sign-in limit when a story creates more than three agents quickly; and task ids repeat across runs.
## Re-run (Bare-binary mode), with a 7-second pause before each agent registration

### Bare-binary mode, steps 1-5: app creates agent s2a
```
$ ct_register_agent s2a ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2a, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, steps 1-5: app creates agent s2b
```
$ ct_register_agent s2b ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2b, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, steps 1-5: app creates agent s2c
```
$ ct_register_agent s2c ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2c, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, steps 1-5: app creates agent s2d
```
$ ct_register_agent s2d ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2d, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, steps 1-5: app creates agent s2e
```
$ ct_register_agent s2e ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2e, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, steps 1-5: app creates agent s2g
```
$ ct_register_agent s2g ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s2g, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, step 4: agent s2d hands a narrower token to s2e (saved as s2f)
```
$ ct_delegate s2d s2e s2f ["read:data:customer-1"]
POST /v1/delegate -> HTTP 200 (delegated token saved as s2f)
[command exit status: 0]
```

### Bare-binary mode, step 6: valid before? s2a
```
$ ct_valid s2a
s2a: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 6: valid before? s2b
```
$ ct_valid s2b
s2b: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 6: valid before? s2c
```
$ ct_valid s2c
s2c: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 6: valid before? s2f
```
$ ct_valid s2f
s2f: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 6: valid before? s2g
```
$ ct_valid s2g
s2g: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 7: cancel by token (s2a)
```
$ -e ./bin/awrit revoke --level token --target "$(ct_val jti s2a)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  52e66863…  1
[command exit status: 0]
```

### Bare-binary mode, step 8: cancel by agent (s2b)
```
$ -e ./bin/awrit revoke --level agent --target "$(ct_val agent s2b)"
REVOKED  LEVEL  TARGET                                                                 COUNT
true     agent  spiffe://agentwrit.local/agent/p01-orch/p01-task-s2b/78ed12f8572ebd4a  1
[command exit status: 0]
```

### Bare-binary mode, step 9: cancel by task (s2c)
```
$ -e ./bin/awrit revoke --level task --target "$(ct_val task s2c)"
REVOKED  LEVEL  TARGET        COUNT
true     task   p01-task-s2c  1
[command exit status: 0]
```

### Bare-binary mode, step 10: cancel by chain (rooted at s2d, reaches s2f)
```
$ -e ./bin/awrit revoke --level chain --target "$(ct_val agent s2d)"
REVOKED  LEVEL  TARGET                                                                 COUNT
true     chain  spiffe://agentwrit.local/agent/p01-orch/p01-task-s2d/889a5a9221ccdd44  1
[command exit status: 0]
```

### Bare-binary mode, step 11: valid after the cancels? s2a
```
$ ct_valid s2a
s2a: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 11: valid after the cancels? s2b
```
$ ct_valid s2b
s2b: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 11: valid after the cancels? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 11: valid after the cancels? s2f
```
$ ct_valid s2f
s2f: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 11: valid after the cancels? s2g
```
$ ct_valid s2g
s2g: valid=true
[command exit status: 0]
```

### Bare-binary mode, step 12: restart the broker
```
$ ct_restart
bare broker stopped
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode, step 13: valid after the restart? s2a
```
$ ct_valid s2a
s2a: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 13: valid after the restart? s2b
```
$ ct_valid s2b
s2b: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 13: valid after the restart? s2c
```
$ ct_valid s2c
s2c: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 13: valid after the restart? s2f
```
$ ct_valid s2f
s2f: valid=false
[command exit status: 0]
```

### Bare-binary mode, step 13: valid after the restart? s2g
```
$ ct_valid s2g
s2g: valid=true
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — on a fresh database, in one run: all five tokens valid before (step 6); each of the four cancels printed `REVOKED true`, count 1 (steps 7 to 10); after the cancels and again after the restart of the compiled broker, the tokens cancelled by token (s2a), agent (s2b), task (s2c) and chain (s2f, handed down from s2d) were refused, and the never-cancelled token (s2g) stayed valid (steps 11 and 13 identical). The 7-second pause between agent registrations (see the container section) was kept.

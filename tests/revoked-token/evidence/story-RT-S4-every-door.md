# RT-S4: every protected door records itself [ACCEPTANCE]

**Who:** Security reviewer

**What:** One cancelled agent tries renew, hand-over and release.

**Why:** A door that does not record is a door an attacker can try unnoticed.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s4` with a broker running (see `user-stories.md`).

**Expected:** Three refusals, three events each naming its path, no token_released.

## container mode (2026-12-23T06:27Z, commit 1870b8e)

```
agent s4 registered
$ ./bin/awrit revoke --level agent --target spiffe://agentwrit.local/agent/rt-orch/rt-s4/ef6ce8a82f39236a
REVOKED  LEVEL  TARGET                                                         COUNT
true     agent  spiffe://agentwrit.local/agent/rt-orch/rt-s4/ef6ce8a82f39236a  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"93f85cb12e9444db"}
$ POST /v1/delegate <token>
POST /v1/delegate -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/delegate","error_code":"unauthorized","request_id":"4f42f95161c2ea57"}
$ POST /v1/token/release <token>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/release","error_code":"unauthorized","request_id":"21b6a3634843ec4a"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/ef6ce8a82f39236a task=rt-s4 orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/ef6ce8a82f39236a task=rt-s4 orch=rt-orch outcome=denied resource=/v1/delegate detail=revoked token used | path=/v1/delegate
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/ef6ce8a82f39236a task=rt-s4 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
token_released for this agent: 0
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
agent s4 registered
$ ./bin/awrit revoke --level agent --target spiffe://agentwrit.local/agent/rt-orch/rt-s4/a5b5a8f4a373ef9d
REVOKED  LEVEL  TARGET                                                         COUNT
true     agent  spiffe://agentwrit.local/agent/rt-orch/rt-s4/a5b5a8f4a373ef9d  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"817edd55771755fa"}
$ POST /v1/delegate <token>
POST /v1/delegate -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/delegate","error_code":"unauthorized","request_id":"b1bd5a3c4c754064"}
$ POST /v1/token/release <token>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/release","error_code":"unauthorized","request_id":"520443954c5e93f0"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/a5b5a8f4a373ef9d task=rt-s4 orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/a5b5a8f4a373ef9d task=rt-s4 orch=rt-orch outcome=denied resource=/v1/delegate detail=revoked token used | path=/v1/delegate
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/a5b5a8f4a373ef9d task=rt-s4 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
token_released for this agent: 0
```

## Verdict

PASS in both modes: three refusals, three events each naming its own path, no token_released.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
agent s4 registered
$ ./bin/awrit revoke --level agent --target spiffe://agentwrit.local/agent/rt-orch/rt-s4/7c552165c9517f35
REVOKED  LEVEL  TARGET                                                         COUNT
true     agent  spiffe://agentwrit.local/agent/rt-orch/rt-s4/7c552165c9517f35  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"a529adb353c10751"}
$ POST /v1/delegate <token>
POST /v1/delegate -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/delegate","error_code":"unauthorized","request_id":"22d0d97cf46f6a99"}
$ POST /v1/token/release <token>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/release","error_code":"unauthorized","request_id":"174dc8f64d80ba49"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/7c552165c9517f35 task=rt-s4 orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/7c552165c9517f35 task=rt-s4 orch=rt-orch outcome=denied resource=/v1/delegate detail=revoked token used | path=/v1/delegate
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s4/7c552165c9517f35 task=rt-s4 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
token_released for this agent: 0
```

## Verdict, container run at a2be1d3

PASS: three refusals, three events each naming its own path, no token_released.

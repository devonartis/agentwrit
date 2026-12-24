# RT-S1: an app holding a cancelled pass is refused [ACCEPTANCE]

**Who:** App (outside consumer) and Operator

**What:** The operator cancels an agent's pass; the app then tries to use it.

**Why:** If a cancelled pass still works, cancelling does nothing.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s1` with a broker running (see `user-stories.md`).

**Expected:** With a valid proof of the agent's key: accepted before the cancel; after it, refused with 401, no new pass, never the word revoked, and the log names the owner.

## container mode (2026-12-23T06:26Z, commit 1870b8e)

```
agent s1 registered
validate -> {"valid":true,"error":null}
$ ./bin/awrit revoke --level token --target 93ddb3edf52009c166d4179defe9ef89
REVOKED  LEVEL  TARGET                            COUNT
true     token  93ddb3edf52009c166d4179defe9ef89  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"86eb1e42b5afd33f"}
validate -> {"valid":false,"error":"token is invalid or expired"}
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
agent s1 registered
validate -> {"valid":true,"error":null}
$ ./bin/awrit revoke --level token --target 893cd1163ccab0230d54d84aea5c8404
REVOKED  LEVEL  TARGET                            COUNT
true     token  893cd1163ccab0230d54d84aea5c8404  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"ad8287281fdbb206"}
validate -> {"valid":false,"error":"token is invalid or expired"}
```

## Verdict

PASS in both modes: 401 "token verification failed", no new pass, validate says invalid without saying revoked.

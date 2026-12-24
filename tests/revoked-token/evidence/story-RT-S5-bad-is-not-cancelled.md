# RT-S5: bad passes are not reported as cancelled ones [ACCEPTANCE]

**Who:** Security reviewer and Operator

**What:** Send expired, altered and junk passes, including cancelled ones that are also altered or expired.

**Why:** A forged pass could otherwise put an innocent agent's name in the log.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s5` with a broker running (see `user-stories.md`).

**Expected:** All refused; each adds one token_auth_failed and no token_revoked_access.

## container mode (2026-12-23T06:27Z, commit 1870b8e)

```
agent s5x registered
agent s5c registered
$ ./bin/awrit revoke --level token --target 18c307ddbc1bcefa9e5c4e3c05270824
REVOKED  LEVEL  TARGET                            COUNT
true     token  18c307ddbc1bcefa9e5c4e3c05270824  1
[exit 0]
agent s5ce registered
$ ./bin/awrit revoke --level token --target b2eacba14b3c2aecbcea54ef3d70a782
REVOKED  LEVEL  TARGET                            COUNT
true     token  b2eacba14b3c2aecbcea54ef3d70a782  1
[exit 0]
--- expired
totals: token_revoked_access=10 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"9a3f3786d08cb41e"}
totals: token_revoked_access=10 token_auth_failed=2
--- altered
totals: token_revoked_access=10 token_auth_failed=2
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"b21f8d871d1e326c"}
totals: token_revoked_access=10 token_auth_failed=3
--- junk
totals: token_revoked_access=10 token_auth_failed=3
$ POST /v1/token/renew not-a-real-token
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"c062226306d1f20b"}
totals: token_revoked_access=10 token_auth_failed=4
--- altered-cancelled
totals: token_revoked_access=10 token_auth_failed=4
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"ab40d73ee918c391"}
totals: token_revoked_access=10 token_auth_failed=5
--- cancelled-and-expired
totals: token_revoked_access=10 token_auth_failed=5
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"e5d9af20b91c2f86"}
totals: token_revoked_access=10 token_auth_failed=6
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
agent s5x registered
agent s5c registered
$ ./bin/awrit revoke --level token --target 2b5a41bd03b12370b4bbdcea09d80da6
REVOKED  LEVEL  TARGET                            COUNT
true     token  2b5a41bd03b12370b4bbdcea09d80da6  1
[exit 0]
agent s5ce registered
$ ./bin/awrit revoke --level token --target 021f814b8e92e059f10a093ae1897205
REVOKED  LEVEL  TARGET                            COUNT
true     token  021f814b8e92e059f10a093ae1897205  1
[exit 0]
--- expired
totals: token_revoked_access=10 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"609073b9000ad0ef"}
totals: token_revoked_access=10 token_auth_failed=2
--- altered
totals: token_revoked_access=10 token_auth_failed=2
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"d0a6272b70ed84f1"}
totals: token_revoked_access=10 token_auth_failed=3
--- junk
totals: token_revoked_access=10 token_auth_failed=3
$ POST /v1/token/renew not-a-real-token
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"4a278d52b9626c0a"}
totals: token_revoked_access=10 token_auth_failed=4
--- altered-cancelled
totals: token_revoked_access=10 token_auth_failed=4
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"4416c1137e9252e0"}
totals: token_revoked_access=10 token_auth_failed=5
--- cancelled-and-expired
totals: token_revoked_access=10 token_auth_failed=5
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"0c383f65e845a643"}
totals: token_revoked_access=10 token_auth_failed=6
```

## Verdict

PASS in both modes: each bad pass added one token_auth_failed and no token_revoked_access.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
agent s5x registered
agent s5c registered
$ ./bin/awrit revoke --level token --target 5912ad5708630a42589ebb60d0ef0fbd
REVOKED  LEVEL  TARGET                            COUNT
true     token  5912ad5708630a42589ebb60d0ef0fbd  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
agent s5ce registered
$ ./bin/awrit revoke --level token --target 596073b13ab8184d2bb4b20fc242416a
REVOKED  LEVEL  TARGET                            COUNT
true     token  596073b13ab8184d2bb4b20fc242416a  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
--- expired
totals: token_revoked_access=10 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"2960fe5b7e4105e1"}
totals: token_revoked_access=10 token_auth_failed=2
--- altered
totals: token_revoked_access=10 token_auth_failed=2
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"454793b128a154e7"}
totals: token_revoked_access=10 token_auth_failed=3
--- junk
totals: token_revoked_access=10 token_auth_failed=3
$ POST /v1/token/renew not-a-real-token
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"df3412f892073ce8"}
totals: token_revoked_access=10 token_auth_failed=4
--- altered-cancelled
totals: token_revoked_access=10 token_auth_failed=4
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"818d8732b487de5d"}
totals: token_revoked_access=10 token_auth_failed=5
--- cancelled-and-expired
totals: token_revoked_access=10 token_auth_failed=5
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"b061bd3520169f0f"}
totals: token_revoked_access=10 token_auth_failed=6
```

## Verdict, container run at a2be1d3

PASS: each bad pass added one token_auth_failed and no token_revoked_access.

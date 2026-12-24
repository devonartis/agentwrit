# RT-S2: a thief learns nothing [ACCEPTANCE]

**Who:** Security reviewer

**What:** Compare the answer for a cancelled pass with the answer for junk.

**Why:** A different answer tells a thief the pass was real and has been noticed.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s2` with a broker running (see `user-stories.md`).

**Expected:** Same status and same body apart from the request id.

## container mode (2026-12-23T06:26Z, commit 1870b8e)

```
agent s2 registered
$ ./bin/awrit revoke --level token --target 7e7a3fa2da6a57e9f1734d06ed8efc53
REVOKED  LEVEL  TARGET                            COUNT
true     token  7e7a3fa2da6a57e9f1734d06ed8efc53  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"detail":"token verification failed","error_code":"unauthorized","instance":"/v1/token/renew","status":401,"title":"Unauthorized","type":"urn:agentwrit:error:unauthorized"}
$ POST /v1/token/renew not-a-real-token
POST /v1/token/renew -> HTTP 401
{"detail":"token verification failed","error_code":"unauthorized","instance":"/v1/token/renew","status":401,"title":"Unauthorized","type":"urn:agentwrit:error:unauthorized"}
$ diff $RT_WORK/s2-a $RT_WORK/s2-b
[exit 0]
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
agent s2 registered
$ ./bin/awrit revoke --level token --target 8b3055e270d92d85fef2da33758baae7
REVOKED  LEVEL  TARGET                            COUNT
true     token  8b3055e270d92d85fef2da33758baae7  1
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"detail":"token verification failed","error_code":"unauthorized","instance":"/v1/token/renew","status":401,"title":"Unauthorized","type":"urn:agentwrit:error:unauthorized"}
$ POST /v1/token/renew not-a-real-token
POST /v1/token/renew -> HTTP 401
{"detail":"token verification failed","error_code":"unauthorized","instance":"/v1/token/renew","status":401,"title":"Unauthorized","type":"urn:agentwrit:error:unauthorized"}
$ diff $RT_WORK/s2-a $RT_WORK/s2-b
[exit 0]
```

## Verdict

PASS in both modes: the two answers are identical apart from the request id (diff is empty).

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
agent s2 registered
$ ./bin/awrit revoke --level token --target c62cebf97ba087018bcbbb5265ce39e6
REVOKED  LEVEL  TARGET                            COUNT
true     token  c62cebf97ba087018bcbbb5265ce39e6  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"detail":"token verification failed","error_code":"unauthorized","instance":"/v1/token/renew","status":401,"title":"Unauthorized","type":"urn:agentwrit:error:unauthorized"}
$ POST /v1/token/renew not-a-real-token
POST /v1/token/renew -> HTTP 401
{"detail":"token verification failed","error_code":"unauthorized","instance":"/v1/token/renew","status":401,"title":"Unauthorized","type":"urn:agentwrit:error:unauthorized"}
$ diff $RT_WORK/s2-a $RT_WORK/s2-b
[exit 0]
```

## Verdict, container run at a2be1d3

PASS: the two answers are identical apart from the request id (diff is empty).

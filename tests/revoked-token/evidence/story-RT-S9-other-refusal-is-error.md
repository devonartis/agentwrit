# RT-S9: a refusal for another reason stays an error [ACCEPTANCE]

**Who:** Operator

**What:** The broker is restarted expecting a different audience. The agent releases its live pass with its key, and the operator releases a live app pass, which names no key. The broker is restored and the agent's pass cancelled.

**Why:** Calling that "nothing to release" would hide a live pass.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s9` with a broker running (see `user-stories.md`).

**Expected:** Both refused with token audience mismatch, never nothing to release; after restoring the broker both passes work. After the cancel the same release gets the cancelled answer, and the log names the owner.

## container mode (2026-12-23T06:27Z, commit 1870b8e)

```
agent s9 registered
--- broker restarted with AA_AUDIENCE=rt-aud-other
 Container agentwrit-broker-1 Started 
broker healthy
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"ddf007e572e02932"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"ddf007e572e02932"}

[exit 1]
--- broker restored
 Container agentwrit-broker-1 Started 
broker healthy
validate -> {"valid":true,"error":null}
```

## container mode (2026-12-23T06:28Z, commit 1870b8e)

```
agent s9 registered
--- broker restarted with AA_AUDIENCE=rt-aud-other
 Container fix1rt-broker-1 Started 
broker healthy
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"12b2e9a81395ccc0"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"12b2e9a81395ccc0"}

[exit 1]
--- broker restored
 Container fix1rt-broker-1 Started 
broker healthy
validate -> {"valid":true,"error":null}
```

## bare mode (2026-12-23T06:29Z, commit 1870b8e)

```
broker healthy
app registered: ras-4794440f491a
app signed in
agent s9 registered
--- broker restarted with AA_AUDIENCE=rt-aud-other
broker healthy
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"d1b983d98675a87e"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"d1b983d98675a87e"}

[exit 1]
--- broker restored
broker healthy
validate -> {"valid":true,"error":null}
```

## Verdict

PASS in both modes on the last run of each: exit 1 with token audience mismatch; valid again after the restore. The first container run is not valid evidence: the runner restarted the default Docker project instead of the test stack, so the audience was never changed on the broker under test. The runner was fixed and the story run again.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
agent s9 registered
PASS  outside service, before the restart: accepted
--- broker restarted with AA_AUDIENCE=rt-aud-other
 Container revokedtoken-broker-1 Started 
broker healthy
$ POST /v1/token/release <token> <proof of the agent's key>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"233fcbcf84216184"}
PASS  the agent releases its pass with its key: 401 token audience mismatch
--- the operator releases the app's live pass
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"eea2edbc7b2cdb48"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"eea2edbc7b2cdb48"}

[exit 1]
PASS  awrit exit code: 1
PASS  awrit names the refusal: yes
PASS  awrit says nothing to release: no
--- broker restored
 Container revokedtoken-broker-1 Started 
broker healthy
PASS  outside service, the agent's pass after the restore: accepted
PASS  outside service, the app's pass after the restore: accepted
--- the operator cancels the agent's pass; the agent tries the same release
$ ./bin/awrit revoke --level token --target 60ca4e26ddc9dd62126524b45a47e694
REVOKED  LEVEL  TARGET                            COUNT
true     token  60ca4e26ddc9dd62126524b45a47e694  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ POST /v1/token/release <token> <proof of the agent's key>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/release","error_code":"unauthorized","request_id":"841ff4392ceeef78"}
PASS  the same release after the cancel: 401 token verification failed
PASS  outside service, after the cancel: refused: token is invalid or expired
PASS  the log names the owner, once: token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s9/c1e837395893ac3f task=rt-s9 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## Verdict, container run at a2be1d3

PASS: all 10 checks. Both live passes were refused for the audience, awrit did not say "nothing to release", and both worked again after the restore. Only the cancel then changed the agent's answer, and the log names the owner.

## bare mode (2026-12-24T00:52Z, commit 8e6b8f9)

```
agent s9 registered
PASS  outside service, before the restart: accepted
--- broker restarted with AA_AUDIENCE=rt-aud-other
broker healthy
$ POST /v1/token/release <token> <proof of the agent's key>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"30e76504c11376e0"}
PASS  the agent releases its pass with its key: 401 token audience mismatch
--- the operator releases the app's live pass
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"577429a66c6c0cc8"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token audience mismatch","instance":"/v1/token/release","error_code":"unauthorized","request_id":"577429a66c6c0cc8"}

[exit 1]
PASS  awrit exit code: 1
PASS  awrit names the refusal: yes
PASS  awrit says nothing to release: no
--- broker restored
broker healthy
PASS  outside service, the agent's pass after the restore: accepted
PASS  outside service, the app's pass after the restore: accepted
--- the operator cancels the agent's pass; the agent tries the same release
$ ./bin/awrit revoke --level token --target 65e90c37cf23e8b8f80ad17410fa2302
REVOKED  LEVEL  TARGET                            COUNT
true     token  65e90c37cf23e8b8f80ad17410fa2302  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ POST /v1/token/release <token> <proof of the agent's key>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/release","error_code":"unauthorized","request_id":"ab5a05384e19931f"}
PASS  the same release after the cancel: 401 token verification failed
PASS  outside service, after the cancel: refused: token is invalid or expired
PASS  the log names the owner, once: token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s9/c6e1781b743c7959 task=rt-s9 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## Verdict, bare run at 8e6b8f9

PASS: all 10 checks, the same results as in the container.

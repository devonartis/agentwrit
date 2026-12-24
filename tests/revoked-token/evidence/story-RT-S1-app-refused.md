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

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
agent s1 registered
PASS  outside service, before the cancel: accepted
$ ./bin/awrit revoke --level token --target 28d7c3035a446227a93b45cb137ab109
REVOKED  LEVEL  TARGET                            COUNT
true     token  28d7c3035a446227a93b45cb137ab109  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ POST /v1/token/renew <token> <proof of the agent's key>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"1137ca4135ce8a1d"}
PASS  renew after the cancel: 401 token verification failed
PASS  a new pass was given: no
PASS  the answer says revoked: no
PASS  outside service, after the cancel: refused: token is invalid or expired
PASS  the log names the owner, once: token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s1/638849ba4e90925b task=rt-s1 orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
```

## Verdict, container run at a2be1d3

PASS: all 6 checks. With the same valid proof of the agent's key the pass worked before the cancel and was refused after it, and the log names the owner. The runs above this one, from before live passes needed a proof, are kept as history.

## bare mode (2026-12-24T00:52Z, commit 8e6b8f9)

```
agent s1 registered
PASS  outside service, before the cancel: accepted
$ ./bin/awrit revoke --level token --target 5b1c9fb0064c8e8570f3dc6c2009141a
REVOKED  LEVEL  TARGET                            COUNT
true     token  5b1c9fb0064c8e8570f3dc6c2009141a  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ POST /v1/token/renew <token> <proof of the agent's key>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"148ec655239c002f"}
PASS  renew after the cancel: 401 token verification failed
PASS  a new pass was given: no
PASS  the answer says revoked: no
PASS  outside service, after the cancel: refused: token is invalid or expired
PASS  the log names the owner, once: token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s1/64e13508799c6852 task=rt-s1 orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
```

## Verdict, bare run at 8e6b8f9

PASS: all 6 checks, the same results as in the container.

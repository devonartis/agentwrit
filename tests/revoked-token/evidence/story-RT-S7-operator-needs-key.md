# RT-S7: the operator cannot release a live agent pass without its key [ACCEPTANCE]

**Who:** Operator

**What:** The operator runs awrit token release on a live pass, then cancels the pass and runs it again.

**Why:** Saying "nothing to release" about a live pass would leave it in use.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s7` with a broker running (see `user-stories.md`).

**Expected:** Live pass: an error (invalid authorization scheme; without a proof, invalid_key_proof) and the pass still works. Cancelled pass: nothing to release, refused everywhere, and the log names the owner.

## container mode (2026-12-23T06:27Z, commit 1870b8e)

```
$ rt_client agent k-container
== Agent k-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=k-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint eQrdYUCzqVJ5yvoqpnetN2diJC1VHvbjnXc504LlOYw, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/k-container/16cecc4a8c5caa03
   note:    expires_in 300; key fingerprint eQrdYUCzqVJ5yvoqpnetN2diJC1VHvbjnXc504LlOYw
   note:    token cnf.jkt: eQrdYUCzqVJ5yvoqpnetN2diJC1VHvbjnXc504LlOYw
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"b452f2ed003bee7e"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"b452f2ed003bee7e"}

[exit 1]
validate -> {"valid":true,"error":null}
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
$ rt_client agent k-bare
== Agent k-bare joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=k-bare scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint z5DO28cwe-Y53RkvgtDsnFysvz7feQgKPjvSactp6JA, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/k-bare/f82496efd8458a67
   note:    expires_in 300; key fingerprint z5DO28cwe-Y53RkvgtDsnFysvz7feQgKPjvSactp6JA
   note:    token cnf.jkt: z5DO28cwe-Y53RkvgtDsnFysvz7feQgKPjvSactp6JA
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"df4a97c80121c909"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"df4a97c80121c909"}

[exit 1]
validate -> {"valid":true,"error":null}
```

## Verdict

PASS in both modes: exit 1 with invalid_key_proof; the pass stayed valid.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
agent s7 registered
PASS  outside service, before the release: accepted
--- the operator releases the live pass
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"invalid authorization scheme","instance":"/v1/token/release","error_code":"unauthorized","request_id":"0a4de0659ba78290"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"invalid authorization scheme","instance":"/v1/token/release","error_code":"unauthorized","request_id":"0a4de0659ba78290"}

[exit 1]
PASS  awrit exit code: 1
PASS  awrit names the refusal: yes
PASS  awrit says nothing to release: no
--- the same pass sent the agent's way, but without the key
$ POST /v1/token/release <token as DPoP, no proof>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"ef6dc9a20b794696"}
PASS  release without the key: 401 invalid_key_proof
PASS  outside service, after both refusals: accepted
--- the operator cancels the pass, then releases it
$ ./bin/awrit revoke --level token --target 3de9f1994d1a31fc017e3f019de59b17
REVOKED  LEVEL  TARGET                            COUNT
true     token  3de9f1994d1a31fc017e3f019de59b17  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
PASS  awrit exit code: 0
PASS  awrit says nothing to release: yes
PASS  outside service, after the cancel: refused: token is invalid or expired
PASS  the log names the owner, once: token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s7/6c46bc4d938d5469 task=rt-s7 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## Verdict, container run at a2be1d3

PASS: all 10 checks. The live pass could not be released without its key and kept working; once cancelled, awrit said there was nothing to release and the log names the owner. The refusal of a live pass now reads "invalid authorization scheme"; the runs above this one show the older wording and are kept as history.

## bare mode (2026-12-24T00:52Z, commit 8e6b8f9)

```
agent s7 registered
PASS  outside service, before the release: accepted
--- the operator releases the live pass
$ ./bin/awrit token release --token <token>
Error: HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"invalid authorization scheme","instance":"/v1/token/release","error_code":"unauthorized","request_id":"813b20fda907e751"}

Usage:
  awrit token release [flags]

Flags:
  -h, --help           help for release
      --token string   the agent JWT to release (required)

Global Flags:
      --json   output raw JSON

HTTP 401: {"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"invalid authorization scheme","instance":"/v1/token/release","error_code":"unauthorized","request_id":"813b20fda907e751"}

[exit 1]
PASS  awrit exit code: 1
PASS  awrit names the refusal: yes
PASS  awrit says nothing to release: no
--- the same pass sent the agent's way, but without the key
$ POST /v1/token/release <token as DPoP, no proof>
POST /v1/token/release -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"proof of the agent's key is missing or invalid","instance":"/v1/token/release","error_code":"invalid_key_proof","request_id":"414c4e92420871c6"}
PASS  release without the key: 401 invalid_key_proof
PASS  outside service, after both refusals: accepted
--- the operator cancels the pass, then releases it
$ ./bin/awrit revoke --level token --target 832d4b02cefd28f9c17a53ca1d6253bf
REVOKED  LEVEL  TARGET                            COUNT
true     token  832d4b02cefd28f9c17a53ca1d6253bf  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
PASS  awrit exit code: 0
PASS  awrit says nothing to release: yes
PASS  outside service, after the cancel: refused: token is invalid or expired
PASS  the log names the owner, once: token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s7/8de653b96a7976cb task=rt-s7 orch=rt-orch outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## Verdict, bare run at 8e6b8f9

PASS: all 10 checks, the same results as in the container.

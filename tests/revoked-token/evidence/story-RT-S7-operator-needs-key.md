# RT-S7: the operator cannot release a live agent pass without its key [ACCEPTANCE]

**Who:** Operator

**What:** The operator runs awrit token release on a live pass.

**Why:** Saying "nothing to release" about a live pass would leave it in use.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s7` with a broker running (see `user-stories.md`).

**Expected:** An error naming invalid_key_proof; the pass stays valid.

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

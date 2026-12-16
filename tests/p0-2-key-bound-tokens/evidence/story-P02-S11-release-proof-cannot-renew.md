# P02-S11 — A proof made for release cannot renew [ACCEPTANCE] (AC-11)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, holding a captured proof that was meant for the "release" action.

**What:** The agent makes a proof for releasing its token but does not send it. The reviewer sends that proof to the renewal route instead, with the agent's token.

**Why:** If a proof worked on any route, a captured "cancel my token" proof could be turned into "give me a fresh token", and a thief could take over.

**How to run:** Source the environment file. `p02 agent s11`, `p02 make-proof s11 --route release --save r11`, `p02 replay s11 renew --proof-label r11`, `p02 show s11`.

**Expected:** HTTP 401 `invalid_key_proof`; the agent's token is still valid afterwards.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:56:09Z, branch commit dd5c9e0.

```
$ p02 agent s11
== Agent s11 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s11 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint U8a1T3ohhhNmm-z2ilpCL-Bk-nAGbMgXLyui3mKToXs, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s11/69d135fa8af9fac1
   note:    expires_in 300; key fingerprint U8a1T3ohhhNmm-z2ilpCL-Bk-nAGbMgXLyui3mKToXs
   note:    token cnf.jkt: U8a1T3ohhhNmm-z2ilpCL-Bk-nAGbMgXLyui3mKToXs
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 make-proof s11 --route release --save r11
== s11 makes a release proof and saves it as 'r11' (not sent)  [agent]
   note:    proof eyJ0eXAiOi…(476 chars) for token eyJhbGciOi…(672 chars), path /v1/token/release

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 replay s11 renew --proof-label r11
== Reviewer sends saved proof 'r11' (made for release) to renew with s11's current token  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); saved proof eyJ0eXAiOi…(476 chars)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s11's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s11
== Check s11's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s11/69d135fa8af9fac1
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid fe74a97083352ed47c36baa4511d65bf; session_exp 1797461770
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt U8a1T3ohhhNmm-z2ilpCL-Bk-nAGbMgXLyui3mKToXs
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s11's key fingerprint: expected U8a1T3ohhhNmm-z2ilpCL-Bk-nAGbMgXLyui3mKToXs, got U8a1T3ohhhNmm-z2ilpCL-Bk-nAGbMgXLyui3mKToXs: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — A proof the agent made for release, sent to the renew route with the agent's token, was refused with HTTP 401 invalid_key_proof; the token is still valid: yes.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:27Z, branch commit dd5c9e0.

```
$ p02 agent s11
== Agent s11 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s11 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint ZiWxB6KKKWP2M3EMAc80LdiuVqG7Y4K4-QGD4ry4ZCM, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s11/731b0af23849ea95
   note:    expires_in 300; key fingerprint ZiWxB6KKKWP2M3EMAc80LdiuVqG7Y4K4-QGD4ry4ZCM
   note:    token cnf.jkt: ZiWxB6KKKWP2M3EMAc80LdiuVqG7Y4K4-QGD4ry4ZCM
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 make-proof s11 --route release --save r11
== s11 makes a release proof and saves it as 'r11' (not sent)  [agent]
   note:    proof eyJ0eXAiOi…(476 chars) for token eyJhbGciOi…(672 chars), path /v1/token/release

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 replay s11 renew --proof-label r11
== Reviewer sends saved proof 'r11' (made for release) to renew with s11's current token  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); saved proof eyJ0eXAiOi…(476 chars)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s11's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s11
== Check s11's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s11/731b0af23849ea95
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 8697908ec544c4ad594877517331a697; session_exp 1797461967
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt ZiWxB6KKKWP2M3EMAc80LdiuVqG7Y4K4-QGD4ry4ZCM
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s11's key fingerprint: expected ZiWxB6KKKWP2M3EMAc80LdiuVqG7Y4K4-QGD4ry4ZCM, got ZiWxB6KKKWP2M3EMAc80LdiuVqG7Y4K4-QGD4ry4ZCM: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — The release proof sent to the renew route was refused with HTTP 401 invalid_key_proof; the token still valid: yes.

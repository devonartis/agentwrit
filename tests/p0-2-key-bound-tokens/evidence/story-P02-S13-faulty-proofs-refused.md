# P02-S13 — A proof that breaks a rule is refused [ACCEPTANCE] (AC-13)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, trying the six known ways to bend a proof, each made with the agent's own key.

**What:** Six renewals, each with one fault: the proof's type is not "dpop+jwt"; the algorithm says "none" (no signature at all); the fingerprint of the token is missing; the proof says the request is a GET; the signature was made over different content; the "proof" is really the agent's old registration signature.

**Why:** Each is a known trick against signed tokens. If the broker accepted any one of them, the check could be bypassed without the key, or with something the key signed long ago.

**How to run:** Source the environment file. `p02 agent s13`, then `p02 renew s13 --proof fault:typ`, `fault:alg-none`, `fault:no-ath`, `fault:method-get`, `fault:other-content`, `fault:registration-signature`, then `p02 show s13`.

**Expected:** All six refused with HTTP 401 `invalid_key_proof`, the token still valid after each; the final check says valid: yes.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:56:54Z, branch commit dd5c9e0.

```
$ p02 agent s13
== Agent s13 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s13 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint bml8dxK-0h66RBTCzFBDAMVvGKKf3pqbKB7itRs92L4, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s13/2eb4670de857ad6c
   note:    expires_in 300; key fingerprint bml8dxK-0h66RBTCzFBDAMVvGKKf3pqbKB7itRs92L4
   note:    token cnf.jkt: bml8dxK-0h66RBTCzFBDAMVvGKKf3pqbKB7itRs92L4
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:typ
== s13 renews, sending fault:typ proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (typ), signed by the agent's own key (eyJ0eXAiOi…(466 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:alg-none
== s13 renews, sending fault:alg-none proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (alg-none), signed by the agent's own key (eyJ0eXAiOi…(385 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:no-ath
== s13 renews, sending fault:no-ath proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (no-ath), signed by the agent's own key (eyJ0eXAiOi…(404 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:method-get
== s13 renews, sending fault:method-get proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (method-get), signed by the agent's own key (eyJ0eXAiOi…(472 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:other-content
== s13 renews, sending fault:other-content proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (other-content), signed by the agent's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:registration-signature
== s13 renews, sending fault:registration-signature proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); the agent's registration signature sent as the proof (sM9IhAFEWw…(88 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s13
== Check s13's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s13/2eb4670de857ad6c
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 3a2317287569e5ac47ac1c83913c498b; session_exp 1797461814
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt bml8dxK-0h66RBTCzFBDAMVvGKKf3pqbKB7itRs92L4
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s13's key fingerprint: expected bml8dxK-0h66RBTCzFBDAMVvGKKf3pqbKB7itRs92L4, got bml8dxK-0h66RBTCzFBDAMVvGKKf3pqbKB7itRs92L4: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — All six bent proofs (type not dpop+jwt; algorithm none; token hash missing; method GET; signature over other content; the registration signature as the proof) were refused with HTTP 401 invalid_key_proof, the token still valid after each (6 checks matched each time). Final check: valid: yes.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:10Z, branch commit dd5c9e0.

```
$ p02 agent s13
== Agent s13 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s13 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint unUT5BUuxaavWyOoWY4rFufCjbZLoNWkxg3DB47JFXo, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s13/fbed9bf3cbb4ac82
   note:    expires_in 300; key fingerprint unUT5BUuxaavWyOoWY4rFufCjbZLoNWkxg3DB47JFXo
   note:    token cnf.jkt: unUT5BUuxaavWyOoWY4rFufCjbZLoNWkxg3DB47JFXo
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:typ
== s13 renews, sending fault:typ proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (typ), signed by the agent's own key (eyJ0eXAiOi…(466 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:alg-none
== s13 renews, sending fault:alg-none proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (alg-none), signed by the agent's own key (eyJ0eXAiOi…(385 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:no-ath
== s13 renews, sending fault:no-ath proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (no-ath), signed by the agent's own key (eyJ0eXAiOi…(404 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:method-get
== s13 renews, sending fault:method-get proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (method-get), signed by the agent's own key (eyJ0eXAiOi…(472 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:other-content
== s13 renews, sending fault:other-content proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof with one fault (other-content), signed by the agent's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s13 --proof fault:registration-signature
== s13 renews, sending fault:registration-signature proof  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); the agent's registration signature sent as the proof (hdo23zdPI+…(88 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s13's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s13
== Check s13's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s13/fbed9bf3cbb4ac82
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 366a39d83375ef380901eaa44081775e; session_exp 1797462010
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt unUT5BUuxaavWyOoWY4rFufCjbZLoNWkxg3DB47JFXo
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s13's key fingerprint: expected unUT5BUuxaavWyOoWY4rFufCjbZLoNWkxg3DB47JFXo, got unUT5BUuxaavWyOoWY4rFufCjbZLoNWkxg3DB47JFXo: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — All six bent proofs (typ, alg none, no token hash, GET, other content, registration signature) refused with HTTP 401 invalid_key_proof, token still valid after each; final check valid: yes.

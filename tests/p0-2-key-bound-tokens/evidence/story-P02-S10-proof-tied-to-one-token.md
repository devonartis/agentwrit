# P02-S10 — A proof made for one token does not work with another [ACCEPTANCE] (AC-10)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, holding an unused proof captured from the agent.

**What:** The agent makes a renewal proof for its first token but does not send it (as if someone captured it). The agent then renews normally and gets a second token. The reviewer sends the captured proof together with the second token.

**Why:** If a proof were not tied to one specific token, one captured proof would unlock every later token the agent ever gets.

**How to run:** Source the environment file. `p02 agent s10`, `p02 make-proof s10 --route renew --save p10`, `p02 renew s10`, `p02 replay s10 renew --proof-label p10`, `p02 show s10`.

**Expected:** The normal renewal answers HTTP 200. The captured proof with the second token is refused: HTTP 401 `invalid_key_proof`. The second token is still valid afterwards.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:56:04Z, branch commit dd5c9e0.

```
$ p02 agent s10
== Agent s10 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s10 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s10/efff1ab57a108664
   note:    expires_in 300; key fingerprint fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI
   note:    token cnf.jkt: fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 make-proof s10 --route renew --save p10
== s10 makes a renew proof and saves it as 'p10' (not sent)  [agent]
   note:    proof eyJ0eXAiOi…(473 chars) for token eyJhbGciOi…(672 chars), path /v1/token/renew

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 renew s10
== s10 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by s10's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s10/efff1ab57a108664, got spiffe://agentwrit.local/agent/p02-test/s10/efff1ab57a108664: MATCH
   check:   same sid: expected c7b22d7e635a0078a9fcc98d1c1cff6e, got c7b22d7e635a0078a9fcc98d1c1cff6e: MATCH
   check:   same session_exp: expected 1797461764, got 1797461764: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI, got fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
$ p02 replay s10 renew --proof-label p10
== Reviewer sends saved proof 'p10' (made for renew) to renew with s10's current token  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); saved proof eyJ0eXAiOi…(473 chars)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s10's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s10
== Check s10's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s10/efff1ab57a108664
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid c7b22d7e635a0078a9fcc98d1c1cff6e; session_exp 1797461764
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s10's key fingerprint: expected fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI, got fQZU9Tx3n5n7BCTcAd6_9zU2DJBcbOuU3opK0_rqjbI: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The agent renewed normally (HTTP 200) to a second token. The proof captured for the first token, sent with the second, was refused with HTTP 401 invalid_key_proof. The second token is still valid: yes.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:22Z, branch commit dd5c9e0.

```
$ p02 agent s10
== Agent s10 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s10 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s10/e08e42745b2809f4
   note:    expires_in 300; key fingerprint bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4
   note:    token cnf.jkt: bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 make-proof s10 --route renew --save p10
== s10 makes a renew proof and saves it as 'p10' (not sent)  [agent]
   note:    proof eyJ0eXAiOi…(473 chars) for token eyJhbGciOi…(672 chars), path /v1/token/renew

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 renew s10
== s10 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by s10's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s10/e08e42745b2809f4, got spiffe://agentwrit.local/agent/p02-test/s10/e08e42745b2809f4: MATCH
   check:   same sid: expected 2afebfd121dae480105362eb20e94c23, got 2afebfd121dae480105362eb20e94c23: MATCH
   check:   same session_exp: expected 1797461962, got 1797461962: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4, got bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
$ p02 replay s10 renew --proof-label p10
== Reviewer sends saved proof 'p10' (made for renew) to renew with s10's current token  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); saved proof eyJ0eXAiOi…(473 chars)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s10's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s10
== Check s10's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s10/e08e42745b2809f4
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 2afebfd121dae480105362eb20e94c23; session_exp 1797461962
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s10's key fingerprint: expected bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4, got bQkp8Q-Cghg4JG5bVtlcpqANzwPDQe0wZZLfEM1HUZ4: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Normal renewal HTTP 200; the proof captured for the first token, sent with the second, refused with HTTP 401 invalid_key_proof; the second token still valid: yes.

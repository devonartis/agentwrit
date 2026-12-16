# P02-S12 — An old proof is refused [ACCEPTANCE] (AC-12)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, holding a proof captured more than 30 seconds ago.

**What:** The agent makes a renewal proof but does not send it. We wait 35 seconds, then the reviewer sends it.

**Why:** If proofs never aged, a captured proof could sit in a log for days until someone used it.

**How to run:** Source the environment file. `p02 agent s12`, `p02 make-proof s12 --route renew --save o12`, `sleep 35`, `p02 replay s12 renew --proof-label o12`, `p02 show s12`.

**Expected:** The 35-second-old proof is refused: HTTP 401 `invalid_key_proof`. The agent's token is still valid afterwards.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:56:15Z, branch commit dd5c9e0.

```
$ p02 agent s12
== Agent s12 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s12 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 9fMZNpO6v7-YCa4ub0-SJH0lCQX-dbzRJIdwAfuZWS0, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s12/ea673ce572608980
   note:    expires_in 300; key fingerprint 9fMZNpO6v7-YCa4ub0-SJH0lCQX-dbzRJIdwAfuZWS0
   note:    token cnf.jkt: 9fMZNpO6v7-YCa4ub0-SJH0lCQX-dbzRJIdwAfuZWS0
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 make-proof s12 --route renew --save o12
== s12 makes a renew proof and saves it as 'o12' (not sent)  [agent]
   note:    proof eyJ0eXAiOi…(473 chars) for token eyJhbGciOi…(672 chars), path /v1/token/renew

RESULT: all 0 checks matched
[command exit status: 0]
$ sleep 35
[command exit status: 0]
$ p02 replay s12 renew --proof-label o12
== Reviewer sends saved proof 'o12' (made for renew) to renew with s12's current token  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); saved proof eyJ0eXAiOi…(473 chars)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s12's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s12
== Check s12's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s12/ea673ce572608980
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 3d5f025fd1444798b332fd3aa353861e; session_exp 1797461775
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt 9fMZNpO6v7-YCa4ub0-SJH0lCQX-dbzRJIdwAfuZWS0
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s12's key fingerprint: expected 9fMZNpO6v7-YCa4ub0-SJH0lCQX-dbzRJIdwAfuZWS0, got 9fMZNpO6v7-YCa4ub0-SJH0lCQX-dbzRJIdwAfuZWS0: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — A correct renewal proof, held for 35 seconds and then sent, was refused with HTTP 401 invalid_key_proof; the agent's token is still valid: yes.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:31Z, branch commit dd5c9e0.

```
$ p02 agent s12
== Agent s12 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s12 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint RVNTuiZiGwXB0GICGTEDpzSIfpQP3VmJ0NyAKk7nObQ, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s12/0a2fe144038ba0df
   note:    expires_in 300; key fingerprint RVNTuiZiGwXB0GICGTEDpzSIfpQP3VmJ0NyAKk7nObQ
   note:    token cnf.jkt: RVNTuiZiGwXB0GICGTEDpzSIfpQP3VmJ0NyAKk7nObQ
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 make-proof s12 --route renew --save o12
== s12 makes a renew proof and saves it as 'o12' (not sent)  [agent]
   note:    proof eyJ0eXAiOi…(473 chars) for token eyJhbGciOi…(672 chars), path /v1/token/renew

RESULT: all 0 checks matched
[command exit status: 0]
$ sleep 35
[command exit status: 0]
$ p02 replay s12 renew --proof-label o12
== Reviewer sends saved proof 'o12' (made for renew) to renew with s12's current token  [security reviewer]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); saved proof eyJ0eXAiOi…(473 chars)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s12's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s12
== Check s12's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s12/0a2fe144038ba0df
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 1739864a6858bb7838abf8fa193547c5; session_exp 1797461971
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt RVNTuiZiGwXB0GICGTEDpzSIfpQP3VmJ0NyAKk7nObQ
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s12's key fingerprint: expected RVNTuiZiGwXB0GICGTEDpzSIfpQP3VmJ0NyAKk7nObQ, got RVNTuiZiGwXB0GICGTEDpzSIfpQP3VmJ0NyAKk7nObQ: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — A correct renewal proof sent 35 seconds after it was made was refused with HTTP 401 invalid_key_proof; the token still valid: yes.

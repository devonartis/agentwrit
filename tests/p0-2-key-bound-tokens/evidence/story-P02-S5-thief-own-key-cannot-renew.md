# P02-S5 — A thief cannot renew with a key of their own [ACCEPTANCE] (AC-05)

**Mode:** both (Container section first, VPS section second)

**Who:** A smarter thief, who knows a proof is now needed and signs one with a key they made themselves. Played by the test program.

**What:** The thief makes its own key and sends a renewal of the copied token with a well-formed proof signed by that key.

**Why:** If the broker accepted any well-formed proof, the fix would only stop careless thieves. The proof has to come from the one key the token names.

**How to run:** Source the environment file. `p02 agent s5`, `p02 keygen thief5`, `p02 renew s5 --proof key:thief5`.

**Expected:** HTTP 401, error code `invalid_key_proof`, no new token; the agent's own token is still valid.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:40Z, branch commit dd5c9e0.

```
$ p02 agent s5
== Agent s5 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s5 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 8onWmVtZA6GosKwczJetLCkFHwFeFgO3aRvYZGJviWA, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s5/f4dfbc71dfdc5c30
   note:    expires_in 300; key fingerprint 8onWmVtZA6GosKwczJetLCkFHwFeFgO3aRvYZGJviWA
   note:    token cnf.jkt: 8onWmVtZA6GosKwczJetLCkFHwFeFgO3aRvYZGJviWA
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 keygen thief5
== thief5 makes a key of its own (no token)  [thief]
   note:    key fingerprint fznzIJudpg94dZzSuJZQkNPFlAP9XhJoJ6JOlp0RihY

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 renew s5 --proof key:thief5
== s5 renews, sending key:thief5 proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by thief5's key, not s5's (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s5's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — A renewal with a well-formed proof signed by the thief's own key (fingerprint fznzIJ…, not s5's 8onWmV…) was refused: HTTP 401 invalid_key_proof, no token, s5's token still valid. All 6 checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:58:57Z, branch commit dd5c9e0.

```
$ p02 agent s5
== Agent s5 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s5 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint qGW4l-g09nvucNT667JXqQG14WtMxG92zQBjZhI6rh0, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s5/0d6a8987504e0bd1
   note:    expires_in 300; key fingerprint qGW4l-g09nvucNT667JXqQG14WtMxG92zQBjZhI6rh0
   note:    token cnf.jkt: qGW4l-g09nvucNT667JXqQG14WtMxG92zQBjZhI6rh0
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 keygen thief5
== thief5 makes a key of its own (no token)  [thief]
   note:    key fingerprint GEVQL-j0b7Da1V3axph7wYZk_-npMBlri6a334KUzXU

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 renew s5 --proof key:thief5
== s5 renews, sending key:thief5 proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by thief5's key, not s5's (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s5's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Renewal with a proof signed by the thief's own key (GEVQL-…, not s5's qGW4l-…) refused with HTTP 401 invalid_key_proof, no token, s5's token still valid. All 6 checks matched.

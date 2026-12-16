# P02-S6 — A thief cannot cancel the real agent's token [ACCEPTANCE] (AC-06)

**Mode:** both (Container section first, VPS section second)

**Who:** A thief who cannot gain access and settles for sabotage. Played by the test program.

**What:** The thief asks the broker to release (cancel) the copied token, without any proof.

**Why:** Before the fix this cancelled the real agent's token: its work stopped mid-task, and nothing pointed at the thief. One leaked token was enough to knock an agent offline.

**How to run:** Source the environment file. `p02 agent s6`, `p02 release s6 --proof none`, `p02 show s6`.

**Expected:** The release is refused with HTTP 401 `invalid_key_proof`, and the outside service's check afterwards says the agent's token is still valid.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:45Z, branch commit dd5c9e0.

```
$ p02 agent s6
== Agent s6 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s6 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint zJuiACw3fufSTRX5RL0g7nFvUXB7bF7NhbOi_EIk7Es, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s6/989ca828109bb88d
   note:    expires_in 300; key fingerprint zJuiACw3fufSTRX5RL0g7nFvUXB7bF7NhbOi_EIk7Es
   note:    token cnf.jkt: zJuiACw3fufSTRX5RL0g7nFvUXB7bF7NhbOi_EIk7Es
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 release s6 --proof none
== s6 releases its token, sending none proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s6's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s6
== Check s6's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s6/989ca828109bb88d
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 928386ecd61f2e5d6c311f2f5497ba42; session_exp 1797461745
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt zJuiACw3fufSTRX5RL0g7nFvUXB7bF7NhbOi_EIk7Es
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s6's key fingerprint: expected zJuiACw3fufSTRX5RL0g7nFvUXB7bF7NhbOi_EIk7Es, got zJuiACw3fufSTRX5RL0g7nFvUXB7bF7NhbOi_EIk7Es: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The thief's token-only release was refused with HTTP 401 invalid_key_proof (6 checks matched), and the outside service's check afterwards said s6's token is still valid: yes. The real agent was not cancelled.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:01Z, branch commit dd5c9e0.

```
$ p02 agent s6
== Agent s6 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s6 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint MrFkqfpBjSOC0ehsAZRvygDH9b57ZcYh7FkWQQ2QqEU, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s6/c4e0c7032cb8e4c3
   note:    expires_in 300; key fingerprint MrFkqfpBjSOC0ehsAZRvygDH9b57ZcYh7FkWQQ2QqEU
   note:    token cnf.jkt: MrFkqfpBjSOC0ehsAZRvygDH9b57ZcYh7FkWQQ2QqEU
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 release s6 --proof none
== s6 releases its token, sending none proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s6's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s6
== Check s6's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s6/c4e0c7032cb8e4c3
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 4469327bd8b93f3f70f764b072a78c5f; session_exp 1797461942
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt MrFkqfpBjSOC0ehsAZRvygDH9b57ZcYh7FkWQQ2QqEU
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s6's key fingerprint: expected MrFkqfpBjSOC0ehsAZRvygDH9b57ZcYh7FkWQQ2QqEU, got MrFkqfpBjSOC0ehsAZRvygDH9b57ZcYh7FkWQQ2QqEU: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — The thief's token-only release was refused with HTTP 401 invalid_key_proof; the outside service's check afterwards said s6's token is still valid: yes.

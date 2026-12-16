# P02-T2 — A caller that behaves like today's SDK gets a clear refusal [ACCEPTANCE] (T-2)

**Mode:** both (Container section first, VPS section second)

**Who:** A developer still on today's published SDK, which throws the agent's key away after joining. Played by the test program's "old-style" mode.

**What:** The agent joins and its token is checked (both still work as before). Then it sends hand-on, renew and release with the token only, as today's SDK does.

**Why:** The owner accepted (decision B3) that today's SDK breaks on these three calls until it is updated. The refusal must be clear enough that the developer knows to update, and must not damage the token so they do not wonder whether it is dead.

**How to run:** Source the environment file. `p02 agent t2a`, `p02 agent t2b`, `p02 show t2a`, `p02 oldstyle t2a --to t2b`.

**Expected:** Joining HTTP 200 and the check says valid: yes. Each of the three old-style calls: HTTP 401, `invalid_key_proof`, the same fixed message; the token is still valid after each.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:28Z, branch commit dd5c9e0.

```
$ p02 agent t2a
== Agent t2a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t2a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint Zf2Sbow3n4aw6lS9x_FGMiQMtm-LqWTZvvuUqI8AqVY, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t2a/eb415bfe74d5b0b5
   note:    expires_in 300; key fingerprint Zf2Sbow3n4aw6lS9x_FGMiQMtm-LqWTZvvuUqI8AqVY
   note:    token cnf.jkt: Zf2Sbow3n4aw6lS9x_FGMiQMtm-LqWTZvvuUqI8AqVY
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent t2b
== Agent t2b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t2b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint _ZOS2buVTw7S5PVafDVGQjGAcnKLiQFEMPTjSclRnkg, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t2b/c5eada667a6a813b
   note:    expires_in 300; key fingerprint _ZOS2buVTw7S5PVafDVGQjGAcnKLiQFEMPTjSclRnkg
   note:    token cnf.jkt: _ZOS2buVTw7S5PVafDVGQjGAcnKLiQFEMPTjSclRnkg
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show t2a
== Check t2a's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/t2a/eb415bfe74d5b0b5
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid f757b123b9b45e79265b2ac346ae7b41; session_exp 1797461848
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt Zf2Sbow3n4aw6lS9x_FGMiQMtm-LqWTZvvuUqI8AqVY
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals t2a's key fingerprint: expected Zf2Sbow3n4aw6lS9x_FGMiQMtm-LqWTZvvuUqI8AqVY, got Zf2Sbow3n4aw6lS9x_FGMiQMtm-LqWTZvvuUqI8AqVY: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 oldstyle t2a --to t2b
== Old-style caller t2a delegates with the token only  [old-style caller]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); no proof (token only); to t2b, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   t2a's token still valid afterwards: expected yes, got yes: MATCH

== Old-style caller t2a renews with the token only  [old-style caller]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   t2a's token still valid afterwards: expected yes, got yes: MATCH

== Old-style caller t2a releases with the token only  [old-style caller]
   sent:    POST /v1/token/release  token eyJhbGciOi…(672 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   t2a's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 18 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The old-style caller joined (HTTP 200) and its token checked valid: yes. Its token-only delegate, renew and release were each refused with HTTP 401 invalid_key_proof and the same fixed detail "proof of the agent's key is missing or invalid"; the token stayed valid after each. All 18 checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:40Z, branch commit dd5c9e0.

```
$ p02 agent t2a
== Agent t2a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t2a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint HaVXMnTxgK6SG4qXpCL51j1AOUSXlJj8fc7lddYiVsA, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t2a/2dbae65f42e20844
   note:    expires_in 300; key fingerprint HaVXMnTxgK6SG4qXpCL51j1AOUSXlJj8fc7lddYiVsA
   note:    token cnf.jkt: HaVXMnTxgK6SG4qXpCL51j1AOUSXlJj8fc7lddYiVsA
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent t2b
== Agent t2b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t2b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint JL69zLssZCcWFQmJgabuEUoopme6uhrl8h_b-0v5FP0, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t2b/9f560d22b0a92ab2
   note:    expires_in 300; key fingerprint JL69zLssZCcWFQmJgabuEUoopme6uhrl8h_b-0v5FP0
   note:    token cnf.jkt: JL69zLssZCcWFQmJgabuEUoopme6uhrl8h_b-0v5FP0
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show t2a
== Check t2a's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/t2a/2dbae65f42e20844
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 12bf276c1ace125f45f6c8dbf0fd0144; session_exp 1797462040
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt HaVXMnTxgK6SG4qXpCL51j1AOUSXlJj8fc7lddYiVsA
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals t2a's key fingerprint: expected HaVXMnTxgK6SG4qXpCL51j1AOUSXlJj8fc7lddYiVsA, got HaVXMnTxgK6SG4qXpCL51j1AOUSXlJj8fc7lddYiVsA: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 oldstyle t2a --to t2b
== Old-style caller t2a delegates with the token only  [old-style caller]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); no proof (token only); to t2b, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   t2a's token still valid afterwards: expected yes, got yes: MATCH

== Old-style caller t2a renews with the token only  [old-style caller]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   t2a's token still valid afterwards: expected yes, got yes: MATCH

== Old-style caller t2a releases with the token only  [old-style caller]
   sent:    POST /v1/token/release  token eyJhbGciOi…(672 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   t2a's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 18 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Old-style caller joined (HTTP 200), token valid: yes; its token-only delegate, renew and release each refused with HTTP 401 invalid_key_proof and the same fixed detail, token still valid after each. All 18 checks matched.

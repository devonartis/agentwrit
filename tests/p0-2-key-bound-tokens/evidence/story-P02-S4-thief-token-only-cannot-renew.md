# P02-S4 — A thief with only the token text cannot renew it [ACCEPTANCE] (AC-04)

**Mode:** both (Container section first, VPS section second)

**Who:** Someone who found a copy of an agent's token in a log, a chat or a screenshot, and has nothing else. The security reviewer checks the result.

**What:** We emulate the thief with the test program: it sends a renewal with the copied token only, no proof of the agent's key.

**Why:** This is the hole the fix closes. Before the fix the thief got a fresh token and the real agent's token was cancelled, locking the agent out of its own work. A thief who keeps renewing keeps the access forever.

**How to run:** Source the environment file. `p02 agent s4`, then `p02 renew s4 --proof none`. After the refusal the program asks the broker whether the agent's own token still works.

**Expected:** The broker refuses: HTTP 401, error code `invalid_key_proof`, detail "proof of the agent's key is missing or invalid", header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`. No new token in the answer, and the agent's token is still valid. (Before the fix: HTTP 200 and a new token; see P02-T3.)

## Test Output — Container mode

Run at 2026-12-16T21:48:21Z, branch commit 2ebeeaf.

```
$ p02 agent s4
== Agent s4 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s4 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 0vm7VkjghJViMhnJed-bki5LOlK1pO0tm36KJxuzEWI, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s4/1884b5895bb09d99
   note:    expires_in 300; key fingerprint 0vm7VkjghJViMhnJed-bki5LOlK1pO0tm36KJxuzEWI
   note:    token cnf.jkt: 0vm7VkjghJViMhnJed-bki5LOlK1pO0tm36KJxuzEWI
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s4 --proof none
== s4 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected none, got (none): MISMATCH
   check:   s4's token still valid afterwards: expected yes, got yes: MATCH

RESULT: 1 of 6 checks did not match
[command exit status: 1]
```

### container verdict

NOT PASSED — test-program defect, broker correct (Container). The broker refused the token-only renewal exactly as required: HTTP 401, error_code invalid_key_proof, the fixed detail, WWW-Authenticate DPoP error="invalid_dpop_proof", no token in the answer (the program shows '(none)'), and s4's token still valid. The program's own check 'no token in the answer' compares against 'none' instead of '(none)' (p02_client.py line 665), so it printed MISMATCH and exit 1. Reported to the lead; this story is re-run below once the program is fixed.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:34Z, branch commit dd5c9e0.

```
$ p02 agent s4
== Agent s4 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s4 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint W7S0vOtZ6JNUXDJjx9h0lWdlTqy9JaR5_YZ6J7xcQS4, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s4/b8c95e39a8b63e9b
   note:    expires_in 300; key fingerprint W7S0vOtZ6JNUXDJjx9h0lWdlTqy9JaR5_YZ6J7xcQS4
   note:    token cnf.jkt: W7S0vOtZ6JNUXDJjx9h0lWdlTqy9JaR5_YZ6J7xcQS4
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s4 --proof none
== s4 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s4's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The thief's token-only renewal was refused: HTTP 401, error_code invalid_key_proof, detail "proof of the agent's key is missing or invalid", WWW-Authenticate DPoP error="invalid_dpop_proof", no token in the answer, and s4's own token still valid afterwards. All 6 checks matched (the test-program fix from run 1 is in effect).

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:58:52Z, branch commit dd5c9e0.

```
$ p02 agent s4
== Agent s4 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s4 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint sZf6iPgfHVzvAFcUcZH3gRmER-PTjdaiGb1wA3Hmmic, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s4/24ad8e89074650db
   note:    expires_in 300; key fingerprint sZf6iPgfHVzvAFcUcZH3gRmER-PTjdaiGb1wA3Hmmic
   note:    token cnf.jkt: sZf6iPgfHVzvAFcUcZH3gRmER-PTjdaiGb1wA3Hmmic
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s4 --proof none
== s4 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s4's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Token-only renewal refused: HTTP 401 invalid_key_proof, fixed detail, WWW-Authenticate DPoP error="invalid_dpop_proof", no token in the answer, s4's token still valid. All 6 checks matched.

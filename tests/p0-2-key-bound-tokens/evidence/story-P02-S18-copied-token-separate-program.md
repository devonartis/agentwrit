# P02-S18 — A separate program holding a copied token cannot renew or cancel it [ACCEPTANCE] (AC-18) — real outside consumer

**Mode:** both (Container section first, VPS section second)

**Who:** A thief's program on its own, with a copy of the agent's token and the same request code as the agent, but not the agent's key. Then the real agent.

**What:** The agent's token is copied into a separate folder that holds nothing else. From there a second run of the program, acting as the thief, makes a key of its own and tries to renew and to cancel the token. Then the real agent renews. (A separate process and folder on the same computer: what matters is that the thief's side never has the agent's key.)

**Why:** This is the real-world leak: the same software, a copied token, no key. If it works here, the fix does not hold outside the lab steps above.

**How to run:** Source the environment file. `p02 agent s18`, `p02 copy-token s18 --to-work "$P02_WORK/thief18"`, then with `--work "$P02_WORK/thief18"`: `keygen thief`, `renew s18 --proof key:thief`, `release s18 --proof key:thief`; then `p02 renew s18`.

**Expected:** The thief's renew and cancel: HTTP 401 `invalid_key_proof`. The real agent's renewal afterwards: HTTP 200, all MATCH.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:16Z, branch commit dd5c9e0.

```
$ p02 agent s18
== Agent s18 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s18 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint VRnjDhbNTZ0DFQtkoB2KVxOZhbgY154aWoTRfBDy6TU, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s18/2c4ee163b043a767
   note:    expires_in 300; key fingerprint VRnjDhbNTZ0DFQtkoB2KVxOZhbgY154aWoTRfBDy6TU
   note:    token cnf.jkt: VRnjDhbNTZ0DFQtkoB2KVxOZhbgY154aWoTRfBDy6TU
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 copy-token s18 --to-work "$P02_WORK/thief18"
== Copy only s18's token into a separate folder  [thief]
   note:    copied token eyJhbGciOi…(672 chars); no key, no proofs

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 --work "$P02_WORK/thief18" keygen thief
== thief makes a key of its own (no token)  [thief]
   note:    key fingerprint hhE_OdduV_XP0hsBV3Jm2an3gzLBFEh_3KUXYGHq6-M

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 --work "$P02_WORK/thief18" renew s18 --proof key:thief
== s18 renews, sending key:thief proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by thief's key, not s18's (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s18's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 --work "$P02_WORK/thief18" release s18 --proof key:thief
== s18 releases its token, sending key:thief proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(672 chars); proof signed by thief's key, not s18's (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s18's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s18
== s18 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by s18's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s18/2c4ee163b043a767, got spiffe://agentwrit.local/agent/p02-test/s18/2c4ee163b043a767: MATCH
   check:   same sid: expected 67bc3634cf450e78e711b3aa827d4fa8, got 67bc3634cf450e78e711b3aa827d4fa8: MATCH
   check:   same session_exp: expected 1797461837, got 1797461837: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected VRnjDhbNTZ0DFQtkoB2KVxOZhbgY154aWoTRfBDy6TU, got VRnjDhbNTZ0DFQtkoB2KVxOZhbgY154aWoTRfBDy6TU: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — From a separate folder holding only the copied token, the thief's program made its own key and tried renew and release: both refused with HTTP 401 invalid_key_proof. The real agent then renewed with its own key: HTTP 200, all 9 checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:29Z, branch commit dd5c9e0.

```
$ p02 agent s18
== Agent s18 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s18 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint mB3Y4q3ZArrNKP52tHmXVOyOeN8wWWQ0cMEPRg73xHI, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s18/0579c13435b1e49e
   note:    expires_in 300; key fingerprint mB3Y4q3ZArrNKP52tHmXVOyOeN8wWWQ0cMEPRg73xHI
   note:    token cnf.jkt: mB3Y4q3ZArrNKP52tHmXVOyOeN8wWWQ0cMEPRg73xHI
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 copy-token s18 --to-work "$P02_WORK/thief18"
== Copy only s18's token into a separate folder  [thief]
   note:    copied token eyJhbGciOi…(672 chars); no key, no proofs

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 --work "$P02_WORK/thief18" keygen thief
== thief makes a key of its own (no token)  [thief]
   note:    key fingerprint pT27vKLbWlu6T66U31LAYme9xKvuvkU6vwP65fum8BE

RESULT: all 0 checks matched
[command exit status: 0]
$ p02 --work "$P02_WORK/thief18" renew s18 --proof key:thief
== s18 renews, sending key:thief proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by thief's key, not s18's (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s18's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 --work "$P02_WORK/thief18" release s18 --proof key:thief
== s18 releases its token, sending key:thief proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(672 chars); proof signed by thief's key, not s18's (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s18's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 renew s18
== s18 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by s18's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s18/0579c13435b1e49e, got spiffe://agentwrit.local/agent/p02-test/s18/0579c13435b1e49e: MATCH
   check:   same sid: expected 05056756bf64e507d1a5b20f2be64c30, got 05056756bf64e507d1a5b20f2be64c30: MATCH
   check:   same session_exp: expected 1797462029, got 1797462029: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected mB3Y4q3ZArrNKP52tHmXVOyOeN8wWWQ0cMEPRg73xHI, got mB3Y4q3ZArrNKP52tHmXVOyOeN8wWWQ0cMEPRg73xHI: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — From a separate folder holding only the copied token, the thief's renew and release (signed with its own key) were refused with HTTP 401 invalid_key_proof; the real agent then renewed: HTTP 200, all 9 checks matched.

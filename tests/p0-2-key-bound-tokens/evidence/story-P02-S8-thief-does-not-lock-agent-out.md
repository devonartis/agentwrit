# P02-S8 — The thief's attempts do not lock the real agent out [ACCEPTANCE] (AC-08)

**Mode:** both (Container section first, VPS section second)

**Who:** The real agent, after a thief has tried its token. Both played by the test program.

**What:** A thief's renewal and release (token only) are refused; then the real agent renews with its own key.

**Why:** If refused attempts still damaged the token, a thief could lock agents out just by trying, and the fix would only change the error message.

**How to run:** Source the environment file. `p02 agent s8`, `p02 renew s8 --proof none`, `p02 release s8 --proof none`, `p02 show s8`, `p02 renew s8`.

**Expected:** The thief's two tries: HTTP 401 `invalid_key_proof`. The check then says valid: yes. The real agent's renewal: HTTP 200, all checks MATCH.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:55Z, branch commit dd5c9e0.

```
$ p02 agent s8
== Agent s8 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s8 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s8/cc80002c29688064
   note:    expires_in 300; key fingerprint xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w
   note:    token cnf.jkt: xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s8 --proof none
== s8 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s8's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 release s8 --proof none
== s8 releases its token, sending none proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s8's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s8
== Check s8's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s8/cc80002c29688064
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid ae3778c253e604ca2181e5031da9d2c8; session_exp 1797461755
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s8's key fingerprint: expected xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w, got xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 renew s8
== s8 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s8's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s8/cc80002c29688064, got spiffe://agentwrit.local/agent/p02-test/s8/cc80002c29688064: MATCH
   check:   same sid: expected ae3778c253e604ca2181e5031da9d2c8, got ae3778c253e604ca2181e5031da9d2c8: MATCH
   check:   same session_exp: expected 1797461755, got 1797461755: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w, got xAkAnh3J_T_SLLt_hwbWv00CluZ5Qf2pLTrv134AN_w: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The thief's renewal and release (token only) were both refused with HTTP 401 invalid_key_proof; the token was still valid afterwards; the real agent then renewed with its own key (HTTP 200, all 9 checks matched). The thief's tries did not lock the agent out.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:11Z, branch commit dd5c9e0.

```
$ p02 agent s8
== Agent s8 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s8 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s8/cbdfcc42f9957372
   note:    expires_in 300; key fingerprint enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY
   note:    token cnf.jkt: enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s8 --proof none
== s8 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s8's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 release s8 --proof none
== s8 releases its token, sending none proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); no proof (token only)
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s8's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s8
== Check s8's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s8/cbdfcc42f9957372
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 0d96c882b287271788ac5b295297abbb; session_exp 1797461951
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s8's key fingerprint: expected enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY, got enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 renew s8
== s8 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s8's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s8/cbdfcc42f9957372, got spiffe://agentwrit.local/agent/p02-test/s8/cbdfcc42f9957372: MATCH
   check:   same sid: expected 0d96c882b287271788ac5b295297abbb, got 0d96c882b287271788ac5b295297abbb: MATCH
   check:   same session_exp: expected 1797461951, got 1797461951: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY, got enTU4Q-07dlSMUwv_M9-vdSYF1qvcWp4JnbIQapz6PY: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — The thief's token-only renew and release were refused with HTTP 401 invalid_key_proof; the token stayed valid: yes; the real agent then renewed with its own key (HTTP 200, all 9 checks matched).

# P02-S7 — A thief cannot hand the agent's permissions to an agent of their own [ACCEPTANCE] (AC-07)

**Mode:** both (Container section first, VPS section second)

**Who:** A thief with a copied token and a registered agent of their own. Played by the test program.

**What:** The thief asks the broker to "delegate" (hand on) the copied token's permissions to the thief's agent: once with no proof, once with a proof signed by the thief's own agent's key. For the test the thief's agent joins through the same app; in reality a thief would also need an invitation, which only makes the attack harder.

**Why:** Before the fix the stolen access moved to an identity the operator was not watching and lived on under that new name, out of sight.

**How to run:** Source the environment file. `p02 agent s7`, `p02 agent s7t`, `p02 delegate s7 --to s7t --scope read:data:* --proof none`, `p02 delegate s7 --to s7t --scope read:data:* --proof key:s7t`, `p02 show s7`.

**Expected:** Both hand-on attempts refused with HTTP 401 `invalid_key_proof`, no token in either answer. The agent's own token is still valid afterwards.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:50Z, branch commit dd5c9e0.

```
$ p02 agent s7
== Agent s7 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s7 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint vGj_gIv0ucpW1lEKxGepyVLUveTHS4SENhE3wzjPNNE, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s7/7bb670e67d2eda7b
   note:    expires_in 300; key fingerprint vGj_gIv0ucpW1lEKxGepyVLUveTHS4SENhE3wzjPNNE
   note:    token cnf.jkt: vGj_gIv0ucpW1lEKxGepyVLUveTHS4SENhE3wzjPNNE
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s7t
== Agent s7t joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s7t scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint lNX8KpPbyPnoeQOueWi2aKgS2lbh1PyAVyrujj1Vl3M, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s7t/5c5db11be98fd361
   note:    expires_in 300; key fingerprint lNX8KpPbyPnoeQOueWi2aKgS2lbh1PyAVyrujj1Vl3M
   note:    token cnf.jkt: lNX8KpPbyPnoeQOueWi2aKgS2lbh1PyAVyrujj1Vl3M
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate s7 --to s7t --scope read:data:* --proof none
== s7 hands ['read:data:*'] to s7t  [thief]
   sent:    POST /v1/delegate  token eyJhbGciOi…(669 chars); no proof (token only); to s7t, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s7's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 delegate s7 --to s7t --scope read:data:* --proof key:s7t
== s7 hands ['read:data:*'] to s7t  [thief]
   sent:    POST /v1/delegate  token eyJhbGciOi…(669 chars); proof signed by s7t's key, not s7's (eyJ0eXAiOi…(469 chars)); to s7t, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s7's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s7
== Check s7's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s7/7bb670e67d2eda7b
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 610c45e8c7ea66792d73c6a6c7739249; session_exp 1797461750
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt vGj_gIv0ucpW1lEKxGepyVLUveTHS4SENhE3wzjPNNE
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s7's key fingerprint: expected vGj_gIv0ucpW1lEKxGepyVLUveTHS4SENhE3wzjPNNE, got vGj_gIv0ucpW1lEKxGepyVLUveTHS4SENhE3wzjPNNE: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — Both hand-on attempts to the thief's agent s7t were refused with HTTP 401 invalid_key_proof and no token: once with no proof, once with a proof signed by s7t's key. s7's own token is still valid: yes.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:06Z, branch commit dd5c9e0.

```
$ p02 agent s7
== Agent s7 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s7 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint W53flnhRI7K1sd3RmvMtlYa2O6nO1msy6xzxYAmMPbM, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s7/e7d616d7feb788ee
   note:    expires_in 300; key fingerprint W53flnhRI7K1sd3RmvMtlYa2O6nO1msy6xzxYAmMPbM
   note:    token cnf.jkt: W53flnhRI7K1sd3RmvMtlYa2O6nO1msy6xzxYAmMPbM
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s7t
== Agent s7t joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s7t scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint i4fxuObvmOnm51ybG_H4blOHSdsgoA8w628PgvC1UZA, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s7t/1dcfcaad0748fb83
   note:    expires_in 300; key fingerprint i4fxuObvmOnm51ybG_H4blOHSdsgoA8w628PgvC1UZA
   note:    token cnf.jkt: i4fxuObvmOnm51ybG_H4blOHSdsgoA8w628PgvC1UZA
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate s7 --to s7t --scope read:data:* --proof none
== s7 hands ['read:data:*'] to s7t  [thief]
   sent:    POST /v1/delegate  token eyJhbGciOi…(669 chars); no proof (token only); to s7t, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s7's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 delegate s7 --to s7t --scope read:data:* --proof key:s7t
== s7 hands ['read:data:*'] to s7t  [thief]
   sent:    POST /v1/delegate  token eyJhbGciOi…(669 chars); proof signed by s7t's key, not s7's (eyJ0eXAiOi…(469 chars)); to s7t, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s7's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 show s7
== Check s7's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s7/e7d616d7feb788ee
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 9a88ffaba249e648d9b030765e38ca3f; session_exp 1797461946
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt W53flnhRI7K1sd3RmvMtlYa2O6nO1msy6xzxYAmMPbM
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s7's key fingerprint: expected W53flnhRI7K1sd3RmvMtlYa2O6nO1msy6xzxYAmMPbM, got W53flnhRI7K1sd3RmvMtlYa2O6nO1msy6xzxYAmMPbM: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Both hand-on attempts to the thief's agent (no proof; proof signed by s7t's key) refused with HTTP 401 invalid_key_proof and no token; s7's token still valid: yes.

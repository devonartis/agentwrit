# P02-S14 — The receiving agent can act on its delegated token and the giver cannot [ACCEPTANCE] (AC-14)

**Mode:** both (Container section first, VPS section second)

**Who:** Two agents: one hands part of its work to the other. Played by the test program.

**What:** Agent s14a hands "read data" to agent s14b. The new token must name s14b's key, not s14a's. Then s14a tries to cancel s14b's token using s14a's key; then s14b cancels it with its own key.

**Why:** If the giver could still act on what it gave away (or anyone could), the hand-over would be a copy, not a transfer, and one compromised giver would control every token it ever handed on.

**How to run:** Source the environment file. `p02 agent s14a`, `p02 agent s14b`, `p02 delegate s14a --to s14b --scope read:data:* --as s14d`, `p02 show s14d`, `p02 release s14d --proof key:s14a`, `p02 release s14d`, `p02 show s14d --expect-valid no`.

**Expected:** Hand-on HTTP 200. The new token's key fingerprint equals s14b's (MATCH), not s14a's. The giver's cancel: HTTP 401 `invalid_key_proof`. The receiver's cancel: HTTP 204. Final check: valid: no.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:00Z, branch commit dd5c9e0.

```
$ p02 agent s14a
== Agent s14a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s14a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint Eoa6AEcpeLO6Pyb57vqi6RS7K1oKv164zsf1PNU1Ugg, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(674 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s14a/258e8dc497facc64
   note:    expires_in 300; key fingerprint Eoa6AEcpeLO6Pyb57vqi6RS7K1oKv164zsf1PNU1Ugg
   note:    token cnf.jkt: Eoa6AEcpeLO6Pyb57vqi6RS7K1oKv164zsf1PNU1Ugg
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s14b
== Agent s14b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s14b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(674 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s14b/45f43212a9c08abe
   note:    expires_in 300; key fingerprint ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk
   note:    token cnf.jkt: ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate s14a --to s14b --scope read:data:* --as s14d
== s14a hands ['read:data:*'] to s14b  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(674 chars); proof signed by s14a's own key (eyJ0eXAiOi…(469 chars)); to s14b, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1106 chars)
   note:    delegated token kept as 's14d' (goes with s14b's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names s14b's key: expected ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk, got ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s14d
== Check s14d's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1106 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s14b/45f43212a9c08abe
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid (none); session_exp (none)
   note:    delegation chain: 1 step(s): s14a
   note:    cnf.jkt ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s14b's key fingerprint: expected ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk, got ielm7WjBOocBLdVehz75SUbOvDip48WlxOZJj8JD2Pk: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 release s14d --proof key:s14a
== s14d releases its token, sending key:s14a proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(1106 chars); proof signed by s14a's key, not s14b's (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s14d's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 release s14d
== s14d releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(1106 chars); proof signed by s14b's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s14d --expect-valid no
== Check s14d's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1106 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — s14a handed read:data:* to s14b (HTTP 200). The delegated token names s14b's key (cnf.jkt ielm7W… = s14b's fingerprint, not s14a's Eoa6AE…), chain of 1 step (s14a). The giver's release with s14a's key was refused with HTTP 401 invalid_key_proof; the receiver's release with its own key answered HTTP 204; final check valid: no. Observation outside this story: the delegated token shows sid (none) and session_exp (none).

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:15Z, branch commit dd5c9e0.

```
$ p02 agent s14a
== Agent s14a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s14a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint cJLZr2KMlpdodqNMp1o1W0ZrdD0-Idn8dmVxtUWtJug, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(674 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s14a/487ac350bdc8a9c4
   note:    expires_in 300; key fingerprint cJLZr2KMlpdodqNMp1o1W0ZrdD0-Idn8dmVxtUWtJug
   note:    token cnf.jkt: cJLZr2KMlpdodqNMp1o1W0ZrdD0-Idn8dmVxtUWtJug
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s14b
== Agent s14b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s14b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(674 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s14b/e90d4cd94addae75
   note:    expires_in 300; key fingerprint vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4
   note:    token cnf.jkt: vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate s14a --to s14b --scope read:data:* --as s14d
== s14a hands ['read:data:*'] to s14b  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(674 chars); proof signed by s14a's own key (eyJ0eXAiOi…(469 chars)); to s14b, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1102 chars)
   note:    delegated token kept as 's14d' (goes with s14b's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names s14b's key: expected vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4, got vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s14d
== Check s14d's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1102 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s14b/e90d4cd94addae75
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid (none); session_exp (none)
   note:    delegation chain: 1 step(s): s14a
   note:    cnf.jkt vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals s14b's key fingerprint: expected vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4, got vtXEqxYJsHBy98wwfDtNVF9cuT_RWnAeYq1qZdi_Do4: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 release s14d --proof key:s14a
== s14d releases its token, sending key:s14a proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(1102 chars); proof signed by s14a's key, not s14b's (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s14d's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
$ p02 release s14d
== s14d releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(1102 chars); proof signed by s14b's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s14d --expect-valid no
== Check s14d's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1102 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Hand-on s14a to s14b: HTTP 200; the delegated token names s14b's key (vtXEqx…, not s14a's cJLZr2…), chain 1 (s14a). Giver's release with s14a's key: HTTP 401 invalid_key_proof. Receiver's release with its own key: HTTP 204; final check valid: no. (Same observation as Container: the delegated token carries no sid/session_exp.)

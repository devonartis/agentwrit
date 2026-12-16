# P02-S9 — The same proof cannot be used twice [ACCEPTANCE] (AC-09)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, playing someone who recorded a whole request (token and proof together) off the network or out of a log.

**What:** Agent s9a hands "read data" to agent s9b, with a correct proof; the program keeps a copy of that proof. The reviewer then sends the same token and the same proof again, this time naming a third agent, s9c.

**Why:** If a recorded proof could be reused, recording one request would be as good as holding the key. Hand-on (delegate) is the route where the request body is not part of the signature, so this is where reuse matters most.

**How to run:** Source the environment file. `p02 agent s9a`, `p02 agent s9b`, `p02 agent s9c`, `p02 delegate s9a --to s9b --scope read:data:* --as s9d --save-proof d9`, `p02 replay s9a delegate --proof-label d9 --to s9c --scope read:data:*`.

**Expected:** The first hand-on succeeds (HTTP 200, a token for s9b). The replay is refused: HTTP 401 `invalid_key_proof`, no token.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:56:00Z, branch commit dd5c9e0.

```
$ p02 agent s9a
== Agent s9a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s9a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint djDPpMTwxk-LZyraZKsyPUFI6anN9pXiC-ERPFaqzMA, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s9a/9f763094ec512a7d
   note:    expires_in 300; key fingerprint djDPpMTwxk-LZyraZKsyPUFI6anN9pXiC-ERPFaqzMA
   note:    token cnf.jkt: djDPpMTwxk-LZyraZKsyPUFI6anN9pXiC-ERPFaqzMA
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s9b
== Agent s9b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s9b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint fnMnyHHx9S8WALKabBfaNUbDHB_xVRlmR9SYE-JJHCw, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s9b/165a79dc152430a2
   note:    expires_in 300; key fingerprint fnMnyHHx9S8WALKabBfaNUbDHB_xVRlmR9SYE-JJHCw
   note:    token cnf.jkt: fnMnyHHx9S8WALKabBfaNUbDHB_xVRlmR9SYE-JJHCw
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s9c
== Agent s9c joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s9c scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint Y6IZffnA36iQJmbfP22ZMyRi2Z8zdkBiTj4uBPiobVI, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s9c/d9123f96b5512ea1
   note:    expires_in 300; key fingerprint Y6IZffnA36iQJmbfP22ZMyRi2Z8zdkBiTj4uBPiobVI
   note:    token cnf.jkt: Y6IZffnA36iQJmbfP22ZMyRi2Z8zdkBiTj4uBPiobVI
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate s9a --to s9b --scope read:data:* --as s9d --save-proof d9
== s9a hands ['read:data:*'] to s9b  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); proof signed by s9a's own key (eyJ0eXAiOi…(469 chars)); to s9b, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1101 chars)
   note:    delegated token kept as 's9d' (goes with s9b's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names s9b's key: expected fnMnyHHx9S8WALKabBfaNUbDHB_xVRlmR9SYE-JJHCw, got fnMnyHHx9S8WALKabBfaNUbDHB_xVRlmR9SYE-JJHCw: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 replay s9a delegate --proof-label d9 --to s9c --scope read:data:*
== s9a hands ['read:data:*'] to s9c (replay of d9)  [security reviewer]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); saved proof 'd9' sent again (eyJ0eXAiOi…(469 chars)); to s9c, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s9a's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The honest hand-on from s9a to s9b answered HTTP 200 (delegated token kept as s9d, chain of 1). Sending the same token and the same saved proof again, naming s9c, was refused with HTTP 401 invalid_key_proof and no token (6 checks matched).

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:59:16Z, branch commit dd5c9e0.

```
$ p02 agent s9a
== Agent s9a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s9a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint DM7ZqaoJYcM2F_fnxu91IvdvMUvMA69jcsi0InQA9Qs, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s9a/1197318d19e389e9
   note:    expires_in 300; key fingerprint DM7ZqaoJYcM2F_fnxu91IvdvMUvMA69jcsi0InQA9Qs
   note:    token cnf.jkt: DM7ZqaoJYcM2F_fnxu91IvdvMUvMA69jcsi0InQA9Qs
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s9b
== Agent s9b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s9b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 1tzqjsfNrOxo_hyzG-wo5dSl_7CAbRsz6p2rZQUy6Uk, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s9b/22637099d70bb5f5
   note:    expires_in 300; key fingerprint 1tzqjsfNrOxo_hyzG-wo5dSl_7CAbRsz6p2rZQUy6Uk
   note:    token cnf.jkt: 1tzqjsfNrOxo_hyzG-wo5dSl_7CAbRsz6p2rZQUy6Uk
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent s9c
== Agent s9c joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s9c scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint Mx_CAbzvDaOMe4zmK2msVJHIpLFynCmaa5N7JkkOQw8, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s9c/fa8eb39ded304fc9
   note:    expires_in 300; key fingerprint Mx_CAbzvDaOMe4zmK2msVJHIpLFynCmaa5N7JkkOQw8
   note:    token cnf.jkt: Mx_CAbzvDaOMe4zmK2msVJHIpLFynCmaa5N7JkkOQw8
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate s9a --to s9b --scope read:data:* --as s9d --save-proof d9
== s9a hands ['read:data:*'] to s9b  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); proof signed by s9a's own key (eyJ0eXAiOi…(469 chars)); to s9b, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1098 chars)
   note:    delegated token kept as 's9d' (goes with s9b's key); expires_in 299; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names s9b's key: expected 1tzqjsfNrOxo_hyzG-wo5dSl_7CAbRsz6p2rZQUy6Uk, got 1tzqjsfNrOxo_hyzG-wo5dSl_7CAbRsz6p2rZQUy6Uk: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 replay s9a delegate --proof-label d9 --to s9c --scope read:data:*
== s9a hands ['read:data:*'] to s9c (replay of d9)  [security reviewer]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); saved proof 'd9' sent again (eyJ0eXAiOi…(469 chars)); to s9c, scope ['read:data:*']
   answer:  HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected invalid_key_proof, got invalid_key_proof: MATCH
   check:   detail: expected proof of the agent's key is missing or invalid, got proof of the agent's key is missing or invalid: MATCH
   check:   WWW-Authenticate: expected DPoP error="invalid_dpop_proof", got DPoP error="invalid_dpop_proof": MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s9a's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 6 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — The honest hand-on s9a to s9b: HTTP 200 (kept as s9d, chain of 1). The same token and saved proof sent again naming s9c: HTTP 401 invalid_key_proof, no token (6 checks matched).

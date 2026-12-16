# P02-T1 — Three agents hand work along and each proves its own key [ACCEPTANCE] (T-1) — real outside consumer

**Mode:** both (Container section first, VPS section second)

**Who:** Three agents in a pipeline: A hands part of its work to B, and B hands a narrower part on to C. Played by the test program.

**What:** A hands "read data" to B, proving A's key. B then hands the narrower "read reports" on to C, using the token it received and proving B's own key (the second hop). An outside service checks both handed-on tokens.

**Why:** Pipelines of agents are the main use of hand-on. If the second hop could not prove its key, honest pipelines would break on upgrade; if a token named the wrong key, the wrong agent could act on it.

**How to run:** Source the environment file. `p02 agent t1a`, `t1b`, `t1c`; `p02 delegate t1a --to t1b --scope read:data:* --as t1b1`; `p02 delegate t1b1 --to t1c --scope read:data:reports --as t1c1`; `p02 show t1b1`; `p02 show t1c1`.

**Expected:** Both hand-ons HTTP 200. B's token: permission `read:data:*`, names B's key, a chain of 1. C's token: permission `read:data:reports`, names C's key, a chain of 2 (A, then B). All MATCH.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:23Z, branch commit dd5c9e0.

```
$ p02 agent t1a
== Agent t1a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t1a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint dJQNPPPLtAYG_WHTQebAoJxH32V4RMbBWZO747j7Kxo, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t1a/2b912ba524fb07b2
   note:    expires_in 300; key fingerprint dJQNPPPLtAYG_WHTQebAoJxH32V4RMbBWZO747j7Kxo
   note:    token cnf.jkt: dJQNPPPLtAYG_WHTQebAoJxH32V4RMbBWZO747j7Kxo
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent t1b
== Agent t1b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t1b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t1b/4a8006c5197888e7
   note:    expires_in 300; key fingerprint nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo
   note:    token cnf.jkt: nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent t1c
== Agent t1c joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t1c scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t1c/9893865e5f202e82
   note:    expires_in 300; key fingerprint oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU
   note:    token cnf.jkt: oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate t1a --to t1b --scope read:data:* --as t1b1
== t1a hands ['read:data:*'] to t1b  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); proof signed by t1a's own key (eyJ0eXAiOi…(469 chars)); to t1b, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1102 chars)
   note:    delegated token kept as 't1b1' (goes with t1b's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names t1b's key: expected nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo, got nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate t1b1 --to t1c --scope read:data:reports --as t1c1
== t1b1 hands ['read:data:reports'] to t1c  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(1102 chars); proof signed by t1b's own key (eyJ0eXAiOi…(469 chars)); to t1c, scope ['read:data:reports']
   answer:  HTTP 200, new token eyJhbGciOi…(1494 chars)
   note:    delegated token kept as 't1c1' (goes with t1c's key); expires_in 300; chain of 2
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names t1c's key: expected oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU, got oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show t1b1
== Check t1b1's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1102 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/t1b/4a8006c5197888e7
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid (none); session_exp (none)
   note:    delegation chain: 1 step(s): t1a
   note:    cnf.jkt nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals t1b's key fingerprint: expected nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo, got nLo4y-XmcWW9iS4ZPnq4lXUYeEnyOigLq6JvavPeTuo: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 show t1c1
== Check t1c1's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1494 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/t1c/9893865e5f202e82
   note:    scope ['read:data:reports']; lifetime 300 s
   note:    sid (none); session_exp (none)
   note:    delegation chain: 2 step(s): t1a, then t1b
   note:    cnf.jkt oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals t1c's key fingerprint: expected oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU, got oFtwzTJ-ujd4ChfzrmK9OBKoYEV0qNNhHiITd_DcGMU: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — t1a handed read:data:* to t1b (HTTP 200) and t1b, proving its own key, handed read:data:reports on to t1c (HTTP 200). B's token: read:data:*, cnf.jkt = t1b's key (nLo4y-…), chain 1 (t1a). C's token: read:data:reports, cnf.jkt = t1c's key (oFtwzT…), chain 2 (t1a, then t1b). All checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:34Z, branch commit dd5c9e0.

```
$ p02 agent t1a
== Agent t1a joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t1a scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint bpNmXuBDJMC5ebvmbXQv3wqCDOmu6TrAZZhvUiCRn4M, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t1a/27c03322b46dfdc0
   note:    expires_in 300; key fingerprint bpNmXuBDJMC5ebvmbXQv3wqCDOmu6TrAZZhvUiCRn4M
   note:    token cnf.jkt: bpNmXuBDJMC5ebvmbXQv3wqCDOmu6TrAZZhvUiCRn4M
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent t1b
== Agent t1b joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t1b scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t1b/5c98f9395ea9facd
   note:    expires_in 300; key fingerprint MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM
   note:    token cnf.jkt: MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 agent t1c
== Agent t1c joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=t1c scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/t1c/2716281bcd1de405
   note:    expires_in 300; key fingerprint ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s
   note:    token cnf.jkt: ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate t1a --to t1b --scope read:data:* --as t1b1
== t1a hands ['read:data:*'] to t1b  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(672 chars); proof signed by t1a's own key (eyJ0eXAiOi…(469 chars)); to t1b, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1098 chars)
   note:    delegated token kept as 't1b1' (goes with t1b's key); expires_in 299; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names t1b's key: expected MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM, got MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 delegate t1b1 --to t1c --scope read:data:reports --as t1c1
== t1b1 hands ['read:data:reports'] to t1c  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(1098 chars); proof signed by t1b's own key (eyJ0eXAiOi…(469 chars)); to t1c, scope ['read:data:reports']
   answer:  HTTP 200, new token eyJhbGciOi…(1486 chars)
   note:    delegated token kept as 't1c1' (goes with t1c's key); expires_in 299; chain of 2
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names t1c's key: expected ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s, got ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show t1b1
== Check t1b1's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1098 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/t1b/5c98f9395ea9facd
   note:    scope ['read:data:*']; lifetime 299 s
   note:    sid (none); session_exp (none)
   note:    delegation chain: 1 step(s): t1a
   note:    cnf.jkt MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals t1b's key fingerprint: expected MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM, got MxFKGxofMCB5NA_3_wwQ1fc_JJDfBq4PGFUqniYkYcM: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
$ p02 show t1c1
== Check t1c1's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(1486 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/t1c/2716281bcd1de405
   note:    scope ['read:data:reports']; lifetime 299 s
   note:    sid (none); session_exp (none)
   note:    delegation chain: 2 step(s): t1a, then t1b
   note:    cnf.jkt ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals t1c's key fingerprint: expected ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s, got ykGH_uMZHMP5UXTV-merl3s8MOO_A1y32ufh69-kE4s: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — t1a to t1b (HTTP 200) and t1b, proving its own key, to t1c with read:data:reports (HTTP 200). B's token: read:data:*, cnf.jkt = t1b's key (MxFKGx…), chain 1 (t1a). C's token: read:data:reports, cnf.jkt = t1c's key (ykGH_u…), chain 2 (t1a, then t1b). All checks matched.

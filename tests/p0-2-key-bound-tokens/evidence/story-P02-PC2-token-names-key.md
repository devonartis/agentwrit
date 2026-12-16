# P02-PC2 — The agent's token names the agent's key [PRECONDITION] (PC-02)

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, checking the foundation every other story relies on.

**What:** An AI agent joins the broker with a private key it made itself. The reviewer then reads the agent's token through the broker's public "check this token" route, exactly as any outside service would, and compares the key fingerprint written inside the token with the fingerprint of the key the agent joined with.

**Why:** After this fix, the broker refuses renew, release and hand-on unless the caller proves it holds the agent's key. If the token does not record which key that is, the broker has nothing to compare a proof against, and none of the protections below can work.

**How to run:** Source the environment file. `p02 agent pc2` (the app invites an agent and the agent joins), then `p02 show pc2` (an outside service checks the token).

**Expected:** The agent joins (HTTP 200) and the program reports "cnf.jkt matches this agent's key: yes". The check says the token is valid, and the key fingerprint in it (`cnf.jkt`) equals the agent's own key fingerprint (MATCH).

## Test Output — Container mode

Run at 2026-12-16T21:47:55Z, branch commit 2ebeeaf.

```
$ p02 agent pc2
== Agent pc2 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=pc2 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint xgJHxQWfYQ6LxD6rM_WexB0nqUX-x4DNI5FKt1aRQFs, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/pc2/7c4269cff597a9f5
   note:    expires_in 300; key fingerprint xgJHxQWfYQ6LxD6rM_WexB0nqUX-x4DNI5FKt1aRQFs
   note:    token cnf.jkt: xgJHxQWfYQ6LxD6rM_WexB0nqUX-x4DNI5FKt1aRQFs
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show pc2
== Check pc2's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/pc2/7c4269cff597a9f5
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid a744a4233635c43ec8fd0b70630a0d6d; session_exp 1797461275
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt xgJHxQWfYQ6LxD6rM_WexB0nqUX-x4DNI5FKt1aRQFs
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals pc2's key fingerprint: expected xgJHxQWfYQ6LxD6rM_WexB0nqUX-x4DNI5FKt1aRQFs, got xgJHxQWfYQ6LxD6rM_WexB0nqUX-x4DNI5FKt1aRQFs: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container) — The agent joined (HTTP 200) and its token's cnf.jkt equals its key fingerprint (xgJHxQ…). The outside service's check said valid: yes, cnf present, and cnf.jkt equal to pc2's key fingerprint. All 5 checks matched.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:20Z, branch commit dd5c9e0.

```
$ p02 agent pc2
== Agent pc2 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=pc2 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint qF4c61EPNlrmAFISJ-m8fXeqez4VUHctqU0mESDNqxk, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/pc2/ee7e2f24764e4630
   note:    expires_in 300; key fingerprint qF4c61EPNlrmAFISJ-m8fXeqez4VUHctqU0mESDNqxk
   note:    token cnf.jkt: qF4c61EPNlrmAFISJ-m8fXeqez4VUHctqU0mESDNqxk
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show pc2
== Check pc2's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/pc2/ee7e2f24764e4630
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid ccac74f8f9694acdd5a407bc7083c027; session_exp 1797461721
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt qF4c61EPNlrmAFISJ-m8fXeqez4VUHctqU0mESDNqxk
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals pc2's key fingerprint: expected qF4c61EPNlrmAFISJ-m8fXeqez4VUHctqU0mESDNqxk, got qF4c61EPNlrmAFISJ-m8fXeqez4VUHctqU0mESDNqxk: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The agent joined (HTTP 200); its token's cnf.jkt (qF4c61…) equals its key fingerprint. The outside service's check: valid: yes, cnf present, cnf.jkt equal to pc2's key. All 5 checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:58:40Z, branch commit dd5c9e0.

```
$ p02 agent pc2
== Agent pc2 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=pc2 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint oaKjuyAs1EcycbrLyd5Jxqgo3rKOXZwv1JlPvZkeKT0, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/pc2/a3c2ade7fe263d59
   note:    expires_in 300; key fingerprint oaKjuyAs1EcycbrLyd5Jxqgo3rKOXZwv1JlPvZkeKT0
   note:    token cnf.jkt: oaKjuyAs1EcycbrLyd5Jxqgo3rKOXZwv1JlPvZkeKT0
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show pc2
== Check pc2's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/pc2/a3c2ade7fe263d59
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid f7a2591870131c502cc2fd9a3d74d185; session_exp 1797461920
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt oaKjuyAs1EcycbrLyd5Jxqgo3rKOXZwv1JlPvZkeKT0
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected yes, got yes: MATCH
   check:   cnf.jkt equals pc2's key fingerprint: expected oaKjuyAs1EcycbrLyd5Jxqgo3rKOXZwv1JlPvZkeKT0, got oaKjuyAs1EcycbrLyd5Jxqgo3rKOXZwv1JlPvZkeKT0: MATCH

RESULT: all 3 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — The agent joined (HTTP 200); token cnf.jkt (oaKjuy…) equals its key fingerprint; the outside service's check said valid: yes with the same cnf.jkt. All 5 checks matched.

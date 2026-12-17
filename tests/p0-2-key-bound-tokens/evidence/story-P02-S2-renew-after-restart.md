# P02-S2 — The agent can still renew after a broker restart [ACCEPTANCE] (AC-02)

**Mode:** both (Container section first, VPS section second)

**Who:** An agent that is running when the operator restarts or redeploys the broker.

**What:** The agent joins; the broker is restarted with the same database and signing key; the agent renews with a proof of its key.

**Why:** The broker keeps its list of joined agents in memory only, and it vanishes at restart. If the broker looked the agent's key up there, every deploy would break every running agent. The key fingerprint travels inside the token itself, so renewal must still work.

**How to run:** Source the environment file. `p02 agent s2`, `p02_broker new` (restart: in Container mode the container is recreated with its data volume kept; in VPS mode the binary is stopped and started on the same files), `p02 renew s2`.

**Expected:** The broker is healthy again within 15 seconds. The renewal answers HTTP 200 with the same key fingerprint, all MATCH.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:33Z, branch commit dd5c9e0.

```
$ p02 agent s2
== Agent s2 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s2 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 9vI84di_XGDP5YJhHeYeQcOe6QW9YLCwvS7FGb8T_CM, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s2/a44e8499341eb681
   note:    expires_in 300; key fingerprint 9vI84di_XGDP5YJhHeYeQcOe6QW9YLCwvS7FGb8T_CM
   note:    token cnf.jkt: 9vI84di_XGDP5YJhHeYeQcOe6QW9YLCwvS7FGb8T_CM
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02_broker new
broker version: new (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p02 renew s2
== s2 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s2's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s2/a44e8499341eb681, got spiffe://agentwrit.local/agent/p02-test/s2/a44e8499341eb681: MATCH
   check:   same sid: expected 207c07c368f0c171343c093df3d3c8b3, got 207c07c368f0c171343c093df3d3c8b3: MATCH
   check:   same session_exp: expected 1797461853, got 1797461853: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected 9vI84di_XGDP5YJhHeYeQcOe6QW9YLCwvS7FGb8T_CM, got 9vI84di_XGDP5YJhHeYeQcOe6QW9YLCwvS7FGb8T_CM: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — s2 joined, then the broker container was recreated on the same data volume (docker inspect afterwards: p02test-broker-1 created 21:57:33.886Z, started 21:57:34.062Z, i.e. during this story) and was healthy again (HTTP 200). s2 then renewed with its own proof: HTTP 200, same cnf.jkt, all 9 checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:44Z, branch commit dd5c9e0.

```
$ p02 agent s2
== Agent s2 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s2 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint fTv5WjzOJlha2A6c0wfX7FJPqDZTLl_AIqJxthyT2CA, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s2/91608b8bbc3e6c8e
   note:    expires_in 300; key fingerprint fTv5WjzOJlha2A6c0wfX7FJPqDZTLl_AIqJxthyT2CA
   note:    token cnf.jkt: fTv5WjzOJlha2A6c0wfX7FJPqDZTLl_AIqJxthyT2CA
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02_broker new
broker version: new (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p02 renew s2
== s2 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s2's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s2/91608b8bbc3e6c8e, got spiffe://agentwrit.local/agent/p02-test/s2/91608b8bbc3e6c8e: MATCH
   check:   same sid: expected 9749693b5d095d6953d713356f351233, got 9749693b5d095d6953d713356f351233: MATCH
   check:   same session_exp: expected 1797462045, got 1797462045: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected fTv5WjzOJlha2A6c0wfX7FJPqDZTLl_AIqJxthyT2CA, got fTv5WjzOJlha2A6c0wfX7FJPqDZTLl_AIqJxthyT2CA: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — s2 joined; the bare broker was stopped and started again on the same database and signing key (its log restarts at 22:00:46Z with 'signing key loaded' from the existing key file and the existing database) and was healthy (HTTP 200). s2 then renewed with its own proof: HTTP 200, same cnf.jkt, all 9 checks matched.

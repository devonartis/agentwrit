# P02-S3 — The agent releases its token with proof [ACCEPTANCE] (AC-03)

**Mode:** both (Container section first, VPS section second)

**Who:** An AI agent that has finished its task and hands its token back. Played by the test program; an outside service then checks the token.

**What:** The agent releases (cancels) its own token, sending a proof made with its own key. Then an outside service asks the broker whether the token is still good.

**Why:** Releasing is how an agent shrinks its exposure when it is done. If honest release breaks after the fix, tokens stay alive longer than needed, which is exactly the window a thief uses.

**How to run:** Source the environment file. `p02 agent s3`, `p02 release s3`, `p02 show s3 --expect-valid no`.

**Expected:** Release answers HTTP 204 (done, nothing to return). The outside service's check then says `valid: no`.

## Test Output — Container mode

Run at 2026-12-16T21:48:04Z, branch commit 2ebeeaf.

```
$ p02 agent s3
== Agent s3 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s3 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint wMWYk3PvAeRhS7RAxewZYp62Dmlvfp65kiJDwXKV3Ws, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s3/fe1b1c86a0ebce27
   note:    expires_in 300; key fingerprint wMWYk3PvAeRhS7RAxewZYp62Dmlvfp65kiJDwXKV3Ws
   note:    token cnf.jkt: wMWYk3PvAeRhS7RAxewZYp62Dmlvfp65kiJDwXKV3Ws
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 release s3
== s3 releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); proof signed by s3's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s3 --expect-valid no
== Check s3's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container) — With a proof from its own key the agent's release answered HTTP 204, and the outside service's check then said valid: no. All checks matched.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:30Z, branch commit dd5c9e0.

```
$ p02 agent s3
== Agent s3 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s3 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint tQJgKZ1G60eD6XT3JWiqW1EQEbd8lWElmb-tTpQDz0Y, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s3/2904174bcabaface
   note:    expires_in 300; key fingerprint tQJgKZ1G60eD6XT3JWiqW1EQEbd8lWElmb-tTpQDz0Y
   note:    token cnf.jkt: tQJgKZ1G60eD6XT3JWiqW1EQEbd8lWElmb-tTpQDz0Y
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 release s3
== s3 releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); proof signed by s3's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s3 --expect-valid no
== Check s3's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — Release with the agent's own proof answered HTTP 204; the program confirmed the token is no longer valid, and the outside service's check said valid: no. All checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:58:48Z, branch commit dd5c9e0.

```
$ p02 agent s3
== Agent s3 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s3 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint u12Q56uwAEzxoZqkrbL_bMJnG0qOsAD2HKblCQBxVOY, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s3/2ed202d7368b2487
   note:    expires_in 300; key fingerprint u12Q56uwAEzxoZqkrbL_bMJnG0qOsAD2HKblCQBxVOY
   note:    token cnf.jkt: u12Q56uwAEzxoZqkrbL_bMJnG0qOsAD2HKblCQBxVOY
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 release s3
== s3 releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(669 chars); proof signed by s3's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s3 --expect-valid no
== Check s3's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(669 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Release with the agent's own proof: HTTP 204; the outside service's check then said valid: no. All checks matched.

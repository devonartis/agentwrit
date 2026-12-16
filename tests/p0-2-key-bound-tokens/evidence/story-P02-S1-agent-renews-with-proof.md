# P02-S1 — The agent renews with proof of its key [ACCEPTANCE] (AC-01)

**Mode:** both (Container section first, VPS section second)

**Who:** An AI agent that keeps working past one token's lifetime, as agents do every few minutes. Played by the test program.

**What:** The agent joins with a 5-minute token, then renews it, sending along a small note signed with its own private key (a "proof"). This is the new normal for honest agents after the fix.

**Why:** The fix must not break honest agents. If renewal with a correct proof fails, or quietly changes what the token allows or how long the agent's session lasts, every long-running agent breaks on upgrade.

**How to run:** Source the environment file. `p02 agent s1`, then `p02 renew s1`. The program checks the new token itself and also asks the broker whether the old one is still valid.

**Expected:** Renewal answers HTTP 200 with a new token. The new token has the same agent, permissions, lifetime (300 s), session (`sid`, `session_exp`) and key fingerprint (`cnf.jkt`) as the old one, and the old token is no longer valid. Every check MATCH.

## Test Output — Container mode

Run at 2026-12-16T21:47:59Z, branch commit 2ebeeaf.

```
$ p02 agent s1
== Agent s1 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s1 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint bxhPlHeML2bbKV5J2zRVacbE8Gyat6U7-ONuvKbVyOU, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s1/71c444f1212bb2bb
   note:    expires_in 300; key fingerprint bxhPlHeML2bbKV5J2zRVacbE8Gyat6U7-ONuvKbVyOU
   note:    token cnf.jkt: bxhPlHeML2bbKV5J2zRVacbE8Gyat6U7-ONuvKbVyOU
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s1
== s1 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s1's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s1/71c444f1212bb2bb, got spiffe://agentwrit.local/agent/p02-test/s1/71c444f1212bb2bb: MATCH
   check:   same sid: expected ce141ec8c871cb0c9facb29f5923b4aa, got ce141ec8c871cb0c9facb29f5923b4aa: MATCH
   check:   same session_exp: expected 1797461279, got 1797461279: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected bxhPlHeML2bbKV5J2zRVacbE8Gyat6U7-ONuvKbVyOU, got bxhPlHeML2bbKV5J2zRVacbE8Gyat6U7-ONuvKbVyOU: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container) — With a proof from its own key the agent's renewal answered HTTP 200. The new token kept the same agent, sid, session_exp, scope read:data:*, 300 s lifetime and cnf.jkt; the old token is no longer valid. All 11 checks matched.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:25Z, branch commit dd5c9e0.

```
$ p02 agent s1
== Agent s1 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s1 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 3W5xgl9TLqGh0AGrxtFdEVUaSgqQrhtrlkkBS7ZvTL8, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s1/e4a6853a12d8b011
   note:    expires_in 300; key fingerprint 3W5xgl9TLqGh0AGrxtFdEVUaSgqQrhtrlkkBS7ZvTL8
   note:    token cnf.jkt: 3W5xgl9TLqGh0AGrxtFdEVUaSgqQrhtrlkkBS7ZvTL8
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s1
== s1 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s1's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s1/e4a6853a12d8b011, got spiffe://agentwrit.local/agent/p02-test/s1/e4a6853a12d8b011: MATCH
   check:   same sid: expected 9d3aa381b550796993303a3a7360f2f7, got 9d3aa381b550796993303a3a7360f2f7: MATCH
   check:   same session_exp: expected 1797461725, got 1797461725: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected 3W5xgl9TLqGh0AGrxtFdEVUaSgqQrhtrlkkBS7ZvTL8, got 3W5xgl9TLqGh0AGrxtFdEVUaSgqQrhtrlkkBS7ZvTL8: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — Renewal with the agent's own proof answered HTTP 200. The program's 9 checks all matched: new token valid; same agent, sid, session_exp, scope, 300 s lifetime and cnf.jkt; old token no longer valid.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:58:44Z, branch commit dd5c9e0.

```
$ p02 agent s1
== Agent s1 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s1 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint mw2GYeobpax1XeYfI48AAvCVQ0j9Q4YFsC7PWREyz2I, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s1/95246f0ca44e7205
   note:    expires_in 300; key fingerprint mw2GYeobpax1XeYfI48AAvCVQ0j9Q4YFsC7PWREyz2I
   note:    token cnf.jkt: mw2GYeobpax1XeYfI48AAvCVQ0j9Q4YFsC7PWREyz2I
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s1
== s1 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(669 chars); proof signed by s1's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(669 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s1/95246f0ca44e7205, got spiffe://agentwrit.local/agent/p02-test/s1/95246f0ca44e7205: MATCH
   check:   same sid: expected 5119912df32d98fe372d6325edaaff85, got 5119912df32d98fe372d6325edaaff85: MATCH
   check:   same session_exp: expected 1797461924, got 1797461924: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected mw2GYeobpax1XeYfI48AAvCVQ0j9Q4YFsC7PWREyz2I, got mw2GYeobpax1XeYfI48AAvCVQ0j9Q4YFsC7PWREyz2I: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Renewal with the agent's own proof: HTTP 200; all 9 checks matched (new token valid; same agent, sid, session_exp, scope, 300 s lifetime and cnf.jkt; old token no longer valid).

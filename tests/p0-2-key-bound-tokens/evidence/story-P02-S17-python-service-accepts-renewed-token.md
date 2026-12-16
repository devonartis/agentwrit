# P02-S17 — A Python agent renews and a separate Python service accepts the new token [ACCEPTANCE] (AC-17) — real outside consumer

**Mode:** both (Container section first, VPS section second)

**Who:** A developer's Python agent, and the owner of a separate service that trusts AgentWrit tokens. Neither is the broker. Both are played by the test program, as separate processes.

**What:** The agent joins and calls the service. It then renews with its key and calls the service again with the new token, and once more with the old one. The service checks each token with the broker's "check this token" route and reads the key fingerprint inside.

**Why:** The promise is made to the service owner: the fix must not break the services that accept agent tokens, and a token that was renewed away must stop working there.

**How to run:** Source the environment file. `p02 agent s17`, `p02 service s17`, `p02 renew s17`, `p02 service s17`, `p02 service s17 --token previous`.

**Expected:** First call: "accepted", key fingerprint equals s17's key. Renewal: HTTP 200. Second call: "accepted", same fingerprint. Call with the old token: "refused" (the broker says it is no longer valid).

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:12Z, branch commit dd5c9e0.

```
$ p02 agent s17
== Agent s17 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s17 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s17/18f9a2be010d3aa1
   note:    expires_in 300; key fingerprint fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q
   note:    token cnf.jkt: fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 service s17
== Outside service receives s17's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q
   check:   cnf.jkt equals s17's key fingerprint: expected fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q, got fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s17
== s17 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by s17's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s17/18f9a2be010d3aa1, got spiffe://agentwrit.local/agent/p02-test/s17/18f9a2be010d3aa1: MATCH
   check:   same sid: expected 5227ca6e519a2752eb2d4384fe8754e4, got 5227ca6e519a2752eb2d4384fe8754e4: MATCH
   check:   same session_exp: expected 1797461832, got 1797461832: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q, got fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
$ p02 service s17
== Outside service receives s17's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q
   check:   cnf.jkt equals s17's key fingerprint: expected fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q, got fXRh6ynM2LgPbJmdVY93d2T9Lfn9S2rM89w7yV2zh-Q: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 service s17 --token previous
== Outside service receives s17's previous token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  refused (validate says not valid)
   check:   service decision: expected refused, got refused: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — The separate service accepted s17's token (cnf.jkt fXRh6y… = s17's key). After renewal with the agent's own proof (HTTP 200, 9 checks matched) the service accepted the new token with the same cnf.jkt, and refused the previous token (validate says not valid).

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:25Z, branch commit dd5c9e0.

```
$ p02 agent s17
== Agent s17 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s17 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s17/f513dba61261c020
   note:    expires_in 300; key fingerprint oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE
   note:    token cnf.jkt: oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 service s17
== Outside service receives s17's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE
   check:   cnf.jkt equals s17's key fingerprint: expected oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE, got oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s17
== s17 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(672 chars); proof signed by s17's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(672 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/s17/f513dba61261c020, got spiffe://agentwrit.local/agent/p02-test/s17/f513dba61261c020: MATCH
   check:   same sid: expected 63feabe6902ee732777588739df52247, got 63feabe6902ee732777588739df52247: MATCH
   check:   same session_exp: expected 1797462025, got 1797462025: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE, got oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[command exit status: 0]
$ p02 service s17
== Outside service receives s17's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE
   check:   cnf.jkt equals s17's key fingerprint: expected oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE, got oG1uFuko259tmH_NOzUgIltuq1uX0vrOTYCclkwgmkE: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 service s17 --token previous
== Outside service receives s17's previous token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(672 chars)
   answer:  refused (validate says not valid)
   check:   service decision: expected refused, got refused: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — The separate service accepted s17's token (cnf.jkt oG1uFu… = s17's key); after renewal (HTTP 200, 9 checks matched) it accepted the new token with the same cnf.jkt and refused the previous one (validate says not valid).

# RT-S8: releasing again is quiet [ACCEPTANCE]

**Who:** Agent, then Operator

**What:** The agent releases its own pass; the operator then releases it twice more.

**Why:** An alarming error on a harmless retry sends people chasing nothing.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s8` with a broker running (see `user-stories.md`).

**Expected:** Both exit 0 with "Token is not active (already released, revoked or expired) — nothing to release."; two token_revoked_access events.

## container mode (2026-12-23T06:27Z, commit 1870b8e)

```
$ rt_client agent r-container
== Agent r-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=r-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint BERZOxRPB6s01UADUE2TZ4o5pPXAhidBW93V2A3CQZw, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/r-container/5d2a68ed32eb6276
   note:    expires_in 300; key fingerprint BERZOxRPB6s01UADUE2TZ4o5pPXAhidBW93V2A3CQZw
   note:    token cnf.jkt: BERZOxRPB6s01UADUE2TZ4o5pPXAhidBW93V2A3CQZw
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client release r-container
== r-container releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(693 chars); proof signed by r-container's own key (eyJ0eXAiOi…(474 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[exit 0]
validate -> {"valid":false,"error":"token is invalid or expired"}
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/r-container/5d2a68ed32eb6276 task=r-container orch=p02-test outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/r-container/5d2a68ed32eb6276 task=r-container orch=p02-test outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
$ rt_client agent r-bare
== Agent r-bare joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=r-bare scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint UNC0NoCFErv9umCDApNPvzBtEgqm3hofsJXNDosPJJo, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/r-bare/90afda728133c238
   note:    expires_in 300; key fingerprint UNC0NoCFErv9umCDApNPvzBtEgqm3hofsJXNDosPJJo
   note:    token cnf.jkt: UNC0NoCFErv9umCDApNPvzBtEgqm3hofsJXNDosPJJo
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client release r-bare
== r-bare releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(680 chars); proof signed by r-bare's own key (eyJ0eXAiOi…(474 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[exit 0]
validate -> {"valid":false,"error":"token is invalid or expired"}
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/r-bare/90afda728133c238 task=r-bare orch=p02-test outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/r-bare/90afda728133c238 task=r-bare orch=p02-test outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## Verdict

PASS in both modes: both retries exit 0 with the "not active" line; two token_revoked_access events.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
$ rt_client agent r-container
== Agent r-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=r-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 66CB1D1xKfJdDBFdjJ37K3vZ4oQa-E-nWYZRlt0DpnQ, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(745 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/r-container/868a37b094feb5d7
   note:    expires_in 300; key fingerprint 66CB1D1xKfJdDBFdjJ37K3vZ4oQa-E-nWYZRlt0DpnQ
   note:    token cnf.jkt: 66CB1D1xKfJdDBFdjJ37K3vZ4oQa-E-nWYZRlt0DpnQ
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client release r-container
== r-container releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(745 chars); proof signed by r-container's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[exit 0]
validate -> {"valid":false,"error":"token is invalid or expired"}
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
$ ./bin/awrit token release --token <token>
Token is not active (already released, revoked or expired) — nothing to release.
[exit 0]
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/r-container/868a37b094feb5d7 task=r-container orch=p02-test outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/r-container/868a37b094feb5d7 task=r-container orch=p02-test outcome=denied resource=/v1/token/release detail=revoked token used | path=/v1/token/release
```

## Verdict, container run at a2be1d3

PASS: both retries exit 0 with the "not active" line; two token_revoked_access events.

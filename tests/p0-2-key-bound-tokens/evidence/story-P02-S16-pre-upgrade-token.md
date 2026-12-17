# P02-S16 — A token issued before the upgrade works until it expires but cannot be renewed [ACCEPTANCE] (AC-16)

**Mode:** both (Container section first, VPS section second)

**Who:** An agent that joined on the previous version and is still running when the operator upgrades the broker.

**What:** The operator runs the previous version; an agent joins (its token names no key, because the old broker did not write one). The operator upgrades in place to this branch: same database, same signing key, our test stack only. The agent's token is then checked, renewed (with and without a proof) and released.

**Why:** An old token names no key, so no proof can be checked against it. If the new broker renewed it anyway, every agent running at upgrade time would keep the hole for as long as it kept renewing. If the upgrade cancelled it outright, running work would be cut off mid-task.

**How to run:** Source the environment file. `p02_build_prev`, `p02_broker prev`, `p02 agent s16 --expect-cnf no`, `p02_broker new`, `p02 show s16 --expect-cnf no`, `p02 renew s16 --expect 401 --code unauthorized`, `p02 renew s16 --proof none --expect 401 --code unauthorized`, `p02 release s16 --proof none --expect 204`, `p02 show s16 --expect-valid no --expect-cnf no`.

**Expected:** The agent joins on the old broker with no key fingerprint in its token. After the upgrade the token is still valid (no fingerprint). Both renewals refused with HTTP 401, error code `unauthorized`, detail "token renewal failed". Release without a proof: HTTP 204. Final check: valid: no. Everything after the upgrade finishes inside the 300-second token.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:59Z, branch commit dd5c9e0.

```
$ p02_build_prev
previous source at commit b3dee2f
built ./bin/broker-p02prev
built image agentwrit-broker:p02prev
[command exit status: 0]
$ p02_broker prev
broker version: prev (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p02 agent s16 --expect-cnf no
== Agent s16 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s16 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint A1OZUkRR15V0vJbuzm4z46anjsu5hMWmfDZgvoAB9oM, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(592 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s16/8aec5a6b7d1cba7e
   note:    expires_in 300; key fingerprint A1OZUkRR15V0vJbuzm4z46anjsu5hMWmfDZgvoAB9oM
   note:    token cnf.jkt: (none: this token names no key)
   note:    cnf.jkt matches this agent's key: no
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02_broker new
broker version: new (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p02 show s16 --expect-cnf no
== Check s16's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(592 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s16/8aec5a6b7d1cba7e
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 26e58d7a5e9790b9eaad7f99f75d84c5; session_exp 1797461880
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt (none)
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s16 --expect 401 --code unauthorized
== s16 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(592 chars); proof signed by s16's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 unauthorized "token renewal failed"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected unauthorized, got unauthorized: MATCH
   check:   detail: expected token renewal failed, got token renewal failed: MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s16's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[command exit status: 0]
$ p02 renew s16 --proof none --expect 401 --code unauthorized
== s16 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(592 chars); no proof (token only)
   answer:  HTTP 401 unauthorized "token renewal failed"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected unauthorized, got unauthorized: MATCH
   check:   detail: expected token renewal failed, got token renewal failed: MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s16's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[command exit status: 0]
$ p02 release s16 --proof none --expect 204
== s16 releases its token, sending none proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(592 chars); no proof (token only)
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s16 --expect-valid no --expect-cnf no
== Check s16's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(592 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — On the previous version (b3dee2f) s16 joined with a token that names no key. After the in-place upgrade to dd5c9e0 (same volume and signing key) the token was still valid with no cnf; renewal was refused with HTTP 401 unauthorized "token renewal failed" both with the agent's proof and with none; release without a proof answered HTTP 204; the final check said valid: no. The whole story ran inside the token's 300 seconds (started 21:57:59Z, a few seconds of work after the image build).

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:01:07Z, branch commit dd5c9e0.

```
$ p02_build_prev
previous source at commit b3dee2f
built ./bin/broker-p02prev
built image agentwrit-broker:p02prev
[command exit status: 0]
$ p02_broker prev
broker version: prev (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p02 agent s16 --expect-cnf no
== Agent s16 joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=s16 scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint U171I7Sx_boHKHsMoBZOMxqsZDf7cyZgJD8uHy1SmEg, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(592 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/s16/b4d0ec8829ae78c7
   note:    expires_in 300; key fingerprint U171I7Sx_boHKHsMoBZOMxqsZDf7cyZgJD8uHy1SmEg
   note:    token cnf.jkt: (none: this token names no key)
   note:    cnf.jkt matches this agent's key: no
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02_broker new
broker version: new (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p02 show s16 --expect-cnf no
== Check s16's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(592 chars)
   answer:  HTTP 200, valid: yes
   note:    agent spiffe://agentwrit.local/agent/p02-test/s16/b4d0ec8829ae78c7
   note:    scope ['read:data:*']; lifetime 300 s
   note:    sid 726f522eff73e2fb87328ceff0dc6711; session_exp 1797462070
   note:    delegation chain: 0 step(s)
   note:    cnf.jkt (none)
   check:   valid: expected yes, got yes: MATCH
   check:   cnf present: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 renew s16 --expect 401 --code unauthorized
== s16 renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(592 chars); proof signed by s16's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 401 unauthorized "token renewal failed"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected unauthorized, got unauthorized: MATCH
   check:   detail: expected token renewal failed, got token renewal failed: MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s16's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[command exit status: 0]
$ p02 renew s16 --proof none --expect 401 --code unauthorized
== s16 renews, sending none proof  [thief]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(592 chars); no proof (token only)
   answer:  HTTP 401 unauthorized "token renewal failed"
   check:   HTTP status: expected 401, got 401: MATCH
   check:   error_code: expected unauthorized, got unauthorized: MATCH
   check:   detail: expected token renewal failed, got token renewal failed: MATCH
   check:   no token in the answer: expected (none), got (none): MATCH
   check:   s16's token still valid afterwards: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[command exit status: 0]
$ p02 release s16 --proof none --expect 204
== s16 releases its token, sending none proof  [thief]
   sent:    POST /v1/token/release  token eyJhbGciOi…(592 chars); no proof (token only)
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[command exit status: 0]
$ p02 show s16 --expect-valid no --expect-cnf no
== Check s16's token with validate  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(592 chars)
   answer:  HTTP 200, valid: no
   check:   valid: expected no, got no: MATCH

RESULT: all 1 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — On the previous bare binary (b3dee2f) s16 joined with a token naming no key. After the in-place upgrade to dd5c9e0 (same database and key) the token was still valid with no cnf; renewal refused with HTTP 401 unauthorized "token renewal failed" with the agent's proof and with none; release without a proof HTTP 204; final check valid: no. All within the 300-second token.

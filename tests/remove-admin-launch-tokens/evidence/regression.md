# regression.sh — guard run, both modes (not story evidence)

`regression.sh` re-checks, in one pass, what must not change when the operator's launch-token route is removed (app route, operator tools, old route staying 404, the non-app refusal). It is a guard, not evidence: the story files are the evidence. Run once per mode against the running broker, after the stories.

Result in both modes: **Passed: 31, Failed: 1.** The one failing check is the script's own expectation, written before P0-6: it asks for `admin:revoke:*` outside the app's limit and expects a `scope_ceiling_exceeded` audit event; since P0-6 that request is refused one check earlier (reserved permission), recorded as `launch_token_denied`, outcome `denied`, for the same app, and no `scope_ceiling_exceeded` event is written. The refusal itself (HTTP 403 `forbidden`, no launch token) passes. Same cause as the RL-S5 and RL-S11 deviations. The script needs updating (use a non-reserved scope such as `delete:data:*` for the ceiling check); not changed here.

### Container: regression.sh
```
$ ./.plans/security-tests/remove-admin-launch-tokens/regression.sh
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:8080   run id: rlreg1797420843
-- broker and operator sign-in
  PASS: health answers 200
  PASS: operator signs in with the admin secret
-- R4 operator registers and manages apps (awrit)
  PASS: awrit app register returns app id and credentials
  PASS: awrit app list shows the new app
  PASS: awrit app get returns the app
-- R2 app route, inside the limit
  PASS: app signs in
  PASS: app token carries app:launch-tokens:*
  PASS: app creates a launch token inside its limit: 201
  PASS: response carries a launch_token
-- agent registration with that launch token
  PASS: agent registers and receives its own token
  PASS: token validate answers 200
  PASS: agent token is valid
-- R2 app route, outside the limit
  PASS: launch token outside the app's limit is refused: 403
  PASS: refusal says forbidden
  FAIL: audit holds scope_ceiling_exceeded for this app (outcome denied) (expected 'true', got 'false')
-- R3 operator token on the app route is still refused
  PASS: operator token on /v1/app/launch-tokens: 403
  PASS: refusal is insufficient_scope
-- R1 the old operator route is gone (404 for every caller and method)
  PASS: operator token, POST: 404
  PASS: no launch_token was handed back
  PASS: app token, POST: 404
  PASS: no token at all, POST: 404
  PASS: operator token, GET: 404
  PASS: operator token, DELETE: 404
-- spec section 3: a caller that is not an app is refused on the app route
  PASS: app cannot delegate app:launch-tokens:* to its agent: 403
  PASS: the agent's own token is refused on the app route: 403
  PASS: no launch_token was handed to the agent
-- R4 operator cancels the agent and reads the audit trail (awrit)
  PASS: awrit revoke --level agent reports revoked
  PASS: cancelled agent token is no longer valid
  PASS: audit holds launch_token_issued events
-- R4 operator updates and removes the app (awrit)
  PASS: awrit app update changes the limit
  PASS: awrit app remove reports inactive
  PASS: removed app can no longer sign in: 401

Passed: 31   Failed: 1
REGRESSION: FAIL
[command exit status: 1]
```

### Container: why the one check failed (where the regression run's refusal was recorded)
```
$ ./bin/awrit --json audit events --event-type launch_token_denied | jq -c ".events[] | select(.detail | test(\"rl-reg-greedy\")) | {id, agent_id, outcome, detail}"; ./bin/awrit --json audit events --event-type scope_ceiling_exceeded | jq .total
{"id":"evt-000031","agent_id":"app:app-rlreg1797420843-08d439","outcome":"denied","detail":"launch token denied for agent=rl-reg-greedy by=app:app-rlreg1797420843-08d439 reason=reserved permission \"admin:revoke:*\""}
0
[command exit status: 0]
```

### VPS: regression.sh
```
$ ./.plans/security-tests/remove-admin-launch-tokens/regression.sh
=== remove-admin-launch-tokens regression ===
Broker: http://127.0.0.1:8080   run id: rlreg1797421075
-- broker and operator sign-in
  PASS: health answers 200
  PASS: operator signs in with the admin secret
-- R4 operator registers and manages apps (awrit)
  PASS: awrit app register returns app id and credentials
  PASS: awrit app list shows the new app
  PASS: awrit app get returns the app
-- R2 app route, inside the limit
  PASS: app signs in
  PASS: app token carries app:launch-tokens:*
  PASS: app creates a launch token inside its limit: 201
  PASS: response carries a launch_token
-- agent registration with that launch token
  PASS: agent registers and receives its own token
  PASS: token validate answers 200
  PASS: agent token is valid
-- R2 app route, outside the limit
  PASS: launch token outside the app's limit is refused: 403
  PASS: refusal says forbidden
  FAIL: audit holds scope_ceiling_exceeded for this app (outcome denied) (expected 'true', got 'false')
-- R3 operator token on the app route is still refused
  PASS: operator token on /v1/app/launch-tokens: 403
  PASS: refusal is insufficient_scope
-- R1 the old operator route is gone (404 for every caller and method)
  PASS: operator token, POST: 404
  PASS: no launch_token was handed back
  PASS: app token, POST: 404
  PASS: no token at all, POST: 404
  PASS: operator token, GET: 404
  PASS: operator token, DELETE: 404
-- spec section 3: a caller that is not an app is refused on the app route
  PASS: app cannot delegate app:launch-tokens:* to its agent: 403
  PASS: the agent's own token is refused on the app route: 403
  PASS: no launch_token was handed to the agent
-- R4 operator cancels the agent and reads the audit trail (awrit)
  PASS: awrit revoke --level agent reports revoked
  PASS: cancelled agent token is no longer valid
  PASS: audit holds launch_token_issued events
-- R4 operator updates and removes the app (awrit)
  PASS: awrit app update changes the limit
  PASS: awrit app remove reports inactive
  PASS: removed app can no longer sign in: 401

Passed: 31   Failed: 1
REGRESSION: FAIL
[command exit status: 1]
```

### VPS: stop the bare broker by its process id; nothing left listening or running
```
$ kill "$(cat "$RL_WORK/vps/broker.pid")"; sleep 2; lsof -nP -iTCP:8080 -sTCP:LISTEN | wc -l; pgrep -fl "bin/broker" | wc -l; docker ps --filter name=agentwrit --format "{{.Names}}" | wc -l
       0
       0
       0
[command exit status: 0]
```

## Re-run after the fixes (implementer, 16 Dec 2026, fresh bare-binary broker)

**Why a re-run:** the single failed check above ("audit holds scope_ceiling_exceeded") asked for `admin:revoke:*`, which P0-6 now refuses one step earlier as a reserved permission (`launch_token_denied`), so no ceiling event was written. The refusal itself held. The check was meant to prove the app's limit, so its request now uses an ordinary permission outside the limit (`delete:data:*`). Commit under test: `d729669` plus the OpenAPI wording change (docs only). The broker was new: empty database, new signing key, new secret, in a scratch folder; stopped by its task id afterwards.

### Regression guard
```
$ ./.plans/security-tests/remove-admin-launch-tokens/regression.sh   (AA_ADMIN_SECRET and RL_WORK from the scratch folder)
-- R2 app route, outside the limit
  PASS: launch token outside the app's limit is refused: 403
  PASS: refusal says forbidden
  PASS: audit holds scope_ceiling_exceeded for this app (outcome denied)
-- R1 the old operator route is gone (404 for every caller and method)
  PASS: operator token, POST: 404 · app token, POST: 404 · no token, POST: 404 · GET: 404 · DELETE: 404
-- spec section 3: a caller that is not an app is refused on the app route
  PASS: app cannot delegate app:launch-tokens:* to its agent: 403
  PASS: the agent's own token is refused on the app route: 403
  PASS: no launch_token was handed to the agent
(all other sections PASS as in the runs above)

Passed: 32   Failed: 0
REGRESSION: PASS
```

### Core contract smoke test (the CI gate smoke-l25 runs this)
```
$ ./scripts/smoke/core-contract.sh
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: app registered and signed in; launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/4398f28f37b17e63)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/4398f28f37b17e63)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)
L2.5 SMOKE: PASS
```

### Earlier security hardening (sec-l2b) — token text removed from this copy
```
$ ./tests/sec-l2b/integration.sh
  PASS: S1 generic error on invalid token · S2 revoked token generic error · S3 tampered token rejected (401) · S4 security headers · S6 oversized body 413
  SKIP: S5 HSTS needs a TLS certificate
  PASS: R1 admin auth · R2 agent registration · R3 token renewal · R4 revoked token rejected
  PASS: 9  FAIL: 0  SKIP: 1  TOTAL: 10
```

### Earlier fix P0-4 still holds: an operator token is not renewed
```
POST /v1/admin/auth -> HTTP 200
POST /v1/token/renew -> HTTP 403
"detail": "only agent tokens can be renewed"
```
(P0-6 "only agents delegate" is the regression guard's "app cannot delegate … 403" line above.)

**Verdict: PASS.** Every check passes on a fresh broker; nothing the earlier fixes closed has reopened.

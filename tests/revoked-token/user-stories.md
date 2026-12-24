# FIX-1 (#97): cancelled tokens — acceptance stories

Written 23 Dec 2026 by the implementer from the approved 21 Dec spec, reusing the approved
4 Nov stories. Fix: no owner approval needed for stories (rule of 16 Dec).

**In plain words.** An operator can cancel an agent's pass. Whoever then uses it is told only
"no" (`401`, `token verification failed`, never the word "revoked"). The operator is told whose
pass it was, on which task, and which door was tried (`token_revoked_access`). Releasing an
already-released token from `awrit` says there is nothing to do; it never says so about a token
that is still live.

**Infrastructure:** none beyond the local broker, Docker, `curl`, `jq`, `uv`.
**Modes:** every story in Container mode first, then on the bare binary.
**Set-up:** `source .../env.sh`; `rt_app rt-app`; `rt_login`.
"Refused" below means HTTP 401, detail `token verification failed`, no "revoked" in the body.

## Preconditions
### RT-PC1: binaries and tools [PRECONDITION]
Build `bin/broker`, `bin/awrit`, `bin/edsign` (from `tests/sec-l2b/edsign`). All exist.
### RT-PC2: broker up, operator and app sign in [PRECONDITION]
Broker healthy; `rt_app rt-app` and `rt_login` work; `rt_client check` matches.

## Stories
### RT-S1: an app holding a cancelled pass is refused [ACCEPTANCE]
App (a real outside consumer). Register an agent; `/v1/token/validate` says valid. Operator:
`awrit revoke --level token --target <jti>`. App: call `/v1/token/renew` with the pass.
**Expected:** refused, no new token; validate now says `valid:false` without "revoked".

### RT-S2: a thief learns nothing [ACCEPTANCE]
Security reviewer. Compare the answer for a cancelled pass and for `not-a-real-token`.
**Expected:** same status and same body apart from the request id.

### RT-S3: every level of cancelling names the owner [ACCEPTANCE]
Operator and App. Cancel by token, by agent, by task (two agents) and by chain (A hands work to
B through the client, operator cancels the chain at A, B's pass is used).
**Expected:** each use is refused and adds exactly one `token_revoked_access` and no
`token_auth_failed`, with agent, task, orchestrator, `outcome=denied`, the path as resource and
detail `revoked token used | path=<path>`, for a task cancel followed by ` | canceled_tasks=[<task>]`. For the chain: agent is B; task and orchestrator are A's.

### RT-S4: every protected door records itself [ACCEPTANCE]
Security reviewer. One cancelled agent tries `/v1/token/renew`, `/v1/delegate`, `/v1/token/release`.
**Expected:** three refusals, three events each naming its own path; no `token_released` event.

### RT-S5: bad passes are not reported as cancelled ones [ACCEPTANCE]
Security reviewer and Operator. Expired; tampered; garbage; a tampered copy of a cancelled agent's
pass; a pass both cancelled and expired.
**Expected:** all refused; each adds one `token_auth_failed` and no `token_revoked_access`.

### RT-S6: good passes still work [ACCEPTANCE]
App (the P0-2 client, which keeps the key). Delegate, renew, then an outside service receives the
new token; release it.
**Expected:** all succeed; the service accepts; no new `token_revoked_access` or `token_auth_failed`.

### RT-S7: the operator cannot release a live agent token without its key [ACCEPTANCE]
Operator: `awrit token release --token <live agent token>`.
**Expected:** exit non-zero, output shows `invalid_key_proof`, not "not active"; validate still says valid.

### RT-S8: releasing again after the agent released is quiet [ACCEPTANCE]
The agent releases its own token with its key (204; validate says invalid). Operator runs
`awrit token release` on it, twice.
**Expected:** both exit 0 and print `Token is not active (already released, revoked or expired) — nothing to release.`;
exactly two `token_revoked_access` events for the agent (by design, one per use).

### RT-S9: a refusal for another reason stays an error [ACCEPTANCE]
Get a live agent token. Restart the broker (same data and key) with `AA_AUDIENCE=rt-aud-other`.
Operator: `awrit token release`. Restart without it.
**Expected:** exit non-zero with `token audience mismatch`, never "not active"; after the restart
the token is still valid.

### RT-S10: the audit log holds no secrets [ACCEPTANCE]
Security reviewer. Export the audit log; search it for every token, app secret and admin secret used.
**Expected:** zero matches.

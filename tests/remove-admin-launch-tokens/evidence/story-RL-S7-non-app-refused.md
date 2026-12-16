# RL-S7 — A caller that is not an app is refused on the app route [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The security reviewer, checking the one new rule: only an app may write invitations (launch tokens).

**What:** The 11 Nov escape ended with an agent writing invitations with no one's limit applied. The story replays it: the app tries to hand its own agent (from RL-S4) the "create invitations" permission (`app:launch-tokens:*`) by delegation, and that agent, which is not an app, then calls the app's invitation address. Since P0-6 (merged before this branch) only agents may delegate and no agent may hold an app permission, so the first step is expected to be refused already; the story's own rule then says: record that refusal and stop. As extra proof we also send the agent's own token straight to the app's invitation address, and run the unit test that proves the handler's own "only an app" refusal, which the live broker cannot reach because the earlier checks stop every non-app caller first.

**Why:** If a non-app caller can write invitations, the removal of the operator's door can be bypassed through the app's door, and agents end up with powers no app's limit approved.

**How to run:** Source the environment file. Make sure the app's sign-in is current. The app asks `POST /v1/delegate` to give its agent `app:launch-tokens:*`. Record the answer. Then (extra) the agent's own token from RL-S4 asks `POST /v1/app/launch-tokens` for an invitation. The operator reads the audit trail for launch-token-denied events. Finally run `go test ./internal/admin/ -run TestHandleCreateLaunchToken_GuardWithoutMiddleware -count=1 -v`.

**Expected (as written on 11 Nov):** step 2 succeeds, step 3 is HTTP 403 "launch tokens can only be created by an app". **Expected now (16 Dec note):** step 2 is refused by P0-6, which the story says to record and stop. The extra agent-token call is refused with HTTP 403 and no launch token. The unit test passes, proving the handler's own refusal (HTTP 403 `forbidden`, "launch tokens can only be created by an app", audited `launch_token_denied`). This is the one new refusal, not the SEC-DELEG fix.

## Test Output — Container mode

### Container: steps 1-2, the app tries to delegate the invitation permission to its agent
```
$ jq -r .agent_id "$RL_WORK/agent.json"; rl_app_login; rl_call POST /v1/delegate "$RL_WORK/app.token" "$(jq -nc --arg to "$(jq -r .agent_id "$RL_WORK/agent.json")" '{delegate_to:$to, scope:["app:launch-tokens:*"]}')"; jq -r .access_token "$RL_WORK/last.body" > "$RL_WORK/delegated.token"; echo "delegated token saved: $(jq -r 'if .access_token then "yes" else "no" end' "$RL_WORK/last.body")"
spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted-token>)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "be1b933b3f6530ee"
}

delegated token saved: no
[command exit status: 0]
```

### Container (extra proof): the agent's own token asks the app's invitation address; then the audit trail
```
$ rl_call POST /v1/app/launch-tokens "$RL_WORK/agent.token" '{"agent_name":"rl-by-agent","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; ./bin/awrit audit events --event-type launch_token_denied; echo "launch tokens issued so far: $(./bin/awrit --json audit events --event-type launch_token_issued | jq .total)"
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "a0d73840a4df1229"
}

ID          TIMESTAMP                       EVENT TYPE           AGENT ID                    OUTCOME  DETAIL
evt-000016  2026-12-16T11:25:16.328711589Z  launch_token_denied  app:app-rl-pipeline-2247d0  denied   launch token denied for agent=rl-greedy by=app:app-rl-pip...
Showing 1 of 1 events (offset=0, limit=100)
launch tokens issued so far: 1
[command exit status: 0]
```

### Unit test: the handler's own 'only an app' refusal (mode-independent, run once)
```
$ env GOTOOLCHAIN=go1.26.12 go test ./internal/admin/ -run TestHandleCreateLaunchToken_GuardWithoutMiddleware -count=1 -v
=== RUN   TestHandleCreateLaunchToken_GuardWithoutMiddleware
=== RUN   TestHandleCreateLaunchToken_GuardWithoutMiddleware/admin
[AA:store:OK] 2026-12-16T11:26:04Z | sqlite | database initialized | path=<tmp-path>
[AA:store:OK] 2026-12-16T11:26:04Z | sqlite | database closed
=== RUN   TestHandleCreateLaunchToken_GuardWithoutMiddleware/spiffe://test.local/agent/orch/task/inst
[AA:store:OK] 2026-12-16T11:26:04Z | sqlite | database initialized | path=<tmp-path>
[AA:store:OK] 2026-12-16T11:26:04Z | sqlite | database closed
--- PASS: TestHandleCreateLaunchToken_GuardWithoutMiddleware (0.01s)
    --- PASS: TestHandleCreateLaunchToken_GuardWithoutMiddleware/admin (0.01s)
    --- PASS: TestHandleCreateLaunchToken_GuardWithoutMiddleware/spiffe://test.local/agent/orch/task/inst (0.00s)
PASS
ok  	github.com/devonartis/agentwrit/internal/admin	0.270s
[command exit status: 0]
```

## Verdict (container)

PASS, under the story's own stop rule. As the 16 Dec note foresaw, step 2 could not be run as written on 11 Nov: the app's attempt to hand its agent `app:launch-tokens:*` was refused, HTTP 403 `forbidden`, "only agents can delegate" (P0-6), and no delegated token exists. The story says: record it and stop. Recorded; the owner is told in the README.
Extra proof that no non-app caller can write invitations: the agent's own token at `POST /v1/app/launch-tokens` got HTTP 403 `insufficient_scope` ("token lacks required scope: app:launch-tokens:*") and no launch token; the issued count stayed at 1. Because the route's own permission check turns the agent away first, the handler's new "only an app" check is not reachable live, and no `launch_token_denied` event for this call appears in the trail (the one listed, evt-000016, is RL-S5's reserved-permission refusal). That new check is proven by the unit test `TestHandleCreateLaunchToken_GuardWithoutMiddleware`: it calls the handler directly with an operator subject (`admin`) and an agent subject, both holding `app:launch-tokens:*`; both PASS, which per the test's assertions means HTTP 403, type `forbidden`, detail "launch tokens can only be created by an app", and exactly one `launch_token_denied` entry with outcome `denied` for that caller. This is the one new refusal, not the SEC-DELEG fix.

## Test Output — VPS mode

### VPS: steps 1-2, the app tries to delegate; then (extra) the agent's own token at the app's invitation address; then the audit trail
```
$ jq -r .agent_id "$RL_WORK/agent.json"; rl_app_login; rl_call POST /v1/delegate "$RL_WORK/app.token" "$(jq -nc --arg to "$(jq -r .agent_id "$RL_WORK/agent.json")" '{delegate_to:$to, scope:["app:launch-tokens:*"]}')"; jq -r .access_token "$RL_WORK/last.body" > "$RL_WORK/delegated.token"; echo "delegated token saved: $(jq -r 'if .access_token then "yes" else "no" end' "$RL_WORK/last.body")"; rl_call POST /v1/app/launch-tokens "$RL_WORK/agent.token" '{"agent_name":"rl-by-agent","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'; ./bin/awrit audit events --event-type launch_token_denied; echo "launch tokens issued so far: $(./bin/awrit --json audit events --event-type launch_token_issued | jq .total)"
spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada
POST /v1/app/auth -> HTTP 200 (app token starts: <redacted-token>)
POST /v1/delegate -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "only agents can delegate",
  "instance": "/v1/delegate",
  "error_code": "forbidden",
  "request_id": "7cf2875d7c4cbe6b"
}

delegated token saved: no
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:insufficient_scope",
  "title": "Forbidden",
  "status": 403,
  "detail": "token lacks required scope: app:launch-tokens:*",
  "instance": "/v1/app/launch-tokens",
  "error_code": "insufficient_scope",
  "request_id": "3c9b9160abb47182"
}

ID          TIMESTAMP                    EVENT TYPE           AGENT ID                    OUTCOME  DETAIL
evt-000016  2026-12-16T11:35:12.973479Z  launch_token_denied  app:app-rl-pipeline-690f6b  denied   launch token denied for agent=rl-greedy by=app:app-rl-pip...
Showing 1 of 1 events (offset=0, limit=100)
launch tokens issued so far: 1
[command exit status: 0]
```

## Verdict (VPS)

PASS, under the story's own stop rule, same as container mode. Step 2 refused: HTTP 403 `forbidden`, "only agents can delegate" (P0-6); no delegated token. Extra proof: the agent's own token at the app's invitation address got HTTP 403 `insufficient_scope`, no launch token, issued count still 1; the only `launch_token_denied` event is RL-S5's (evt-000016). The handler's own "only an app" refusal is proven by the unit test recorded above (it does not depend on the mode).

# RL-S8 — Everything else the operator does still works [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, in a normal week.

**What:** The operator reviews the audit trail, narrows the `rl-pipeline` app's limit, cancels the agent from RL-S4, and finally removes the app, all with the command-line tool `awrit`.

**Why:** Removing one address must not damage the operator's other tools. If cancel or audit broke, the operator could neither stop a bad agent nor see what happened.

**How to run:** Source the environment file. List the last 100 audit events. Update the app's limit to `read:data:*` only and view the app. Cancel the RL-S4 agent at agent level, then ask the broker whether its token is still valid (as any service would). Remove the app, then try the app's sign-in again.

**Expected:** The audit table lists app registration, app sign-in, the launch token issued, the agent registered, the denials from RL-S5 and the refusal from RL-S7, with no client secret or token text. The app's limit reads only `read:data:*`. The cancel reports revoked and validation answers `valid: false`. App removal reports `inactive`, and the app can no longer sign in (HTTP 401).

## Test Output — Container mode

### Container: step 1, the audit trail
```
$ ./bin/awrit audit events --limit 100
ID          TIMESTAMP                       EVENT TYPE              AGENT ID                                                             OUTCOME  DETAIL
evt-000001  2026-12-16T11:24:06.058030626Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000002  2026-12-16T11:24:17.524466381Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000003  2026-12-16T11:24:26.744956011Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000004  2026-12-16T11:24:37.992077418Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000005  2026-12-16T11:24:38.048885668Z  scope_violation         admin                                                                denied   scope_violation | required=app:launch-tokens:* | actual=a...
evt-000006  2026-12-16T11:24:41.04473192Z   admin_auth                                                                                   success  admin authenticated as admin
evt-000007  2026-12-16T11:24:41.252755878Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000008  2026-12-16T11:24:51.385485508Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000009  2026-12-16T11:24:51.573168883Z  app_registered                                                                               success  app=rl-pipeline client_id=rp-10e0e6f2eae9 scopes=[read:da...
evt-000010  2026-12-16T11:24:51.788004217Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000011  2026-12-16T11:24:51.999863633Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000012  2026-12-16T11:25:05.059516Z     app_authenticated                                                                            success  client_id=rp-10e0e6f2eae9 app_id=app-rl-pipeline-2247d0
evt-000013  2026-12-16T11:25:05.103085584Z  launch_token_issued                                                                          success  launch token issued for agent=rl-reader scope=[read:data:...
evt-000014  2026-12-16T11:25:05.385560042Z  agent_registered        spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8   success  Agent registered with scope [read:data:*] app_id=app-rl-p...
evt-000015  2026-12-16T11:25:05.390225876Z  token_issued            spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8   success  Token issued, jti=5ac2bd459f6ef0b8ba4627cee534a3a7, ttl=3...
evt-000016  2026-12-16T11:25:16.328711589Z  launch_token_denied     app:app-rl-pipeline-2247d0                                           denied   launch token denied for agent=rl-greedy by=app:app-rl-pip...
evt-000017  2026-12-16T11:25:16.352078131Z  scope_ceiling_exceeded  app:app-rl-pipeline-2247d0                                           denied   app=app-rl-pipeline-2247d0 requested=[read:data:* delete:...
evt-000018  2026-12-16T11:25:16.576582423Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000019  2026-12-16T11:25:28.574377762Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000020  2026-12-16T11:25:28.780183762Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000021  2026-12-16T11:25:40.73205817Z   admin_auth                                                                                   success  admin authenticated as admin
evt-000022  2026-12-16T11:25:40.76776192Z   scope_violation         admin                                                                denied   scope_violation | required=app:launch-tokens:* | actual=a...
evt-000023  2026-12-16T11:25:40.964834712Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000024  2026-12-16T11:25:55.181992885Z  app_authenticated                                                                            success  client_id=rp-10e0e6f2eae9 app_id=app-rl-pipeline-2247d0
evt-000025  2026-12-16T11:25:55.230436135Z  scope_violation         app:app-rl-pipeline-2247d0                                           denied   delegation refused | caller=app:app-rl-pipeline-2247d0 | ...
evt-000026  2026-12-16T11:25:58.883408387Z  scope_violation         spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8   denied   scope_violation | required=app:launch-tokens:* | actual=r...
evt-000027  2026-12-16T11:25:59.112267762Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000028  2026-12-16T11:25:59.323173012Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000029  2026-12-16T11:26:38.314442669Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000030  2026-12-16T11:26:38.498034002Z  app_registered                                                                               success  app=rl-sdk-app client_id=rsa-3666a3609717 scopes=[read:da...
evt-000031  2026-12-16T11:26:51.822113175Z  app_authenticated                                                                            success  client_id=rsa-3666a3609717 app_id=app-rl-sdk-app-a7816e
evt-000032  2026-12-16T11:26:51.826816008Z  launch_token_issued                                                                          success  launch token issued for agent=rl-orch/rl-sdk-task scope=[...
evt-000033  2026-12-16T11:26:52.066353133Z  agent_registered        spiffe://agentwrit.local/agent/rl-orch/rl-sdk-task/11294758db401dc0  success  Agent registered with scope [read:data:customer-7291] app...
evt-000034  2026-12-16T11:26:52.071904717Z  token_issued            spiffe://agentwrit.local/agent/rl-orch/rl-sdk-task/11294758db401dc0  success  Token issued, jti=e675dd3ab6234c80c39edbbc0698af60, ttl=3...
evt-000035  2026-12-16T11:26:52.0911268Z    launch_token_denied     app:app-rl-sdk-app-a7816e                                            denied   launch token denied for agent=rl-orch/rl-sdk-greedy by=ap...
evt-000036  2026-12-16T11:26:52.098663008Z  token_released          spiffe://agentwrit.local/agent/rl-orch/rl-sdk-task/11294758db401dc0  success  token released | jti=e675dd3ab6234c80c39edbbc0698af60
evt-000037  2026-12-16T11:26:55.490237802Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000038  2026-12-16T11:26:55.698750302Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000039  2026-12-16T11:26:55.904824927Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000040  2026-12-16T11:27:09.456753211Z  admin_auth                                                                                   success  admin authenticated as admin
Showing 40 of 40 events (offset=0, limit=100)
[command exit status: 0]
```

### Container: steps 2-4, narrow the limit, cancel the agent, remove the app
```
$ ./bin/awrit app update --id "$(jq -r .app_id "$RL_WORK/app.json")" --scopes "read:data:*"; ./bin/awrit app get "$(jq -r .app_id "$RL_WORK/app.json")"; ./bin/awrit revoke --level agent --target "$(jq -r .agent_id "$RL_WORK/agent.json")"; rl_call POST /v1/token/validate none "$(jq -nc --rawfile t "$RL_WORK/agent.token" '{token:($t|rtrimstr("\n"))}')"; ./bin/awrit app remove --id "$(jq -r .app_id "$RL_WORK/app.json")"; rl_app_login
APP_ID                  SCOPES       TOKEN_TTL  UPDATED_AT
app-rl-pipeline-2247d0  read:data:*  1800s      2026-12-16T11:27:14Z
FIELD      VALUE
APP_ID     app-rl-pipeline-2247d0
NAME       rl-pipeline
CLIENT_ID  rp-10e0e6f2eae9
STATUS     active
SCOPES     read:data:*
TOKEN_TTL  1800s
CREATED    2026-12-16T11:24:51Z
UPDATED    2026-12-16T11:27:14Z
REVOKED  LEVEL  TARGET                                                              COUNT
true     agent  spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/2020b73912f3ebf8  1
POST /v1/token/validate -> HTTP 200
{
  "valid": false,
  "error": "token is invalid or expired"
}

APP_ID                  STATUS    DEREGISTERED_AT
app-rl-pipeline-2247d0  inactive  2026-12-16T11:27:15Z
App deregistered. The record is retained; credentials are revoked.
POST /v1/app/auth -> HTTP 401 (app token starts: ...)
[command exit status: 0]
```

## Verdict (container)

PASS — the audit table lists app registration (evt-000009), app sign-in (evt-000012), the launch token issued (evt-000013), the agent registered (evt-000014), the two RL-S5 denials (evt-000016 `launch_token_denied`, evt-000017 `scope_ceiling_exceeded`) and the RL-S7 refusals (evt-000025 delegation refused, evt-000026 the agent's call to the app address); no client secret or token text appears (details show client ids and token ids only). The limit now reads only `read:data:*`. The agent-level cancel reported `true`, count 1, and validation answered `valid: false`. Removal reported `inactive`, and the app's sign-in then got HTTP 401.

## Test Output — VPS mode

### VPS: step 1, the audit trail
```
$ ./bin/awrit audit events --limit 100
ID          TIMESTAMP                    EVENT TYPE              AGENT ID                                                             OUTCOME  DETAIL
evt-000001  2026-12-16T11:34:39.328288Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000002  2026-12-16T11:34:46.515519Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000003  2026-12-16T11:34:46.748083Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000004  2026-12-16T11:34:53.406494Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000005  2026-12-16T11:34:53.430943Z  scope_violation         admin                                                                denied   scope_violation | required=app:launch-tokens:* | actual=a...
evt-000006  2026-12-16T11:34:53.620189Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000007  2026-12-16T11:34:53.805698Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000008  2026-12-16T11:34:59.305002Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000009  2026-12-16T11:34:59.485536Z  app_registered                                                                               success  app=rl-pipeline client_id=rp-804e2c1e8ed9 scopes=[read:da...
evt-000010  2026-12-16T11:34:59.678918Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000011  2026-12-16T11:34:59.866731Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000012  2026-12-16T11:35:06.210394Z  app_authenticated                                                                            success  client_id=rp-804e2c1e8ed9 app_id=app-rl-pipeline-690f6b
evt-000013  2026-12-16T11:35:06.222936Z  launch_token_issued                                                                          success  launch token issued for agent=rl-reader scope=[read:data:...
evt-000014  2026-12-16T11:35:06.256743Z  agent_registered        spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada   success  Agent registered with scope [read:data:*] app_id=app-rl-p...
evt-000015  2026-12-16T11:35:06.257158Z  token_issued            spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada   success  Token issued, jti=db2844bfe451e535c830e014801f56f2, ttl=3...
evt-000016  2026-12-16T11:35:12.973479Z  launch_token_denied     app:app-rl-pipeline-690f6b                                           denied   launch token denied for agent=rl-greedy by=app:app-rl-pip...
evt-000017  2026-12-16T11:35:12.986332Z  scope_ceiling_exceeded  app:app-rl-pipeline-690f6b                                           denied   app=app-rl-pipeline-690f6b requested=[read:data:* delete:...
evt-000018  2026-12-16T11:35:13.178971Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000019  2026-12-16T11:35:13.365042Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000020  2026-12-16T11:35:13.550976Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000021  2026-12-16T11:35:20.060285Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000022  2026-12-16T11:35:20.074106Z  scope_violation         admin                                                                denied   scope_violation | required=app:launch-tokens:* | actual=a...
evt-000023  2026-12-16T11:35:20.267006Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000024  2026-12-16T11:35:27.205079Z  app_authenticated                                                                            success  client_id=rp-804e2c1e8ed9 app_id=app-rl-pipeline-690f6b
evt-000025  2026-12-16T11:35:27.222504Z  scope_violation         app:app-rl-pipeline-690f6b                                           denied   delegation refused | caller=app:app-rl-pipeline-690f6b | ...
evt-000026  2026-12-16T11:35:27.236962Z  scope_violation         spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada   denied   scope_violation | required=app:launch-tokens:* | actual=r...
evt-000027  2026-12-16T11:35:27.431055Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000028  2026-12-16T11:35:27.618827Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000029  2026-12-16T11:35:34.692971Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000030  2026-12-16T11:35:34.873474Z  app_registered                                                                               success  app=rl-sdk-app client_id=rsa-4556af6bb999 scopes=[read:da...
evt-000031  2026-12-16T11:35:35.167351Z  app_authenticated                                                                            success  client_id=rsa-4556af6bb999 app_id=app-rl-sdk-app-eabe4f
evt-000032  2026-12-16T11:35:35.168945Z  launch_token_issued                                                                          success  launch token issued for agent=rl-orch/rl-sdk-task scope=[...
evt-000033  2026-12-16T11:35:35.193869Z  agent_registered        spiffe://agentwrit.local/agent/rl-orch/rl-sdk-task/a4cd6f0e4e9dd4b7  success  Agent registered with scope [read:data:customer-7291] app...
evt-000034  2026-12-16T11:35:35.194197Z  token_issued            spiffe://agentwrit.local/agent/rl-orch/rl-sdk-task/a4cd6f0e4e9dd4b7  success  Token issued, jti=8e2a8496e719c4dd6d9dbbc958eb4b40, ttl=3...
evt-000035  2026-12-16T11:35:35.197897Z  launch_token_denied     app:app-rl-sdk-app-eabe4f                                            denied   launch token denied for agent=rl-orch/rl-sdk-greedy by=ap...
evt-000036  2026-12-16T11:35:35.198766Z  token_released          spiffe://agentwrit.local/agent/rl-orch/rl-sdk-task/a4cd6f0e4e9dd4b7  success  token released | jti=8e2a8496e719c4dd6d9dbbc958eb4b40
evt-000037  2026-12-16T11:35:35.399088Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000038  2026-12-16T11:35:35.585066Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000039  2026-12-16T11:35:35.770925Z  admin_auth                                                                                   success  admin authenticated as admin
evt-000040  2026-12-16T11:35:41.61052Z   admin_auth                                                                                   success  admin authenticated as admin
Showing 40 of 40 events (offset=0, limit=100)
[command exit status: 0]
```

### VPS: steps 2-4, narrow the limit, cancel the agent, remove the app
```
$ ./bin/awrit app update --id "$(jq -r .app_id "$RL_WORK/app.json")" --scopes "read:data:*"; ./bin/awrit app get "$(jq -r .app_id "$RL_WORK/app.json")"; ./bin/awrit revoke --level agent --target "$(jq -r .agent_id "$RL_WORK/agent.json")"; rl_call POST /v1/token/validate none "$(jq -nc --rawfile t "$RL_WORK/agent.token" '{token:($t|rtrimstr("\n"))}')"; ./bin/awrit app remove --id "$(jq -r .app_id "$RL_WORK/app.json")"; rl_app_login
APP_ID                  SCOPES       TOKEN_TTL  UPDATED_AT
app-rl-pipeline-690f6b  read:data:*  1800s      2026-12-16T11:35:46Z
FIELD      VALUE
APP_ID     app-rl-pipeline-690f6b
NAME       rl-pipeline
CLIENT_ID  rp-804e2c1e8ed9
STATUS     active
SCOPES     read:data:*
TOKEN_TTL  1800s
CREATED    2026-12-16T11:34:59Z
UPDATED    2026-12-16T11:35:46Z
REVOKED  LEVEL  TARGET                                                              COUNT
true     agent  spiffe://agentwrit.local/agent/rl-orch/rl-task-s4/383cf3535f817ada  1
POST /v1/token/validate -> HTTP 200
{
  "valid": false,
  "error": "token is invalid or expired"
}

APP_ID                  STATUS    DEREGISTERED_AT
app-rl-pipeline-690f6b  inactive  2026-12-16T11:35:46Z
App deregistered. The record is retained; credentials are revoked.
POST /v1/app/auth -> HTTP 401 (app token starts: ...)
[command exit status: 0]
```

## Verdict (VPS)

PASS — the audit table lists app registration (evt-000009), app sign-in (evt-000012), launch token issued (evt-000013), agent registered (evt-000014), the RL-S5 denials (evt-000016, evt-000017) and the RL-S7 refusals (evt-000025, evt-000026), with no client secret or token text. The limit now reads only `read:data:*`; the agent cancel reported `true`, count 1, and validation `valid: false`; removal reported `inactive`; the app's sign-in then got HTTP 401.

# RL-S11 — The Python SDK, an outside consumer, still creates agents through an app [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** A developer's application written in Python with the published `agentwrit` package (v0.3.0, from the public package index), which we do not own and cannot change. Its operator set it up with `awrit` first. This is the one deliberate exception to "the App uses curl": the point is to prove real third-party software still works.

**What:** The operator registers an app limited to "read data". The Python program signs in as the app, creates an agent for one customer's data, asks the broker whether the agent's token is genuine, tries to create an agent with the operator's cancel permission, then releases (gives back) the agent's token and asks again.

**Why:** It is the proof that nothing a real third party depends on broke. The package never used the removed operator address, and this is how we know. If it fails, every Python customer is down on upgrade.

**How to run:** Source the environment file. The operator registers `rl-sdk-app` with `read:data:*` and saves the credentials to a private file. Write the consumer program to a file outside the repo and run it with the SDK's own Python. Then the operator reads the audit trail with `awrit`.

**Expected:** The program prints: agent created inside the limit; `valid = True` after create; the beyond-the-limit request refused with an authorization error; `valid = False` after release. The audit trail shows the launch token issued to this app's agent and a `scope_ceiling_exceeded` denial (story wording, 11 Nov). If the SDK's calls differ from the story's program, the program is adjusted to what the SDK actually exposes and each change is recorded (the separate test-author is paused, so the tester makes and records the adjustment).

## Test Output — Container mode

### Container: step 1, operator registers the SDK app (secret not shown)
```
$ ./bin/awrit --json app register --name rl-sdk-app --scopes "read:data:*" > "$RL_WORK/sdk-app.json"; echo "register exit $?"; jq 'del(.client_secret)' "$RL_WORK/sdk-app.json"
register exit 0
{
  "app_id": "app-rl-sdk-app-a7816e",
  "name": "",
  "client_id": "rsa-3666a3609717",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

### Step 2: write the consumer program exactly as the story gives it, and show it
```
$ cat > "$RL_WORK/sdk_consumer.py" << 'PY'
import json, os
from agentwrit import AgentWritApp, validate
creds = json.load(open(os.environ["RL_APP_JSON"]))
broker = os.environ["BROKER_URL"]
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
agent = app.create_agent("rl-orch", "rl-sdk-task", ["read:data:customer-7291"])
print("agent created inside the limit: yes")
print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
try:
    app.create_agent("rl-orch", "rl-sdk-greedy", ["admin:revoke:*"])
    print("asking beyond the limit: ALLOWED (unexpected)")
except Exception as e:
    print("asking beyond the limit: refused with", type(e).__name__)
agent.release()
print("validate after release, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
PY
cat "$RL_WORK/sdk_consumer.py"
import json, os
from agentwrit import AgentWritApp, validate
creds = json.load(open(os.environ["RL_APP_JSON"]))
broker = os.environ["BROKER_URL"]
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
agent = app.create_agent("rl-orch", "rl-sdk-task", ["read:data:customer-7291"])
print("agent created inside the limit: yes")
print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
try:
    app.create_agent("rl-orch", "rl-sdk-greedy", ["admin:revoke:*"])
    print("asking beyond the limit: ALLOWED (unexpected)")
except Exception as e:
    print("asking beyond the limit: refused with", type(e).__name__)
agent.release()
print("validate after release, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
[command exit status: 0]
```

### Container: step 3, run the consumer with the SDK's own Python
```
$ env RL_APP_JSON="$RL_WORK/sdk-app.json" "$RL_WORK/venv/bin/python" "$RL_WORK/sdk_consumer.py"
agent created inside the limit: yes
validate after create, valid = True
asking beyond the limit: refused with AuthorizationError
validate after release, valid = False
[command exit status: 0]
```

### Container: step 4, operator reads the audit trail (plus where the refusal was recorded)
```
$ ./bin/awrit audit events --event-type launch_token_issued; ./bin/awrit audit events --event-type scope_ceiling_exceeded; ./bin/awrit --json audit events --event-type launch_token_denied | jq -c ".events[] | {id, agent_id, outcome, detail}"
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000013  2026-12-16T11:25:05.103085584Z  launch_token_issued            success  launch token issued for agent=rl-reader scope=[read:data:...
evt-000032  2026-12-16T11:26:51.826816008Z  launch_token_issued            success  launch token issued for agent=rl-orch/rl-sdk-task scope=[...
Showing 2 of 2 events (offset=0, limit=100)
ID          TIMESTAMP                       EVENT TYPE              AGENT ID                    OUTCOME  DETAIL
evt-000017  2026-12-16T11:25:16.352078131Z  scope_ceiling_exceeded  app:app-rl-pipeline-2247d0  denied   app=app-rl-pipeline-2247d0 requested=[read:data:* delete:...
Showing 1 of 1 events (offset=0, limit=100)
{"id":"evt-000016","agent_id":"app:app-rl-pipeline-2247d0","outcome":"denied","detail":"launch token denied for agent=rl-greedy by=app:app-rl-pipeline-2247d0 reason=reserved permission \"admin:revoke:*\""}
{"id":"evt-000035","agent_id":"app:app-rl-sdk-app-a7816e","outcome":"denied","detail":"launch token denied for agent=rl-orch/rl-sdk-greedy by=app:app-rl-sdk-app-a7816e reason=reserved permission \"admin:revoke:*\""}
[command exit status: 0]
```

## Verdict (container)

PASS, with the same recorded deviation as RL-S5. SDK `agentwrit` 0.3.0. The program ran **unchanged** from the story: before running it, the installed SDK was read and every name the program uses exists as written (`AgentWritApp(broker_url, client_id, client_secret)`, `create_agent(orch_id, task_id, requested_scope)`, module-level `validate(broker_url, token)` returning a result with `.valid`, `Agent.access_token`, `Agent.release()`), so no adjustment was needed. It printed: agent created inside the limit; `valid = True` after create; beyond the limit refused with `AuthorizationError`; `valid = False` after release. The audit trail shows the launch token issued for `rl-orch/rl-sdk-task` (evt-000032).
Deviation: the beyond-the-limit request (`admin:revoke:*`) is refused by the P0-6 reserved-permission rule before the app-limit check, so it is recorded as `launch_token_denied`, outcome `denied`, against `app:app-rl-sdk-app-a7816e`, reason `reserved permission "admin:revoke:*"` (evt-000035), not as the `scope_ceiling_exceeded` event the 11 Nov wording names. The refusal is recorded against this app as denied; the story's wording predates P0-6.

## Test Output — VPS mode

### VPS: steps 1, 3 and 4 (operator registers the SDK app; the same unchanged program from step 2 runs; operator reads the audit trail)
```
$ ./bin/awrit --json app register --name rl-sdk-app --scopes "read:data:*" > "$RL_WORK/sdk-app.json"; echo "register exit $?"; jq 'del(.client_secret)' "$RL_WORK/sdk-app.json"; env RL_APP_JSON="$RL_WORK/sdk-app.json" "$RL_WORK/venv/bin/python" "$RL_WORK/sdk_consumer.py"; ./bin/awrit audit events --event-type launch_token_issued; ./bin/awrit audit events --event-type scope_ceiling_exceeded; ./bin/awrit --json audit events --event-type launch_token_denied | jq -c ".events[] | {id, agent_id, outcome, detail}"
register exit 0
{
  "app_id": "app-rl-sdk-app-eabe4f",
  "name": "",
  "client_id": "rsa-4556af6bb999",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
agent created inside the limit: yes
validate after create, valid = True
asking beyond the limit: refused with AuthorizationError
validate after release, valid = False
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000013  2026-12-16T11:35:06.222936Z  launch_token_issued            success  launch token issued for agent=rl-reader scope=[read:data:...
evt-000032  2026-12-16T11:35:35.168945Z  launch_token_issued            success  launch token issued for agent=rl-orch/rl-sdk-task scope=[...
Showing 2 of 2 events (offset=0, limit=100)
ID          TIMESTAMP                    EVENT TYPE              AGENT ID                    OUTCOME  DETAIL
evt-000017  2026-12-16T11:35:12.986332Z  scope_ceiling_exceeded  app:app-rl-pipeline-690f6b  denied   app=app-rl-pipeline-690f6b requested=[read:data:* delete:...
Showing 1 of 1 events (offset=0, limit=100)
{"id":"evt-000016","agent_id":"app:app-rl-pipeline-690f6b","outcome":"denied","detail":"launch token denied for agent=rl-greedy by=app:app-rl-pipeline-690f6b reason=reserved permission \"admin:revoke:*\""}
{"id":"evt-000035","agent_id":"app:app-rl-sdk-app-eabe4f","outcome":"denied","detail":"launch token denied for agent=rl-orch/rl-sdk-greedy by=app:app-rl-sdk-app-eabe4f reason=reserved permission \"admin:revoke:*\""}
[command exit status: 0]
```

## Verdict (VPS)

PASS, with the same recorded deviation as in container mode. SDK 0.3.0, program unchanged. Output: agent created inside the limit; `valid = True`; beyond the limit refused with `AuthorizationError`; `valid = False` after release. Audit: launch token issued for `rl-orch/rl-sdk-task` (evt-000032). The beyond-the-limit refusal is recorded as `launch_token_denied`, `denied`, against `app:app-rl-sdk-app-eabe4f`, reason `reserved permission "admin:revoke:*"` (evt-000035), not as `scope_ceiling_exceeded` (P0-6 rule checked first).

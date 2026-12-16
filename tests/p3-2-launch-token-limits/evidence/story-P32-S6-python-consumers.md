# P32-S6 — Software outside the broker: the Python SDK still works; a plain Python app is refused the old way [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** Developers' applications written in Python, which we do not own and cannot change on upgrade day: (a) a program using the published `agentwrit` package (v0.3.0 from the public package index, recorded in P32-PC1); (b) a plain Python program using only the standard library, acting as an app written against the old docs. This is the deliberate exception to "the App uses curl", because the point is a real consumer outside the broker. The operator reads the audit trail with `awrit`.

**What:** (a) The SDK program signs in as the app, creates an agent, and asks the broker whether the agent's token is genuine. (b) The plain program signs in as the app and asks for a one-hour invitation and a reusable one, the way the old docs taught. Then the operator lists the invitations the broker actually issued.

**Why:** If the published SDK asks for a long or reusable invitation under the hood, every Python customer breaks on upgrade, and we must know before merge. If the plain program still gets an invitation, the fix does not hold for software we do not control.

**How to run:** Source the environment file. Write the two programs exactly as the story gives them to files outside the repo, run each with `uv` (the SDK one with the published package), then the operator runs `awrit audit events --event-type launch_token_issued`.

**Expected:** The SDK program prints "SDK agent created: yes" and `valid = True`. The plain program prints, for both lines, HTTP 400, the matching refusal ("ttl must be between 1 and 30 seconds" / "launch tokens are single use; single_use:false is not allowed") and `launch token returned: False`. The operator sees `launch_token_issued` events only for invitations that were accepted (S4, S5 and the SDK's), none for the refused ones. If the SDK fails with a 400 about `ttl` or `single_use`, the verdict is FAIL and the owner is told before merge.

## Test Output — container mode

### container: steps 1 and 2, the SDK program
```
$ cat > "$P32_WORK/sdk_consumer.py" << 'PY'
import json, os
from agentwrit import AgentWritApp, validate
creds = json.load(open(os.environ["P32_APP_JSON"]))
broker = os.environ["BROKER_URL"]
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
agent = app.create_agent("p32-orch", "p32-sdk-task", ["read:data:customer-7291"])
print("SDK agent created: yes")
print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
PY
[command exit status: 0]
$ cat "$P32_WORK/sdk_consumer.py"
import json, os
from agentwrit import AgentWritApp, validate
creds = json.load(open(os.environ["P32_APP_JSON"]))
broker = os.environ["BROKER_URL"]
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
agent = app.create_agent("p32-orch", "p32-sdk-task", ["read:data:customer-7291"])
print("SDK agent created: yes")
print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
[command exit status: 0]
$ env P32_APP_JSON="$P32_WORK/app.json" uv run --no-project --with agentwrit python "$P32_WORK/sdk_consumer.py"
SDK agent created: yes
validate after create, valid = True
[command exit status: 0]
```

### container: steps 3 and 4, the plain Python app
```
$ cat > "$P32_WORK/plain_app.py" << 'PY'
import json, os, urllib.request, urllib.error
broker = os.environ["BROKER_URL"]
creds = json.load(open(os.environ["P32_APP_JSON"]))
def post(path, body, token=None):
    req = urllib.request.Request(broker + path, data=json.dumps(body).encode(), method="POST",
                                 headers={"Content-Type": "application/json"})
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())
_, auth = post("/v1/app/auth", {"client_id": creds["client_id"], "client_secret": creds["client_secret"]})
tok = auth["access_token"]
for label, extra in [("one hour", {"ttl": 3600}), ("reusable", {"single_use": False})]:
    code, body = post("/v1/app/launch-tokens", dict({"agent_name": "p32-plain", "allowed_scope": ["read:data:*"]}, **extra), tok)
    print(label, "-> HTTP", code, "|", body.get("detail"), "| launch token returned:", "launch_token" in body)
PY
[command exit status: 0]
$ cat "$P32_WORK/plain_app.py"
import json, os, urllib.request, urllib.error
broker = os.environ["BROKER_URL"]
creds = json.load(open(os.environ["P32_APP_JSON"]))
def post(path, body, token=None):
    req = urllib.request.Request(broker + path, data=json.dumps(body).encode(), method="POST",
                                 headers={"Content-Type": "application/json"})
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())
_, auth = post("/v1/app/auth", {"client_id": creds["client_id"], "client_secret": creds["client_secret"]})
tok = auth["access_token"]
for label, extra in [("one hour", {"ttl": 3600}), ("reusable", {"single_use": False})]:
    code, body = post("/v1/app/launch-tokens", dict({"agent_name": "p32-plain", "allowed_scope": ["read:data:*"]}, **extra), tok)
    print(label, "-> HTTP", code, "|", body.get("detail"), "| launch token returned:", "launch_token" in body)
[command exit status: 0]
$ env P32_APP_JSON="$P32_WORK/app.json" uv run --no-project python "$P32_WORK/plain_app.py"
one hour -> HTTP 400 | ttl must be between 1 and 30 seconds | launch token returned: False
reusable -> HTTP 400 | launch tokens are single use; single_use:false is not allowed | launch token returned: False
[command exit status: 0]
```

### container: step 5, operator lists issued invitations
```
$ ./bin/awrit audit events --event-type launch_token_issued
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000015  2026-12-16T12:35:23.604328209Z  launch_token_issued            success  launch token issued for agent=p32-normal scope=[read:data...
evt-000018  2026-12-16T12:35:23.835223793Z  launch_token_issued            success  launch token issued for agent=p32-default scope=[read:dat...
evt-000020  2026-12-16T12:35:33.763171047Z  launch_token_issued            success  launch token issued for agent=p32-late scope=[read:data:*...
evt-000022  2026-12-16T12:36:01.646472255Z  launch_token_issued            success  launch token issued for agent=p32-orch/p32-sdk-task scope...
Showing 4 of 4 events (offset=0, limit=100)
[command exit status: 0]
```

### container verdict

PASS (Container) — (a) The published SDK (agentwrit 0.3.0) created an agent and the broker confirmed its token genuine: "SDK agent created: yes", "valid = True". Tester check of the installed package: its launch-token request (agentwrit/orchestrator.py, lines 90-95 of the installed 0.3.0 files) sends single_use: True and max_ttl, and no ttl, so it gets the 30 s default and is unaffected by the fix. (b) The plain app's one-hour request got HTTP 400 "ttl must be between 1 and 30 seconds" and its reusable request got HTTP 400 "launch tokens are single use; single_use:false is not allowed"; neither returned a launch token. The operator sees exactly four launch_token_issued events, all accepted invitations: p32-normal and p32-default (S4), p32-late (S5) and p32-orch/p32-sdk-task (the SDK). None for the 9 refused requests.

## Test Output — vps mode

### vps: steps 1 and 2, the SDK program
```
$ cat > "$P32_WORK/sdk_consumer.py" << 'PY'
import json, os
from agentwrit import AgentWritApp, validate
creds = json.load(open(os.environ["P32_APP_JSON"]))
broker = os.environ["BROKER_URL"]
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
agent = app.create_agent("p32-orch", "p32-sdk-task", ["read:data:customer-7291"])
print("SDK agent created: yes")
print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
PY
[command exit status: 0]
$ cat "$P32_WORK/sdk_consumer.py"
import json, os
from agentwrit import AgentWritApp, validate
creds = json.load(open(os.environ["P32_APP_JSON"]))
broker = os.environ["BROKER_URL"]
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
agent = app.create_agent("p32-orch", "p32-sdk-task", ["read:data:customer-7291"])
print("SDK agent created: yes")
print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
[command exit status: 0]
$ env P32_APP_JSON="$P32_WORK/app.json" uv run --no-project --with agentwrit python "$P32_WORK/sdk_consumer.py"
SDK agent created: yes
validate after create, valid = True
[command exit status: 0]
```

### vps: steps 3 and 4, the plain Python app
```
$ cat > "$P32_WORK/plain_app.py" << 'PY'
import json, os, urllib.request, urllib.error
broker = os.environ["BROKER_URL"]
creds = json.load(open(os.environ["P32_APP_JSON"]))
def post(path, body, token=None):
    req = urllib.request.Request(broker + path, data=json.dumps(body).encode(), method="POST",
                                 headers={"Content-Type": "application/json"})
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())
_, auth = post("/v1/app/auth", {"client_id": creds["client_id"], "client_secret": creds["client_secret"]})
tok = auth["access_token"]
for label, extra in [("one hour", {"ttl": 3600}), ("reusable", {"single_use": False})]:
    code, body = post("/v1/app/launch-tokens", dict({"agent_name": "p32-plain", "allowed_scope": ["read:data:*"]}, **extra), tok)
    print(label, "-> HTTP", code, "|", body.get("detail"), "| launch token returned:", "launch_token" in body)
PY
[command exit status: 0]
$ cat "$P32_WORK/plain_app.py"
import json, os, urllib.request, urllib.error
broker = os.environ["BROKER_URL"]
creds = json.load(open(os.environ["P32_APP_JSON"]))
def post(path, body, token=None):
    req = urllib.request.Request(broker + path, data=json.dumps(body).encode(), method="POST",
                                 headers={"Content-Type": "application/json"})
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())
_, auth = post("/v1/app/auth", {"client_id": creds["client_id"], "client_secret": creds["client_secret"]})
tok = auth["access_token"]
for label, extra in [("one hour", {"ttl": 3600}), ("reusable", {"single_use": False})]:
    code, body = post("/v1/app/launch-tokens", dict({"agent_name": "p32-plain", "allowed_scope": ["read:data:*"]}, **extra), tok)
    print(label, "-> HTTP", code, "|", body.get("detail"), "| launch token returned:", "launch_token" in body)
[command exit status: 0]
$ env P32_APP_JSON="$P32_WORK/app.json" uv run --no-project python "$P32_WORK/plain_app.py"
one hour -> HTTP 400 | ttl must be between 1 and 30 seconds | launch token returned: False
reusable -> HTTP 400 | launch tokens are single use; single_use:false is not allowed | launch token returned: False
[command exit status: 0]
```

### vps: step 5, operator lists issued invitations
```
$ ./bin/awrit audit events --event-type launch_token_issued
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000015  2026-12-16T12:37:48.84569Z   launch_token_issued            success  launch token issued for agent=p32-normal scope=[read:data...
evt-000018  2026-12-16T12:37:48.94921Z   launch_token_issued            success  launch token issued for agent=p32-default scope=[read:dat...
evt-000020  2026-12-16T12:37:52.729132Z  launch_token_issued            success  launch token issued for agent=p32-late scope=[read:data:*...
evt-000022  2026-12-16T12:38:04.628114Z  launch_token_issued            success  launch token issued for agent=p32-orch/p32-sdk-task scope...
Showing 4 of 4 events (offset=0, limit=100)
[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same on the bare binary: the SDK printed "SDK agent created: yes" and "valid = True"; the plain app's one-hour and reusable requests were each refused with HTTP 400 and the matching detail, no launch token returned; the operator sees exactly four launch_token_issued events (p32-normal, p32-default, p32-late, p32-orch/p32-sdk-task), none for refused requests.

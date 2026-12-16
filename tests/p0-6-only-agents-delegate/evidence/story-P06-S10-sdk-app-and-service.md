# P06-S10 — A Python app built on the SDK still creates agents that a separate service accepts [ACCEPTANCE]

**Who:** A developer whose app is built on the published AgentWrit Python package, and the owner of a separate Python service that checks AgentWrit tokens with the same package. Neither wrote the broker and neither can change it. This is the real outside consumer.

**What:** The app (inside its "read data" limit) creates two agents through the package. The first hands the second permission to read one report, with the package's `delegate()` call. The separate service is shown both tokens, asks the broker whether to trust them, and looks at the permissions each carries.

**Why:** This is the proof from outside the broker that normal multi-agent work still runs after the fix, and that no token handed to a customer's service carries operator or app power.

**How to run:** Source the environment file. The two programs are shown below. Run the app program, then the service program on each token. The programs never print a token.

**Expected:** The app prints two agent ids and `delegated: yes`. The service says `valid = True` for both tokens, scope `['read:data:*']` and `['read:data:report-7']`, and `reserved permission present: False` for both.

## Test Output

### Steps 1-2: the app program and the service program (in the work folder)
```
$ echo "--- sdk_app.py"; cat "$P6_WORK/sdk_app.py"; echo "--- sdk_service.py"; cat "$P6_WORK/sdk_service.py"
--- sdk_app.py
import json
import os

from agentwrit import AgentWritApp

work = os.environ["P6_WORK"]
creds = json.load(open(os.path.join(work, "apps", "p06.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
first = app.create_agent(orch_id="p06-orch", task_id="p06-s10a", requested_scope=["read:data:*"])
second = app.create_agent(orch_id="p06-orch", task_id="p06-s10b", requested_scope=["read:data:*"])
print("first agent:", first.agent_id)
print("second agent:", second.agent_id)
delegated = first.delegate(second.agent_id, ["read:data:report-7"])
open(os.path.join(work, "tokens", "s10agent.token"), "w").write(first.access_token)
open(os.path.join(work, "tokens", "s10deleg.token"), "w").write(delegated.access_token)
print("delegated: yes")
--- sdk_service.py
import os

from agentwrit import validate

token = open(os.environ["P6_TOKEN_FILE"]).read().strip()
result = validate(os.environ["BROKER_URL"], token)
scope = list(result.claims.scope) if result.claims else []
print("service decision: valid =", result.valid)
print("scope:", scope)
print("reserved permission present:", any(s.startswith("admin:") or s.startswith("app:") for s in scope))
[command exit status: 0]
```

### Container mode, steps 3-4: the app runs; the service checks both tokens
```
$ "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_app.py"; echo "--- service, first agent token:"; env P6_TOKEN_FILE="$P6_WORK/tokens/s10agent.token" "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_service.py"; echo "--- service, delegated token:"; env P6_TOKEN_FILE="$P6_WORK/tokens/s10deleg.token" "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_service.py"
first agent: spiffe://agentwrit.local/agent/p06-orch/p06-s10a/2b7aba5c1ce10232
second agent: spiffe://agentwrit.local/agent/p06-orch/p06-s10b/99bd7af56b7573a6
delegated: yes
--- service, first agent token:
service decision: valid = True
scope: ['read:data:*']
reserved permission present: False
--- service, delegated token:
service decision: valid = True
scope: ['read:data:report-7']
reserved permission present: False
[command exit status: 0]
```

## Verdict (container mode)

PASS — the app built on agentwrit 0.3.0 created two agents and the first delegated read:data:report-7 to the second with Agent.delegate(). The separate service, using the same package, was told valid = True for both tokens, scopes ['read:data:*'] and ['read:data:report-7'], and found no admin: or app: permission in either.

### Bare-binary mode, steps 3-4: the app runs; the service checks both tokens
```
$ "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_app.py"; echo "--- service, first agent token:"; env P6_TOKEN_FILE="$P6_WORK/tokens/s10agent.token" "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_service.py"; echo "--- service, delegated token:"; env P6_TOKEN_FILE="$P6_WORK/tokens/s10deleg.token" "$P6_WORK/venv/bin/python" "$P6_WORK/sdk_service.py"
first agent: spiffe://agentwrit.local/agent/p06-orch/p06-s10a/5c61ba04dac5b417
second agent: spiffe://agentwrit.local/agent/p06-orch/p06-s10b/c0bb3004f69de8be
delegated: yes
--- service, first agent token:
service decision: valid = True
scope: ['read:data:*']
reserved permission present: False
--- service, delegated token:
service decision: valid = True
scope: ['read:data:report-7']
reserved permission present: False
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — same as container mode: the SDK app created two agents and delegated read:data:report-7; the separate SDK service accepted both tokens (valid = True), scopes ['read:data:*'] and ['read:data:report-7'], no admin: or app: permission in either.

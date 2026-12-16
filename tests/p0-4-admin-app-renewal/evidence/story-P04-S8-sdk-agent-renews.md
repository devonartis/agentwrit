# P04-S8 — A Python agent built on the published SDK still renews, and a separate service accepts the new token [ACCEPTANCE]

**Who:** A developer whose AI agent is built on the published AgentWrit Python package, and the owner of a separate Python service that checks AgentWrit tokens with the same package. Neither wrote the broker and neither can change it. This is the real outside consumer.

**What:** The agent program is created through the package, works for a while, and renews its token with the package's `renew()` call, exactly as the package's documentation says. It hands the new token to the separate service, which asks the broker whether to trust it. The service is also shown the old, replaced token.

**Why:** Agents are the one legitimate user of renewal. If the fix also blocked agents, every long-running AI task built on our package would fail in the field the moment its token ran low, and our customers would find out from their outages.

**How to run:** Source the environment file. Write the agent program and the service program into the work folder (shown below). Run the agent program. Run the service program on the new token, then on the old token. The programs never print a token.

**Expected:** The agent prints `renewed: yes` and `token changed: True`. The service says `valid = True` for the new token and `valid = False` for the old one.

## Test Output

### Steps 1-2: the agent program and the service program (placed in the work folder)
```
$ cp <scratch>/sdk_agent.py <scratch>/sdk_service.py "$P4_WORK/"; echo "--- sdk_agent.py"; cat "$P4_WORK/sdk_agent.py"; echo "--- sdk_service.py"; cat "$P4_WORK/sdk_service.py"
--- sdk_agent.py
import json
import os

from agentwrit import AgentWritApp

work = os.environ["P4_WORK"]
creds = json.load(open(os.path.join(work, "apps", "p04.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
agent = app.create_agent(orch_id="p04-orch", task_id="p04-s8", requested_scope=["read:data:*"])
print("agent created:", agent.agent_id)
old = agent.access_token
open(os.path.join(work, "tokens", "s8old.token"), "w").write(old)
agent.renew()
open(os.path.join(work, "tokens", "s8new.token"), "w").write(agent.access_token)
print("renewed: yes")
print("token changed:", agent.access_token != old)
print("new token lifetime:", agent.expires_in, "seconds")
--- sdk_service.py
import os

from agentwrit import validate

token = open(os.environ["P4_TOKEN_FILE"]).read().strip()
result = validate(os.environ["BROKER_URL"], token)
print("service decision: valid =", getattr(result, "valid", "?"))
[command exit status: 0]
```

### Bare-binary mode, steps 3-4: the agent renews; the service checks new and old token
```
$ "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_agent.py"; echo "--- service, new token:"; env P4_TOKEN_FILE="$P4_WORK/tokens/s8new.token" "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_service.py"; echo "--- service, old token:"; env P4_TOKEN_FILE="$P4_WORK/tokens/s8old.token" "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_service.py"
agent created: spiffe://agentwrit.local/agent/p04-orch/p04-s8/3f0ce3ebc91ddac7
renewed: yes
token changed: True
new token lifetime: 300 seconds
--- service, new token:
service decision: valid = True
--- service, old token:
service decision: valid = False
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — an agent created through the published agentwrit 0.3.0 package (agent id spiffe://agentwrit.local/agent/p04-orch/p04-s8/...) renewed with Agent.renew(): renewed yes, token changed True, lifetime 300 seconds as before. The separate service using the same package was told valid = True for the new token and valid = False for the old, replaced one. Agents are not affected by the fix.

### Container mode, steps 3-4: the agent renews; the service checks new and old token (same programs as above)
```
$ "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_agent.py"; echo "--- service, new token:"; env P4_TOKEN_FILE="$P4_WORK/tokens/s8new.token" "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_service.py"; echo "--- service, old token:"; env P4_TOKEN_FILE="$P4_WORK/tokens/s8old.token" "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_service.py"
agent created: spiffe://agentwrit.local/agent/p04-orch/p04-s8/e775ee9b58907c76
renewed: yes
token changed: True
new token lifetime: 300 seconds
--- service, new token:
service decision: valid = True
--- service, old token:
service decision: valid = False
[command exit status: 0]
```

## Verdict (container mode)

PASS — against the container broker, the SDK agent renewed (renewed yes, token changed True, 300 seconds) and the separate SDK service accepted the new token (valid = True) and rejected the old one (valid = False).

# P07-S10 — A service refuses a delegated token once the source has expired [ACCEPTANCE]

**Who:** A developer whose agent is built on the published AgentWrit Python package, and the owner of a separate Python service that checks AgentWrit tokens with the same package. Neither wrote the broker. This is the real outside consumer.

**What:** A Python agent with a 60-second token hands access to a second agent and asks for a day, using the package's `delegate()` call. The separate service checks the handed-on token right away, then again after 65 seconds.

**Why:** A customer's service trusts the lifetimes it is shown. If handed-on access outlived its source, the service would keep letting it in long after the agent that made it was gone.

**How to run:** Source the environment file. The two programs are shown below. Run the agent program, then the service program now and again after 65 seconds. The programs never print a token.

**Expected:** The handed-on token's `expires_in` is 60 or less (not 86,400). The service says `valid = True` at first and `valid = False` after 65 seconds.

## Test Output

### The two programs (agent, then service)
```
$ cat "$P7_WORK/sdk_agent.py"; echo "# ---- service program ----"; cat "$P7_WORK/sdk_service.py"
import json
import os

from agentwrit import AgentWritApp

work = os.environ["P7_WORK"]
creds = json.load(open(os.path.join(work, "apps", "p07.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
first = app.create_agent(orch_id="p07-orch", task_id="p07-s10a", requested_scope=["read:data:*"], max_ttl=60)
second = app.create_agent(orch_id="p07-orch", task_id="p07-s10b", requested_scope=["read:data:*"], max_ttl=300)
print("first agent lifetime:", first.expires_in, "seconds")
delegated = first.delegate(second.agent_id, ["read:data:*"], ttl=86400)
open(os.path.join(work, "tokens", "s10.token"), "w").write(delegated.access_token)
print("asked for: 86400 seconds; delegated token expires_in:", delegated.expires_in, "seconds")
print("delegated: yes")
# ---- service program ----
import os

from agentwrit import validate

token = open(os.environ["P7_TOKEN_FILE"]).read().strip()
result = validate(os.environ["BROKER_URL"], token)
print("service decision: valid =", result.valid)
[command exit status: 0]
```

### Container: SDK agent delegates asking for a day; service checks now and after 65 s
```
$ "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_agent.py"; echo "--- service, right away:"; P7_TOKEN_FILE="$P7_WORK/tokens/s10.token" "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_service.py"; sleep 65; echo "--- service, 65 seconds later:"; P7_TOKEN_FILE="$P7_WORK/tokens/s10.token" "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_service.py"
first agent lifetime: 60 seconds
asked for: 86400 seconds; delegated token expires_in: 60 seconds
delegated: yes
--- service, right away:
service decision: valid = True
--- service, 65 seconds later:
service decision: valid = False
[command exit status: 0]
```

## Verdict (container)

PASS — through the published Python package, a 60-second agent asked to hand on a day and got 60 seconds; the separate service accepted the handed-on token at once (valid = True) and refused it 65 seconds later (valid = False), when its source had ended.

### Bare binary: SDK agent delegates asking for a day; service checks now and after 65 s
```
$ "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_agent.py"; echo "--- service, right away:"; P7_TOKEN_FILE="$P7_WORK/tokens/s10.token" "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_service.py"; sleep 65; echo "--- service, 65 seconds later:"; P7_TOKEN_FILE="$P7_WORK/tokens/s10.token" "$P7_WORK/venv/bin/python" -I "$P7_WORK/sdk_service.py"
first agent lifetime: 60 seconds
asked for: 86400 seconds; delegated token expires_in: 60 seconds
delegated: yes
--- service, right away:
service decision: valid = True
--- service, 65 seconds later:
service decision: valid = False
[command exit status: 0]
```

## Verdict (bare binary)

PASS — through the published Python package, asked for a day, the handed-on token got 60 seconds; the separate service accepted it at once and refused it 65 seconds later.

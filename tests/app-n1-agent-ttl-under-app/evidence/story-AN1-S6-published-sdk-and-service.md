# AN1-S6 — Software outside the broker: the published Python SDK, and a separate service that checks its tokens [ACCEPTANCE]

Who: A developer whose agents are built on the published "agentwrit" 0.3.0 package, and the owner of a separate service that trusts AgentWrit tokens. Neither wrote the broker, and the package cannot be changed on upgrade day.

What: (a) With the 60-second app, the package creates an agent using its built-in lifetime (it always asks for 300 seconds). (b) Same app, asking for 60 seconds. (c) With the two-hour app "an1-long", built-in lifetime. The separate service then checks the tokens from (b) and (c).

Why: (a) shows what an existing user with a short-lived app sees after the upgrade: a clear refusal, not a silently longer token. If (b) or (c) fail, the published package is broken for everyone. If the service rejects the tokens, agents cannot work.

How to run: Source the environment file, write the two small programs below to a folder outside the repository, and run them.

Expected: (a) refused with the message "max_ttl must be between 1 and 60 seconds (the app's token_ttl)". (b) created, 60 seconds. (c) created, 300 seconds. The service reports both tokens valid.

## Container mode

```
$ cat > "$AN1_WORK/py/sdk_agent.py" << 'PY'
import json, os, sys
from agentwrit import AgentWritApp
broker = os.environ["BROKER_URL"]
app_name, label, ask = sys.argv[1], sys.argv[2], sys.argv[3]
creds = json.load(open(os.path.join(os.environ["AN1_WORK"], "apps", app_name + ".json")))
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
kwargs = {} if ask == "default" else {"max_ttl": int(ask)}
try:
    agent = app.create_agent("an1-orch", "an1-sdk-" + label, ["read:data:*"], **kwargs)
except Exception as e:
    print(label, "| create_agent refused:", type(e).__name__, "|", str(e)[:300])
    sys.exit(0)
open(os.path.join(os.environ["AN1_WORK"], "tokens", "sdk-" + label + ".token"), "w").write(agent.access_token)
print(label, "| SDK agent created: yes | expires_in =", agent.expires_in)
PY
```

```
$ cat > "$AN1_WORK/py/service.py" << 'PY'
import os, sys
from agentwrit import validate
broker = os.environ["BROKER_URL"]
for label in sys.argv[1:]:
    tok = open(os.path.join(os.environ["AN1_WORK"], "tokens", "sdk-" + label + ".token")).read().strip()
    r = validate(broker, tok)
    print(label, "| service check: valid =", getattr(r, "valid", "?"))
PY
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-short s6a default
s6a | create_agent refused: ProblemResponseError | Bad Request: max_ttl must be between 1 and 60 seconds (the app's token_ttl)
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-short s6b 60
s6b | SDK agent created: yes | expires_in = 60
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-long s6c default
s6c | SDK agent created: yes | expires_in = 300
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/service.py" s6b s6c
s6b | service check: valid = True
s6c | service check: valid = True
```

### Verdict

PASS - The unchanged published SDK 0.3.0 was refused for the 60-second app with the broker's message (ProblemResponseError, a clear refusal, not a longer token), created agents of 60 and 300 seconds in the other two cases, and the separate service accepted both tokens.

## Bare binary (VPS) mode

```
$ cat > "$AN1_WORK/py/sdk_agent.py" << 'PY'
import json, os, sys
from agentwrit import AgentWritApp
broker = os.environ["BROKER_URL"]
app_name, label, ask = sys.argv[1], sys.argv[2], sys.argv[3]
creds = json.load(open(os.path.join(os.environ["AN1_WORK"], "apps", app_name + ".json")))
app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
kwargs = {} if ask == "default" else {"max_ttl": int(ask)}
try:
    agent = app.create_agent("an1-orch", "an1-sdk-" + label, ["read:data:*"], **kwargs)
except Exception as e:
    print(label, "| create_agent refused:", type(e).__name__, "|", str(e)[:300])
    sys.exit(0)
open(os.path.join(os.environ["AN1_WORK"], "tokens", "sdk-" + label + ".token"), "w").write(agent.access_token)
print(label, "| SDK agent created: yes | expires_in =", agent.expires_in)
PY
```

```
$ cat > "$AN1_WORK/py/service.py" << 'PY'
import os, sys
from agentwrit import validate
broker = os.environ["BROKER_URL"]
for label in sys.argv[1:]:
    tok = open(os.path.join(os.environ["AN1_WORK"], "tokens", "sdk-" + label + ".token")).read().strip()
    r = validate(broker, tok)
    print(label, "| service check: valid =", getattr(r, "valid", "?"))
PY
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-short s6a default
s6a | create_agent refused: ProblemResponseError | Bad Request: max_ttl must be between 1 and 60 seconds (the app's token_ttl)
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-short s6b 60
s6b | SDK agent created: yes | expires_in = 60
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-long s6c default
s6c | SDK agent created: yes | expires_in = 300
```

```
$ uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/service.py" s6b s6c
s6b | service check: valid = True
s6c | service check: valid = True
```

### Verdict

PASS - Bare broker: SDK refused for (a) with the broker's message, created 60 s (b) and 300 s (c), service reports both valid.

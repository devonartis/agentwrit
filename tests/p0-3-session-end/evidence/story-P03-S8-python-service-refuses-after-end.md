# P03-S8 — A Python service refuses a Python agent after its session end [ACCEPTANCE] (AC-12) — real outside consumer

**Mode:** both (Container section first, VPS section second)

**Who:** Software outside our control, built on our published Python package `agentwrit` 0.3.0 from the public package index: (a) an agent program that joins and renews through the package, and (b) a separate service program that checks tokens with the same package before trusting them. Neither wrote the broker or can change it. (This is the deliberate exception to "Developer uses curl": the point is a real consumer outside the broker.)

**What:** The agent joins through the package and renews on time, every 20 seconds, with the package's `renew()`, until the broker refuses. It keeps every token it received. The service then checks all of them twice: before the session end and after it.

**Why:** The promise "access ends in minutes" is made to the service owner. If any token the agent ever received still passes the service's check after the session end, the promise is broken where it matters. We also learn what the published package does when the broker refuses a renewal, before customers do.

**How to run:** Source the environment file. The two short Python programs from the story are written to the work folder and shown below in full. Run the agent program with `uv run --no-project --with agentwrit==0.3.0 python ...`, then the service program once right away and once with `WAIT_UNTIL=125` (it waits until 125 s after the agent joined).

**Expected:** The agent joins with session end reg+120 s and a session id. Renewals succeed until one ends exactly at reg+120 s; the next `renew()` is refused and the package reports it (we record the exception name and message). "STILL RENEWING" must not appear. Before the end: the latest token is valid, earlier ones are not (each was replaced by its renewal). After reg+125 s: every token is invalid.

## Test Output — Container mode

### container: published SDK as the agent and as the checking service
```
$ cp "$SP/py/sdk_agent.py" "$SP/py/sdk_service.py" "$P03_WORK/py/"
[command exit status: 0]
$ cat "$P03_WORK/py/sdk_agent.py"
import base64, json, os, time
from agentwrit import AgentWritApp
work = os.environ["P03_WORK"]
creds = json.load(open(os.path.join(work, "app.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
def claims(tok):
    p = tok.split(".")[1]
    return json.loads(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)))
reg = claims(agent.access_token)["iat"]
open(os.path.join(work, "py", "reg"), "w").write(str(reg))
toks = [agent.access_token]
c = claims(agent.access_token)
print(f"registered: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c.get('session_exp', reg)-reg}s sid set: {bool(c.get('sid'))}")
while True:
    time.sleep(20)
    try:
        agent.renew()
    except Exception as e:
        print(f"reg+{int(time.time())-reg}s renew refused by the SDK: {type(e).__name__}: {e}")
        break
    toks.append(agent.access_token)
    c = claims(agent.access_token)
    print(f"reg+{int(time.time())-reg}s renewed: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c['session_exp']-reg}s")
    if time.time() - reg > 180:
        print("STILL RENEWING after reg+180s: no session end")
        break
for i, t in enumerate(toks):
    open(os.path.join(work, "py", f"tok{i:02d}"), "w").write(t)
print(f"tokens kept: {len(toks)}")
[command exit status: 0]
$ cat "$P03_WORK/py/sdk_service.py"
import glob, os, time
from agentwrit import validate
work = os.environ["P03_WORK"]
reg = int(open(os.path.join(work, "py", "reg")).read())
until = int(os.environ.get("WAIT_UNTIL", "0"))
if until and reg + until > time.time():
    time.sleep(reg + until - time.time())
for f in sorted(glob.glob(os.path.join(work, "py", "tok*"))):
    r = validate(os.environ["BROKER_URL"], open(f).read().strip())
    print(f"reg+{int(time.time())-reg}s service check {os.path.basename(f)}: valid = {getattr(r, 'valid', '?')}")
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent.py"
registered: expires_in=120 exp=reg+120s session_exp=reg+120s sid set: True
reg+20s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 1
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+20s service check tok00: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
[command exit status: 0]
```

### container: supplemental (tester extra): same programs, agent asks max_ttl=60 so SDK renewals succeed first
```
$ cp "$SP/py/sdk_agent_ttl60.py" "$P03_WORK/py/"
[command exit status: 0]
$ diff "$P03_WORK/py/sdk_agent.py" "$P03_WORK/py/sdk_agent_ttl60.py"
6c6
< agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
---
> agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"], max_ttl=60)
[command exit status: 1]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent_ttl60.py"
registered: expires_in=60 exp=reg+60s session_exp=reg+120s sid set: True
reg+20s renewed: expires_in=60 exp=reg+80s session_exp=reg+120s
reg+40s renewed: expires_in=60 exp=reg+100s session_exp=reg+120s
reg+60s renewed: expires_in=60 exp=reg+120s session_exp=reg+120s
reg+80s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 4
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+81s service check tok00: valid = False
reg+81s service check tok01: valid = False
reg+81s service check tok02: valid = False
reg+81s service check tok03: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
reg+125s service check tok01: valid = False
reg+125s service check tok02: valid = False
reg+125s service check tok03: valid = False
[command exit status: 0]
```

### container verdict

PASS (Container) — Story run, as written: the published package's `create_agent` asks for a 300 s token by default (seen in the package: `max_ttl: int = 300`), so the broker cut the first token to the session: `expires_in=120`, end reg+120 s, session id set. The very first `renew()` at reg+20 s therefore had no time to add and was refused; the package raised **`AuthorizationError: Forbidden: session limit reached; register again`** (it passes the broker's 403 title and detail through; it does not retry). "STILL RENEWING" did not appear. The service accepted the token at reg+20 s and refused it at reg+125 s.

Supplemental run (tester extra, same programs, only `max_ttl=60` added to the agent's call, diff shown): three SDK renewals succeeded (tokens ending reg+80, +100, +120 s), the fourth at reg+80 s was refused with the same `AuthorizationError`. Before the end the service accepted only the latest token (the three earlier ones were replaced by renewal); at reg+125 s it refused all four. Together: no token the Python agent ever received passes the outside service's check after the session end.


## Test Output — VPS mode

### vps: published SDK as the agent and as the checking service
```
$ cp "$SP/py/sdk_agent.py" "$SP/py/sdk_service.py" "$P03_WORK/py/"
[command exit status: 0]
$ cmp "$P03_WORK/py/sdk_agent.py" "$SP/py/sdk_agent.py" && echo "agent program identical to the one shown in the Container section"
agent program identical to the one shown in the Container section
[command exit status: 0]
$ cat "$P03_WORK/py/sdk_service.py"
import glob, os, time
from agentwrit import validate
work = os.environ["P03_WORK"]
reg = int(open(os.path.join(work, "py", "reg")).read())
until = int(os.environ.get("WAIT_UNTIL", "0"))
if until and reg + until > time.time():
    time.sleep(reg + until - time.time())
for f in sorted(glob.glob(os.path.join(work, "py", "tok*"))):
    r = validate(os.environ["BROKER_URL"], open(f).read().strip())
    print(f"reg+{int(time.time())-reg}s service check {os.path.basename(f)}: valid = {getattr(r, 'valid', '?')}")
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent.py"
registered: expires_in=120 exp=reg+120s session_exp=reg+120s sid set: True
reg+20s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 1
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+20s service check tok00: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
[command exit status: 0]
```

### vps: supplemental (tester extra): same programs, agent asks max_ttl=60 so SDK renewals succeed first
```
$ cp "$SP/py/sdk_agent_ttl60.py" "$P03_WORK/py/"
[command exit status: 0]
$ diff "$P03_WORK/py/sdk_agent.py" "$P03_WORK/py/sdk_agent_ttl60.py"
6c6
< agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
---
> agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"], max_ttl=60)
[command exit status: 1]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent_ttl60.py"
registered: expires_in=60 exp=reg+60s session_exp=reg+120s sid set: True
reg+20s renewed: expires_in=60 exp=reg+80s session_exp=reg+120s
reg+40s renewed: expires_in=60 exp=reg+100s session_exp=reg+120s
reg+60s renewed: expires_in=60 exp=reg+120s session_exp=reg+120s
reg+80s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 4
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+80s service check tok00: valid = False
reg+80s service check tok01: valid = False
reg+80s service check tok02: valid = False
reg+80s service check tok03: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
reg+125s service check tok01: valid = False
reg+125s service check tok02: valid = False
reg+125s service check tok03: valid = False
[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same as Container. Story run: the package's default 300 s request was cut to the session (`expires_in=120`, end reg+120 s, session id set); the first `renew()` at reg+20 s raised `AuthorizationError: Forbidden: session limit reached; register again`; no "STILL RENEWING"; the service accepted the token at reg+20 s and refused it at reg+125 s. Supplemental run (`max_ttl=60`): three SDK renewals succeeded (ends reg+80, +100, +120 s), the fourth was refused with the same `AuthorizationError`; before the end only the latest token passed the service check, after reg+125 s none did.


## Re-run on 87d2735 — vps mode

### vps (87d2735): published SDK as the agent and as the checking service (programs written as in story steps 1-2)
```
$ cat > "$P03_WORK/py/sdk_agent.py" << 'PY'
import base64, json, os, time
from agentwrit import AgentWritApp
work = os.environ["P03_WORK"]
creds = json.load(open(os.path.join(work, "app.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
def claims(tok):
    p = tok.split(".")[1]
    return json.loads(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)))
reg = claims(agent.access_token)["iat"]
open(os.path.join(work, "py", "reg"), "w").write(str(reg))
toks = [agent.access_token]
c = claims(agent.access_token)
print(f"registered: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c.get('session_exp', reg)-reg}s sid set: {bool(c.get('sid'))}")
while True:
    time.sleep(20)
    try:
        agent.renew()
    except Exception as e:
        print(f"reg+{int(time.time())-reg}s renew refused by the SDK: {type(e).__name__}: {e}")
        break
    toks.append(agent.access_token)
    c = claims(agent.access_token)
    print(f"reg+{int(time.time())-reg}s renewed: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c['session_exp']-reg}s")
    if time.time() - reg > 180:
        print("STILL RENEWING after reg+180s: no session end")
        break
for i, t in enumerate(toks):
    open(os.path.join(work, "py", f"tok{i:02d}"), "w").write(t)
print(f"tokens kept: {len(toks)}")
PY
[command exit status: 0]
$ cat > "$P03_WORK/py/sdk_service.py" << 'PY'
import glob, os, time
from agentwrit import validate
work = os.environ["P03_WORK"]
reg = int(open(os.path.join(work, "py", "reg")).read())
until = int(os.environ.get("WAIT_UNTIL", "0"))
if until and reg + until > time.time():
    time.sleep(reg + until - time.time())
for f in sorted(glob.glob(os.path.join(work, "py", "tok*"))):
    r = validate(os.environ["BROKER_URL"], open(f).read().strip())
    print(f"reg+{int(time.time())-reg}s service check {os.path.basename(f)}: valid = {getattr(r, 'valid', '?')}")
PY
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent.py"
registered: expires_in=120 exp=reg+120s session_exp=reg+120s sid set: True
reg+20s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 1
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+21s service check tok00: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
[command exit status: 0]
```

### vps (87d2735): supplemental (tester extra): same programs, agent asks max_ttl=60 so SDK renewals succeed first
```
$ sed 's/requested_scope=\["read:data:\*"\])/requested_scope=["read:data:*"], max_ttl=60)/' "$P03_WORK/py/sdk_agent.py" > "$P03_WORK/py/sdk_agent_ttl60.py"
[command exit status: 0]
$ diff "$P03_WORK/py/sdk_agent.py" "$P03_WORK/py/sdk_agent_ttl60.py"
6c6
< agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
---
> agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"], max_ttl=60)
[command exit status: 1]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent_ttl60.py"
registered: expires_in=60 exp=reg+60s session_exp=reg+120s sid set: True
reg+20s renewed: expires_in=60 exp=reg+80s session_exp=reg+120s
reg+40s renewed: expires_in=60 exp=reg+100s session_exp=reg+120s
reg+60s renewed: expires_in=60 exp=reg+120s session_exp=reg+120s
reg+80s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 4
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+80s service check tok00: valid = False
reg+80s service check tok01: valid = False
reg+80s service check tok02: valid = False
reg+80s service check tok03: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
reg+125s service check tok01: valid = False
reg+125s service check tok02: valid = False
reg+125s service check tok03: valid = False
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — Story as written: the package's default request was cut to the session (`expires_in` 120, end reg+120 s, session id set); the first `renew()` at reg+20 s raised `AuthorizationError: Forbidden: session limit reached; register again`; no "STILL RENEWING"; the service accepted the token at reg+21 s and refused it at reg+125 s. Supplemental (`max_ttl=60`): three SDK renewals succeeded (ends reg+80, +100, +120 s), the fourth was refused; only the latest token passed before the end, none after reg+125 s.

## Re-run on 87d2735 — container mode

### container (87d2735): published SDK as the agent and as the checking service (programs written as in story steps 1-2)
```
$ cat > "$P03_WORK/py/sdk_agent.py" << 'PY'
import base64, json, os, time
from agentwrit import AgentWritApp
work = os.environ["P03_WORK"]
creds = json.load(open(os.path.join(work, "app.json")))
app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
def claims(tok):
    p = tok.split(".")[1]
    return json.loads(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)))
reg = claims(agent.access_token)["iat"]
open(os.path.join(work, "py", "reg"), "w").write(str(reg))
toks = [agent.access_token]
c = claims(agent.access_token)
print(f"registered: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c.get('session_exp', reg)-reg}s sid set: {bool(c.get('sid'))}")
while True:
    time.sleep(20)
    try:
        agent.renew()
    except Exception as e:
        print(f"reg+{int(time.time())-reg}s renew refused by the SDK: {type(e).__name__}: {e}")
        break
    toks.append(agent.access_token)
    c = claims(agent.access_token)
    print(f"reg+{int(time.time())-reg}s renewed: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c['session_exp']-reg}s")
    if time.time() - reg > 180:
        print("STILL RENEWING after reg+180s: no session end")
        break
for i, t in enumerate(toks):
    open(os.path.join(work, "py", f"tok{i:02d}"), "w").write(t)
print(f"tokens kept: {len(toks)}")
PY
[command exit status: 0]
$ cat > "$P03_WORK/py/sdk_service.py" << 'PY'
import glob, os, time
from agentwrit import validate
work = os.environ["P03_WORK"]
reg = int(open(os.path.join(work, "py", "reg")).read())
until = int(os.environ.get("WAIT_UNTIL", "0"))
if until and reg + until > time.time():
    time.sleep(reg + until - time.time())
for f in sorted(glob.glob(os.path.join(work, "py", "tok*"))):
    r = validate(os.environ["BROKER_URL"], open(f).read().strip())
    print(f"reg+{int(time.time())-reg}s service check {os.path.basename(f)}: valid = {getattr(r, 'valid', '?')}")
PY
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent.py"
registered: expires_in=120 exp=reg+120s session_exp=reg+120s sid set: True
reg+20s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 1
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+20s service check tok00: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
[command exit status: 0]
```

### container (87d2735): supplemental (tester extra): same programs, agent asks max_ttl=60 so SDK renewals succeed first
```
$ sed 's/requested_scope=\["read:data:\*"\])/requested_scope=["read:data:*"], max_ttl=60)/' "$P03_WORK/py/sdk_agent.py" > "$P03_WORK/py/sdk_agent_ttl60.py"
[command exit status: 0]
$ diff "$P03_WORK/py/sdk_agent.py" "$P03_WORK/py/sdk_agent_ttl60.py"
6c6
< agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
---
> agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"], max_ttl=60)
[command exit status: 1]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent_ttl60.py"
registered: expires_in=60 exp=reg+60s session_exp=reg+120s sid set: True
reg+21s renewed: expires_in=60 exp=reg+81s session_exp=reg+120s
reg+41s renewed: expires_in=60 exp=reg+101s session_exp=reg+120s
reg+61s renewed: expires_in=59 exp=reg+120s session_exp=reg+120s
reg+81s renew refused by the SDK: AuthorizationError: Forbidden: session limit reached; register again
tokens kept: 4
[command exit status: 0]
$ uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+81s service check tok00: valid = False
reg+81s service check tok01: valid = False
reg+81s service check tok02: valid = False
reg+81s service check tok03: valid = True
[command exit status: 0]
$ env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"
reg+125s service check tok00: valid = False
reg+125s service check tok01: valid = False
reg+125s service check tok02: valid = False
reg+125s service check tok03: valid = False
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — Story as written: the package's default request was cut to the session (`expires_in` 120, end reg+120 s, session id set); the first `renew()` at reg+20 s raised `AuthorizationError: Forbidden: session limit reached; register again`; no "STILL RENEWING"; the service accepted the token at reg+20 s and refused it at reg+125 s. Supplemental (`max_ttl=60`): three SDK renewals succeeded (ends reg+81, +101, +120 s), the fourth was refused; only the latest token passed before the end, none after reg+125 s.

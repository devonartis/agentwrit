"""Row 7 live test: a removed app is cut off.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/removed-app/live.py container|binary

Starts its own broker, writes evidence/<mode>.md and stops what it started.
No token, key or secret is written to the evidence.
"""
import json
import os
import secrets
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT = 18085
BROKER = f"http://127.0.0.1:{PORT}"
LOCAL = f"http://127.0.0.1:{8080 if MODE == 'container' else PORT}"  # the port the broker listens on
WORK = Path(tempfile.mkdtemp(prefix="removed-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own tasks
OLD, NEW, BY = f"victim-used-{RUN}", f"victim-unused-{RUN}", f"bystander-{RUN}"
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": ""}
OUT, RESULTS, PROC = [], [], None


def say(line=""):
    OUT.append(line)
    print(line)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |")


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


def call(path, body=None, headers=None, method="POST", url=None):
    req = urllib.request.Request(url or BROKER + path, method=method,
                                 data=None if body is None else json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json", **(headers or {})})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            status, raw = r.status, r.read()
    except urllib.error.HTTPError as e:
        status, raw = e.code, e.read()
    try:
        return status, json.loads(raw)
    except ValueError:
        return status, {}


def launch(app, task):
    return call("/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300,
                "orch_id": "ops", "task_id": task}, {"Authorization": f"Bearer {app}"})


class Agent:
    def register(self, launch_token):
        self.key = WORK / f"{secrets.token_hex(4)}.key"  # edsign never overwrites a key
        _, ch = call("/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        status, reg = call("/v1/register", {"launch_token": launch_token, "nonce": ch["nonce"], **sig,
                                            "requested_scope": ["read:data:*"]})
        self.token = reg.get("access_token", "")
        return status

    def renew(self):
        f = WORK / "token"
        f.write_text(self.token)
        url = LOCAL + "/v1/token/renew"
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", "POST", url, str(f)],
                                        text=True).strip()
        status, body = call("/v1/token/renew", headers={"Authorization": f"DPoP {self.token}", "DPoP": proof})
        self.token = body.get("access_token", self.token)
        return status


def valid(token):
    return call("/v1/token/validate", {"token": token})[1].get("valid")


def restart():
    if MODE == "container":
        # restart, not recreate: the same database and signing key must survive
        subprocess.run(["docker", "compose", "-p", "row7removed", "restart", "broker"], env=ENV, check=True, capture_output=True)
        wait()
    else:
        stop()
        start()


def wait():
    for _ in range(60):
        try:
            if call("/v1/health", method="GET")[0] == 200:
                return
        except OSError:
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not come back")


def app(name):
    reg = json.loads(awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*"))
    status, auth = call("/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check(f"{name} is registered and signs in", 200, status)
    return reg, auth["access_token"]


def stories():
    table("R1: two apps", "Operator", "Nothing below means anything without it.")
    victim_reg, victim = app("victim")
    _, bystander = app("bystander")

    table("R2: before removal", "Victim app and its agent", "The token must really work, or refusing it proves nothing.")
    status, lt = launch(victim, OLD)
    check("victim creates a launch token", 201, status)
    agent = Agent()
    check("its agent registers", 200, agent.register(lt["launch_token"]))
    status, spare = launch(victim, NEW)
    check("victim creates a second launch token and leaves it unused", 201, status)
    check("broker calls victim's token valid", True, valid(victim))

    table("R3-R5: the operator removes the app", "Operator, then whoever holds the leaked token",
          "An app is usually removed because its secret leaked. The door must be shut.")
    out = json.loads(awrit("app", "remove", "--id", victim_reg["app_id"]))
    check("awrit reports the app removed", "inactive", out.get("status"))
    check("old app token creates a launch token", 401, launch(victim, OLD)[0])
    check("unused launch token registers an agent", 401, Agent().register(spare["launch_token"]))
    check("an outside service is told the old token is valid", False, valid(victim))

    table("R6: after a broker restart", "Whoever holds the leaked token", "A restart must not reopen the door.")
    restart()
    check("old app token creates a launch token", 401, launch(victim, OLD)[0])
    check("another app's token still works (control)", 201, launch(bystander, BY)[0])

    table("R7: everyone else", "Bystander app; victim's running agent", "Removing one app stops its own agents and must not break others.")
    status, lt = launch(bystander, BY)
    check("bystander registers an agent", "201 200", f"{status} {Agent().register(lt['launch_token'])}")
    # Reversed on 2026-12-23: this expected 200 until removal was decided to stop the app's agents too.
    check("victim's already registered agent is stopped too: renew", 401, agent.renew())

    table("R8: the record", "Operator", "The operator must be able to see the leaked invitation being tried.")
    denied = [e for e in events(NEW) if e.get("outcome") == "denied"]
    check("refused invitation is on the record, naming the app", 1,
          len([e for e in denied if victim_reg["app_id"] in e.get("detail", "")]))


def start():
    global PROC
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "row7removed", "up", "-d", "--build", "--force-recreate", "broker"],
                       env=ENV, check=True, capture_output=True)
    else:
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"),
               "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen(["./bin/broker"], env=env, stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    for _ in range(60):
        try:
            if call("/v1/health", method="GET")[0] == 200:
                return
        except OSError:
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not start")


def stop():
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "row7removed", "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def events(task):
    return json.loads(awrit("audit", "events", "--task-id", task)).get("events") or []


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# A removed app is cut off: live test, {MODE} mode\n")
    say("**What:** removing an app cancels its token and its unused invitations.  ")
    say("**Why:** an app is usually removed because its secret leaked.  ")
    say(f"**How to run:** `uv run --no-project tests/removed-app/live.py {MODE}`  ")
    say("**Expected:** every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start()
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("REMOVED_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

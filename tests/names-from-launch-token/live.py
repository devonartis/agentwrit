"""Row 6 live test: task names come from the launch token.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/names-from-launch-token/live.py container
    uv run --no-project tests/names-from-launch-token/live.py binary

Starts its own broker and a separate outside service, writes evidence/<mode>.md and
stops what it started. No token, key or secret is written to the evidence.
"""
import json
import os
import secrets
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT = 18085
BROKER = f"http://127.0.0.1:{PORT}"
LOCAL = f"http://127.0.0.1:{8080 if MODE == 'container' else PORT}"  # the port the broker listens on
SERVICE = "http://127.0.0.1:18086/reports"
WORK = Path(tempfile.mkdtemp(prefix="names-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own tasks
NEWS, MONTH, BACKUP = f"newsletter-{RUN}", f"month-end-{RUN}", f"backup-{RUN}"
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


class Service(BaseHTTPRequestHandler):
    """The outside consumer: it asks the broker who is calling and reports the task it was told."""

    def do_GET(self):
        token = self.headers.get("Authorization", "").split(" ", 1)[-1]
        _, v = call("/v1/token/validate", {"token": token, "proof": self.headers.get("DPoP", ""),
                                           "method": "GET", "url": SERVICE})
        claims = v.get("claims") or {}
        self.send_response(200 if v.get("valid") else 401)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps({"task": claims.get("task_id", ""), "orch": claims.get("orch_id", "")}).encode())

    def log_message(self, *args):
        pass


def launch(app, orch, task):
    body = {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300}
    if orch is not None:
        body["orch_id"] = orch
    if task is not None:
        body["task_id"] = task
    return call("/v1/app/launch-tokens", body, {"Authorization": f"Bearer {app}"})


class Agent:
    def register(self, launch_token, **claimed):
        self.key = WORK / f"{secrets.token_hex(4)}.key"  # edsign never overwrites a key
        _, ch = call("/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        status, reg = call("/v1/register", {"launch_token": launch_token, "nonce": ch["nonce"], **sig,
                                            "requested_scope": ["read:data:*"], **claimed})
        self.token, self.id = reg.get("access_token", ""), reg.get("agent_id", "")
        return status, reg

    def at_service(self):
        f = WORK / "token"
        f.write_text(self.token)
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", "GET", SERVICE, str(f)],
                                        text=True).strip()
        return call("", method="GET", url=SERVICE, headers={"Authorization": f"DPoP {self.token}", "DPoP": proof})


def start():
    global PROC
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "row6names", "up", "-d", "--build", "--force-recreate", "broker"],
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
        subprocess.run(["docker", "compose", "-p", "row6names", "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def events(task):
    return json.loads(awrit("audit", "events", "--task-id", task)).get("events") or []


def stories():
    table("PC1: broker running, app registered", "Operator", "Nothing below means anything without it.")
    reg = json.loads(awrit("app", "register", "--name", f"names-{secrets.token_hex(4)}", "--scopes", "read:data:*"))
    status, auth = call("/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check("app signs in", 200, status)
    app = auth["access_token"]

    table("S1: the app names the task", "App and its agent", "Work must be filed under the task the app chose.")
    status, lt = launch(app, "finance", MONTH)
    check("app creates a launch token naming orchestrator and task", 201, status)
    a = Agent()
    status, _ = a.register(lt["launch_token"])
    check("agent signs up sending no names", 200, status)
    check("agent ID carries the app's names", True, f"/agent/finance/{MONTH}/" in a.id)
    check("audit entries are filed under the app's task", True,
          any(e.get("agent_id") == a.id for e in events(MONTH)))

    table("S2: an agent claims another task", "Agent that lies about its task",
          "If this is accepted, one agent can put its actions on another team's record.")
    status, lt = launch(app, "marketing", NEWS)
    b = Agent()
    for label, claimed in (("another task", {"task_id": MONTH}), ("another orchestrator", {"orch_id": "finance"})):
        status, body = b.register(lt["launch_token"], **claimed)
        check(f"claims {label}", "403 name_mismatch", f"{status} {body.get('error_code')}")
        check(f"gets no token ({label})", "", b.token)
    denied = [e for e in events(NEWS) if e.get("outcome") == "denied"]
    check("both refusals are on the record, under the app's task", 2, len(denied))
    check("nothing new filed under the claimed task", 0,
          len([e for e in events(MONTH) if e.get("outcome") == "denied"]))
    status, _ = b.register(lt["launch_token"])
    check("the same launch token still works afterwards", 200, status)

    table("S3: a launch token needs usable names", "App", "A bad name must fail before an agent depends on it.")
    for label, orch, task in (("no orchestrator", None, "t"), ("no task", "o", None), ("empty task", "o", ""),
                              ("slash in task", "o", "a/b"), ("space in orchestrator", "my orch", "t"), ("task is ..", "o", "..")):
        status, body = launch(app, orch, task)
        check(label, "400, no launch token", f"{status}, {'launch token returned' if 'launch_token' in body else 'no launch token'}")

    table("S5: an outside service", "A separate service that trusts the broker",
          "The service must see the task the app chose.")
    status, body = a.at_service()
    check("service accepts the first agent and sees its task", f"200 finance {MONTH}", f"{status} {body.get('orch')} {body.get('task')}")
    status, body = b.at_service()
    check("service sees the second agent's task, not the one it claimed", f"200 marketing {NEWS}",
          f"{status} {body.get('orch')} {body.get('task')}")

    table("S4: the operator cancels one task", "Operator", "Cancelling a task must hit that task only.")
    awrit("revoke", "--level", "task", "--app", reg["app_id"], "--target", NEWS)
    check("agent on the cancelled task", 401, b.at_service()[0])
    check("agent on the other task keeps working", 200, a.at_service()[0])

    table("S6: a client that still sends the names", "Older agent code", "Honest clients must not break.")
    status, lt = launch(app, "ops", BACKUP)
    status, _ = Agent().register(lt["launch_token"], orch_id="ops", task_id=BACKUP)
    check("signs up sending matching names", 200, status)


def main():
    threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", 18086), Service).serve_forever, daemon=True).start()
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Task names come from the launch token: live test, {MODE} mode\n")
    say("**What:** the app, not the agent, names the task an agent works on.  ")
    say("**Why:** the audit record, outside services and task cancellation all rely on that name.  ")
    say(f"**How to run:** `uv run --no-project tests/names-from-launch-token/live.py {MODE}`  ")
    say("**Expected:** every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start()
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("NAMES_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

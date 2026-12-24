"""Live test: a lowered app limit reaches the agents that are already running.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/lowered-app-limit/live.py container|binary

Starts its own broker (project row90limit, port 18290) and its own outside
service (port 18291), writes evidence/<mode>.md (or to LOWERED_EVIDENCE_DIR) and
stops what it started. No token, key or secret is written. The stopped container
is left in place; to delete it with its data and image:
    AA_ADMIN_SECRET=unused docker compose -p row90limit down --volumes --rmi local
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
PORT, SERVICE_PORT = 18290, 18291
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="lowered-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row90limit"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
READ, WRITE = "read:data:*", "write:data:*"
NO_RENEWAL = "the token's scope exceeds the app's current limit; register again"
NO_HAND_ON = "delegated scope exceeds the app's current limit"
OUT, RESULTS, PROC = [], [], None
SENT = [SECRET]  # everything secret this run handles; none of it may be in the log


# ---- evidence -------------------------------------------------------------

def say(line=""):
    OUT.append(line)
    print(line, flush=True)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    want, got = (str(v).replace("|", "\\|").replace("\n", " ") for v in (want, got))
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |")


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


# ---- the broker -----------------------------------------------------------

def call(url, body=None, headers=None, method="POST"):
    req = urllib.request.Request(url, method=method, data=None if body is None else json.dumps(body).encode(),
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


def start(restart=False):
    global PROC
    if MODE == "container":
        how = ["start", "broker"] if restart else ["up", "-d", "--build", "--force-recreate", "broker"]
        subprocess.run([*COMPOSE, *how], env=ENV, check=True, capture_output=True)
    else:
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"),
               "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen(["./bin/broker"], env=env, stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    for _ in range(60):
        try:
            if call(BROKER + "/v1/health", method="GET")[0] == 200:
                return
        except OSError:
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not start")


def stop():
    if MODE == "container":
        subprocess.run([*COMPOSE, "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


# ---- the outside service --------------------------------------------------

class Service(BaseHTTPRequestHandler):
    """A company's data service: GET reads, POST changes. It asks the broker who
    is calling, then decides by what the caller's token allows."""

    def serve(self, needed):
        token = self.headers.get("Authorization", "").removeprefix("DPoP ")
        _, answer = call(BROKER + "/v1/token/validate", {"token": token, "proof": self.headers.get("DPoP", ""),
                                                         "method": self.command, "url": SERVICE + self.path})
        scope = (answer.get("claims") or {}).get("scope") or []
        self.send_response(401 if answer.get("valid") is not True else 200 if needed in scope else 403)
        self.send_header("Content-Length", "0")
        self.end_headers()

    def do_GET(self):
        self.serve(READ)

    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length") or 0))
        self.serve(WRITE)

    def log_message(self, *args):
        pass


# ---- the people -----------------------------------------------------------

def awrit(*args):
    """The operator's tool, asked for output that a script can read."""
    done = subprocess.run(["./bin/awrit", *args, "--json"], env=ENV, text=True, capture_output=True, check=True)
    return json.loads(done.stdout)


def denied(who):
    """The refusals the operator finds when searching for one agent or app."""
    return awrit("audit", "events", "--agent-id", who, "--outcome", "denied", "--limit", "1000")["events"]


class App:
    def __init__(self, name):
        reg = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", f"{READ},{WRITE}")
        self.id = reg["app_id"]
        status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
        check(f"{name} signs in", 200, status)
        self.token = auth.get("access_token", "")
        SENT.extend([reg["client_secret"], self.token])

    def agent(self, *scope, ttl=300):
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": scope, "max_ttl": ttl, "orch_id": "ops", "task_id": f"task-{RUN}"},
                     {"Authorization": f"Bearer {self.token}"})
        launch = lt.get("launch_token", "no launch token")
        key = WORK / f"{secrets.token_hex(4)}.key"
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(key), ch["nonce"]]))
        status, reg = call(BROKER + "/v1/register", {"launch_token": launch, "nonce": ch["nonce"], **sig, "requested_scope": scope})
        SENT.append(launch)
        return status, Agent(reg.get("agent_id", ""), key, reg.get("access_token", ""))


class Agent:
    def __init__(self, id, key, token):
        self.id, self.key, self.token = id, key, token
        if token:
            SENT.append(token)

    def send(self, method, url, body=None):
        f = WORK / f"{secrets.token_hex(4)}.token"
        f.write_text(self.token)
        f.chmod(0o600)
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", method, url, str(f)], text=True).strip()
        f.unlink()
        return call(url, body, {"Authorization": f"DPoP {self.token}", "DPoP": proof}, method)

    def may(self):
        """What the outside service lets this token do."""
        words = {200: "yes", 403: "no", 401: "token refused"}
        read, write = (words.get(self.send(m, SERVICE + "/data")[0], "?") for m in ("GET", "POST"))
        return f"read {read}, write {write}"

    def renew(self):
        """On success the agent goes on with the new token."""
        status, body = self.send("POST", BROKER + "/v1/token/renew")
        if status == 200:
            self.token = body["access_token"]
            SENT.append(self.token)
        return status, body

    def hand_on(self, to, *scope, ttl=60):
        status, body = self.send("POST", BROKER + "/v1/delegate", {"delegate_to": to.id, "scope": scope, "ttl": ttl})
        return status, body, Agent(to.id, to.key, body.get("access_token", ""))


# ---- the stories ----------------------------------------------------------

def stories():
    table("A1 [PRECONDITION]: everything works before the change", "Operator, two apps and their agents, an outside service",
          "A refusal later proves nothing unless the same thing worked first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    reports, other = App("reports"), App("other")
    agents = {}
    for name, app, scope, may in (("editor", reports, (READ, WRITE), "read yes, write yes"), ("reader", reports, (READ,), "read yes, write no"),
                                  ("helper", reports, (READ,), "read yes, write no"), ("other app's agent", other, (READ, WRITE), "read yes, write yes")):
        status, agents[name] = app.agent(*scope)
        check(f"{name} signs up", 200, status)
        check(f"outside service, {name}", may, agents[name].may())
    editor, reader, helper, stranger = agents.values()
    status, body = editor.renew()
    check("editor renews: answer, seconds", (200, 300), (status, body.get("expires_in")))
    status, _, lent = editor.hand_on(helper, WRITE)
    check("editor hands writing to helper", 200, status)
    check("outside service, helper with it", "read no, write yes", lent.may())

    table("A2 [ACCEPTANCE]: the operator lowers the limit; a running agent cannot renew above it", "Operator, editor, outside service",
          "An operator who takes a permission away expects agents to lose it, not to keep it by renewing.")
    check("operator lowers reports to reading", [READ], awrit("app", "update", "--id", reports.id, "--scopes", READ)["scopes"])
    status, body = editor.renew()
    check("editor renews", (403, "scope_violation", NO_RENEWAL), (status, body.get("error_code"), body.get("detail")))
    check("the answer holds a new token", False, "access_token" in body)
    check("the answer names the limit", False, READ in json.dumps(body))
    check("outside service, editor's current token until it ends", "read yes, write yes", editor.may())

    table("A3 [ACCEPTANCE]: it cannot hand on more than the limit", "Editor, two receivers, outside service",
          "Otherwise the permission that was taken away moves on to another agent.")
    status, late = reports.agent(READ)
    check("a new agent signs up after the change", 200, status)
    for name, to in (("helper", helper), ("the new agent", late)):
        status, body, _ = editor.hand_on(to, WRITE)
        check(f"editor hands writing to {name}", (403, "scope_violation", NO_HAND_ON), (status, body.get("error_code"), body.get("detail")))
    status, _, lent = editor.hand_on(helper, READ)
    check("editor hands reading to helper", 200, status)
    check("outside service, helper with it", "read yes, write no", lent.may())

    table("A4 [ACCEPTANCE]: agents inside the limit, and other apps, keep working", "Reader, the other app's agent, outside service",
          "A change to one app must not stop honest work.")
    for name, agent, may in (("reader", reader, "read yes, write no"), ("other app's agent", stranger, "read yes, write yes")):
        status, body = agent.renew()
        check(f"{name} renews: answer, seconds", (200, 300), (status, body.get("expires_in")))
        check(f"outside service, {name}", may, agent.may())

    table("A5 [ACCEPTANCE]: a shorter lifetime reaches running agents", "Operator, reader, helper, outside service",
          "A shorter lifetime limits how long a stolen token is useful. It must count for agents that already run.")
    check("operator sets 60 seconds", 60, awrit("app", "update", "--id", reports.id, "--token-ttl", "60")["token_ttl"])
    status, body, lent = reader.hand_on(helper, READ, ttl=300)  # reader's token still has minutes left
    check("reader hands on, asking for 300: answer, seconds", (200, 60), (status, body.get("expires_in")))
    check("outside service, helper with it", "read yes, write no", lent.may())
    status, body = reader.renew()
    check("reader renews: answer, seconds", (200, 60), (status, body.get("expires_in")))
    check("outside service, reader", "read yes, write no", reader.may())

    table("A6 [ACCEPTANCE]: the operator sees who was refused and why", "Operator",
          "After lowering a limit the operator needs to know which agents ran into it.")
    by_agent, by_app = denied(editor.id), denied(f"app:{reports.id}")
    check("refusals found by the agent", 3, len(by_agent))
    check("the same entries found by the app", [e["id"] for e in by_agent], [e["id"] for e in by_app])
    check("refusals of the other app", 0, len(denied(f"app:{other.id}")))
    check("types, in order", ["token_renewal_failed"] + ["delegation_attenuation_violation"] * 2, [e["event_type"] for e in by_app])
    jtis = {e["detail"].rsplit(" | jti=", 1)[-1] for e in by_app}
    limit = f"scope exceeds the app's current limit | requested=%s | app_limit=[{READ}] | app_id={reports.id} | jti="
    want = [f"token renewal refused for agent={editor.id} | " + limit % f"[{READ} {WRITE}]"]
    want += [f"delegation refused | caller={editor.id} | target={to.id} | " + limit % f"[{WRITE}]" for to in (helper, late)]
    check("each entry says who, what, why and which app", want, [e["detail"].rsplit("jti=", 1)[0] + "jti=" for e in by_app])
    renewed = [e["detail"] for e in awrit("audit", "events", "--agent-id", editor.id, "--event-type", "token_renewed")["events"]]
    check("all name one token: the one editor got when it renewed", True, len(jtis) == 1 and f"new_jti={jtis.copy().pop()} " in renewed[0] + " ")
    say("\nThe entries as the operator reads them:\n\n```")
    for e in by_app:
        say(f"{e['event_type']} [{e['outcome']}] by {e['agent_id']}: {e['detail']}")
    say("```")

    table("A7 [ACCEPTANCE]: a restart does not bring the old limit back", "Operator, editor",
          "A limit that is forgotten after a restart is no limit.")
    stop()
    start(restart=True)
    status, body = editor.renew()
    check("editor renews after the restart", (403, NO_RENEWAL), (status, body.get("detail")))

    table("A8 [ACCEPTANCE]: the agent goes on within the new limit", "Editor, outside service",
          "The refused agent needs a way to continue with what it is still allowed.")
    status, again = reports.agent(READ, ttl=60)
    check("editor registers again with a new invitation", 200, status)
    check("outside service, editor", "read yes, write no", again.may())

    table("A9 [ACCEPTANCE]: the operator allows writing again", "Operator, editor, outside service",
          "A limit lowered by mistake can be put back without losing the agents that still hold a token.")
    check("operator allows writing again", [READ, WRITE], awrit("app", "update", "--id", reports.id, "--scopes", f"{READ},{WRITE}")["scopes"])
    status, body = editor.renew()
    check("editor's old token renews: answer, seconds", (200, 60), (status, body.get("expires_in")))
    check("outside service, editor", "read yes, write yes", editor.may())
    total = awrit("audit", "events", "--limit", "1000")
    check("the whole log was read", total["total"], len(total["events"]))
    text = json.dumps(total)
    check("tokens, keys or secrets of this run in the log", 0, sum(s in text for s in SENT))


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# A lowered app limit reaches running agents: live test, {MODE} mode\n")
    say("**Who:** an operator, two applications with agents that are already running, and an outside data service.  ")
    say("**What:** the operator takes a permission away from one application, then shortens how long its agents' tokens last. The agents carry on: they renew, and they hand access to each other.  ")
    say("**Why:** if running agents keep a permission the operator took away, the operator believes something is closed while it is still open.  ")
    say(f"**How to run:** `uv run --no-project tests/lowered-app-limit/live.py {MODE}`  ")
    say("**Expected:** nothing above the new limit is renewed or handed on, everything inside it keeps working, and the log says who was refused. Every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    service = ThreadingHTTPServer(("127.0.0.1", SERVICE_PORT), Service)
    threading.Thread(target=service.serve_forever, daemon=True).start()
    try:
        start()
        stories()
    finally:
        stop()
        service.shutdown()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("LOWERED_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


if __name__ == "__main__":
    main()

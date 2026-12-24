"""Live test: cancelling a task names the app, and stops only that app's agents.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/task-cancel-names-app/live.py container|binary

Starts its own broker (project row77apps, port 18200) and its own outside service
(port 18202), writes evidence/<mode>.md and stops what it started. The stopped
container is left in place. No token, key or secret is written.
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
PORT, SERVICE_PORT = 18200, 18202
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="taskapp-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row77apps"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
REASON = "the receiving agent, its task or the access being handed on has been revoked"
NO_SIGN_UP = "the launch token's task or the app that created it has been revoked"
TASK = f"task-001-{RUN}"  # both apps picked this name
OUT, RESULTS, PROC = [], [], None


# ---- evidence -------------------------------------------------------------

def say(line=""):
    OUT.append(line)
    print(line, flush=True)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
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
    """A company's data service. It knows nothing about agents or tasks: it asks the broker."""

    def do_GET(self):
        token = self.headers.get("Authorization", "").removeprefix("DPoP ")
        _, answer = call(BROKER + "/v1/token/validate", {"token": token, "proof": self.headers.get("DPoP", ""),
                                                         "method": "GET", "url": SERVICE + self.path})
        self.send_response(200 if answer.get("valid") is True else 401)
        self.send_header("Content-Length", "0")
        self.end_headers()

    def log_message(self, *args):
        pass


# ---- the people -----------------------------------------------------------

def awrit(*args):
    """The operator's tool, asked for output that a script can read."""
    done = subprocess.run(["./bin/awrit", *args, "--json"], env=ENV, text=True, capture_output=True, check=True)
    return json.loads(done.stdout)


def awrit_refused(*args):
    """The operator's tool when it says no: whether it failed, and what it said."""
    done = subprocess.run(["./bin/awrit", *args], env=ENV, text=True, capture_output=True)
    return done.returncode != 0, done.stdout + done.stderr


class Agent:
    def __init__(self, app_token, task):
        self.key = WORK / f"{secrets.token_hex(4)}.key"
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300, "orch_id": "ops",
                      "task_id": task}, {"Authorization": f"Bearer {app_token}"})
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        self.status, reg = call(BROKER + "/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"],
                                                          **sig, "requested_scope": ["read:data:*"]})
        self.id, self.token, self.detail = reg.get("agent_id", ""), reg.get("access_token", ""), reg.get("detail")

    def send(self, method, url, body=None, token=None):
        """Any call an agent makes carries its token and a fresh signature made with its own key."""
        token = token or self.token
        f = WORK / f"{secrets.token_hex(4)}.token"
        f.write_text(token)
        f.chmod(0o600)
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", method, url, str(f)], text=True).strip()
        f.unlink()
        return call(url, body, {"Authorization": f"DPoP {token}", "DPoP": proof}, method)

    def served(self, token=None):
        status, _ = self.send("GET", SERVICE + "/data", token=token)
        return {200: "served", 401: "refused"}.get(status, f"HTTP {status}")

    def renew(self, token=None):
        status, body = self.send("POST", BROKER + "/v1/token/renew", token=token)
        if status == 200:
            self.token = body["access_token"]
        return status

    def hand_on(self, to, token=None):
        """Returns the status and the whole answer."""
        return self.send("POST", BROKER + "/v1/delegate", {"delegate_to": to.id, "scope": ["read:data:*"], "ttl": 280}, token)


# ---- the stories ----------------------------------------------------------

def app(name):
    reg = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*")
    status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check(f"{name} signs in", 200, status)
    return reg["app_id"], auth.get("access_token", "")


def handed(label, by, to, token=None):
    status, body = by.hand_on(to, token)
    check(label, 200, status)
    return body.get("access_token", "")


def all_served(people):
    for label, who, token in people:
        check(f"outside service serves: {label}", "served", who.served(token))


def all_refused(people, to):
    for label, who, token in people:
        check(f"outside service refuses: {label}", "refused", who.served(token))
        check(f"cannot renew: {label}", 401, who.renew(token))
        check(f"cannot hand access on: {label}", 401, who.hand_on(to, token)[0])


def stories():
    table("N1 [PRECONDITION]: two apps that picked the same task name", "Operator, two apps and their agents, an outside service",
          "Nothing below means anything unless everyone really works first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    (billing, billing_token), (shipping, shipping_token) = app("billing"), app("shipping")
    # "lead" works on the shared task name, "helper" and "clerk" on tasks of their own.
    b_lead, b_helper, b_clerk = (Agent(billing_token, task) for task in (TASK, f"help-{RUN}", f"clerk-{RUN}"))
    s_lead, s_helper = (Agent(shipping_token, task) for task in (TASK, f"help-{RUN}"))
    check("agents signed up, of five", 5, sum(a.status == 200 for a in (b_lead, b_helper, b_clerk, s_lead, s_helper)))
    check("both leads work on a task of the same name", [TASK, TASK], [a.id.split("/")[-2] for a in (b_lead, s_lead)])
    b_lent = handed("billing's lead hands access to its helper", b_lead, b_helper)
    b_passed = handed("that helper hands it on to the clerk", b_helper, b_clerk, b_lent)
    s_lent = handed("shipping's lead hands access to its helper", s_lead, s_helper)
    b_stopped = [("billing's lead", b_lead, None), ("billing's helper, token from the lead", b_helper, b_lent),
                 ("billing's clerk, token passed on by the helper", b_clerk, b_passed)]
    b_working = [("billing's helper, own token", b_helper, None), ("billing's clerk, own token", b_clerk, None)]
    s_working = [("shipping's lead", s_lead, None), ("shipping's helper, token from the lead", s_helper, s_lent)]
    everyone = b_stopped + b_working + s_working
    all_served(everyone)

    table("N2 [ACCEPTANCE]: a cancel that does not name the app", "Operator, and an old script of the operator's",
          "If this were quietly accepted, someone would believe a task was stopped, or stop another team's work.")
    failed, said = awrit_refused("revoke", "--level", "task", "--target", TASK)
    check("awrit refuses", True, failed)
    check("awrit says what to add", True, "--app is required with --level task" in said)
    _, admin = call(BROKER + "/v1/admin/auth", {"secret": SECRET})
    script = lambda body: call(BROKER + "/v1/revoke", body, {"Authorization": f"Bearer {admin.get('access_token', '')}"})
    status, body = script({"level": "task", "target": TASK})
    check("the broker refuses the old script", 400, status)
    check("the broker says what to add", "app_id is required for level task: name the app whose task to revoke", body.get("detail"))
    all_served(everyone)

    table("N3 [ACCEPTANCE]: a mistyped app", "Operator",
          "In a hurry people mistype. Being told 'done' while the agent works on is the worst answer.")
    failed, said = awrit_refused("revoke", "--level", "task", "--app", "app-biling-000000", "--target", TASK)
    check("awrit fails", True, failed)
    check("the operator reads that the app is not known", True, "404" in said and "app not found; nothing was revoked" in said)
    failed, said = awrit_refused("revoke", "--level", "agent", "--app", billing, "--target", b_lead.id)
    check("naming an app for another level is refused", True, failed and "--app is only for --level task" in said)
    check("the broker refuses that too", 400, script({"level": "agent", "target": b_lead.id, "app_id": billing})[0])
    all_served(everyone)

    table("N4 [ACCEPTANCE]: the operator cancels billing's task", "Operator, then billing's agents",
          "A task is cancelled when it has gone wrong. Every way in that it had must close at once.")
    answer = awrit("revoke", "--level", "task", "--app", billing, "--target", TASK)
    check("the cancel is accepted", True, answer["revoked"])
    check("the answer names the task and the app", [TASK, billing], [answer["target"], answer.get("app_id")])
    all_refused(b_stopped, b_clerk)

    table("N5 [ACCEPTANCE]: shipping does not notice", "Shipping's agents, on a task of the same name",
          "Stopping one team's task must never stop another team's work. This is what the change is for.")
    all_served(s_working)
    check("shipping's lead renews", 200, s_lead.renew())
    check("the outside service serves the renewed token", "served", s_lead.served())
    s_again = handed("shipping's lead hands access on again", s_lead, s_helper)
    check("the outside service serves it", "served", s_helper.served(s_again))

    table("N6 [ACCEPTANCE]: the rest of billing", "Billing's other agents",
          "Nobody may lend access to the cancelled task, and the app's other work must go on.")
    status, body = b_clerk.hand_on(b_lead)
    check("billing's clerk hands access to the cancelled lead: refused", 403, status)
    check("the reason is said plainly", REASON, body.get("detail"))
    check("no token is given out", False, "access_token" in body)
    all_served(b_working)
    check("billing's clerk renews", 200, b_clerk.renew())

    stop()
    start(restart=True)
    table("N7 [ACCEPTANCE]: after a broker restart", "The same agents, and new ones in both apps",
          "The broker forgets which agents it knew when it restarts. The cancel must still know whose task it was.")
    all_refused(b_stopped, b_clerk)
    all_served(b_working + s_working)
    check("shipping's lead renews", 200, s_lead.renew())
    # A restarted broker hands access on only between agents that signed up since.
    s_new, s_newer = Agent(shipping_token, f"help-{RUN}"), Agent(shipping_token, TASK)
    b_new, b_newer = Agent(billing_token, f"help-{RUN}"), Agent(billing_token, TASK)
    check("new agents signed up, of three", 3, sum(a.status == 200 for a in (s_new, s_newer, b_new)))
    check("outside service serves: shipping's new agent on that task name", "served", s_newer.served())
    token = handed("shipping hands access to it", s_new, s_newer)
    check("the outside service serves it", "served", s_newer.served(token))
    check("billing's new agent on that task name cannot sign up, and is told why", [403, NO_SIGN_UP], [b_newer.status, b_newer.detail])
    check("it gets no token", False, bool(b_newer.token))

    table("N8 [ACCEPTANCE]: a task of an app that was removed", "Operator",
          "During an incident people remove the app first and then cancel what it was doing. Neither may be an error.")
    awrit("app", "remove", "--id", shipping)
    check("cancelling the removed app's task is accepted", [True, shipping],
          [(answer := awrit("revoke", "--level", "task", "--app", shipping, "--target", TASK))["revoked"], answer.get("app_id")])
    check("outside service refuses: shipping's lead", "refused", s_lead.served())
    check("outside service still serves: billing's helper", "served", b_helper.served())

    table("N9 [ACCEPTANCE]: the record", "Operator", "After an incident someone will ask whose task was stopped.")
    cancels = [e for e in awrit("audit", "events", "--limit", "1000", "--event-type", "token_revoked")["events"]
               if RUN in e["detail"] and "level=task" in e["detail"]]
    check("task cancels recorded: one for each accepted, none for the refused", 2, len(cancels))
    for name, app_id in (("billing", billing), ("shipping", shipping)):
        check(f"the record names {name} and the task", 1,
              sum(e["detail"] == f"revoked at level=task target={TASK} app_id={app_id}" and e["outcome"] == "success" for e in cancels))
    say("\n```")
    for e in cancels:
        say(f"{e['event_type']} [{e['outcome']}] {e['detail']}")
    say("```")


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Cancelling a task names the app: live test, {MODE} mode\n")
    say("**Who:** an operator, two applications and their agents, and an outside data service.  ")
    say("**What:** two applications, billing and shipping, each picked the same name for a task. The operator cancels billing's. Billing's agents on it must stop, with everything they lent out. Shipping's must carry on as if nothing happened.  ")
    say("**Why:** if a cancel also hit the other application, stopping one team's faulty agent would shut down another team in the middle of its work, and an operator who fears that will hesitate in an emergency.  ")
    say(f"**How to run:** `uv run --no-project tests/task-cancel-names-app/live.py {MODE}`  ")
    say("**Expected:** a cancel without an application, or with a mistyped one, is refused and stops nobody. A cancel that names billing stops billing's agents on that task only, also after a restart. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes, 400 for an incomplete request, 401 for refused, 403 for not allowed and 404 for unknown.  ")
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
    out = Path(os.environ.get("TASKAPP_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

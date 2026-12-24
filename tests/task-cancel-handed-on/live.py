"""Live test: cancelling a task also stops access handed on to its agents.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/task-cancel-handed-on/live.py container|binary

Starts its own broker (project row76tasks, port 18190) and its own outside service
(port 18192), writes evidence/<mode>.md and stops what it started. The stopped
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
PORT, SERVICE_PORT = 18190, 18192
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="taskcancel-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row76tasks"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
REASON = "the receiving agent, its task or the access being handed on has been revoked"
NO_SIGN_UP = "the launch token's task or the app that created it has been revoked"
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


def cancel_task(app_id, task):
    return awrit("revoke", "--level", "task", "--app", app_id, "--target", f"{task}-{RUN}")["revoked"]


class Agent:
    def __init__(self, app_token, task):
        self.key = WORK / f"{secrets.token_hex(4)}.key"
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300, "orch_id": "ops",
                      "task_id": f"{task}-{RUN}"}, {"Authorization": f"Bearer {app_token}"})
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

def stories():
    table("T1 [PRECONDITION]: an app and its agents", "Operator, an app and its agents",
          "Nothing below means anything unless everyone really works first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    reg = awrit("app", "register", "--name", f"crew-{RUN}", "--scopes", "read:data:*")
    status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check("the app signs in", 200, status)
    agent = lambda task: Agent(auth.get("access_token", ""), task)
    lead, helper, helper2 = agent("lead"), agent("helper"), agent("helper")
    reviewer, backup = agent("reviewer"), agent("backup")
    giver, receiver = agent("giver"), agent("receiver")
    team = (lead, helper, helper2, reviewer, backup, giver, receiver)
    check("agents signed up, of seven", 7, sum(a.status == 200 for a in team))

    table("T2 [ACCEPTANCE]: before any cancel", "The agents, and an outside service",
          "If these were not working, refusing them later would prove nothing.")

    def handed(label, by, to, token=None):
        status, body = by.hand_on(to, token)
        check(label, 200, status)
        return body.get("access_token", "")

    lead_to_helper = handed("lead hands access to the helper", lead, helper)
    helper_to_reviewer = handed("helper hands that access to the reviewer", helper, reviewer, lead_to_helper)
    lead_to_backup = handed("lead hands access to the backup", lead, backup)
    giver_to_receiver = handed("in another pair, giver hands access to receiver", giver, receiver)
    stopped = [("helper, own token", helper, None), ("helper, token from the lead", helper, lead_to_helper),
               ("reviewer, token passed on by the helper", reviewer, helper_to_reviewer)]
    working = [("lead", lead, None), ("backup, token from the lead", backup, lead_to_backup),
               ("reviewer, own token", reviewer, None)]
    for label, who, token in stopped + working + [("giver", giver, None), ("receiver, token from the giver", receiver, giver_to_receiver)]:
        check(f"outside service serves: {label}", "served", who.served(token))

    table("T3 [ACCEPTANCE]: the operator cancels the helper's task", "Operator, then the agents",
          "A task is cancelled when it has gone wrong. An agent that keeps borrowed access is still inside.")
    check("awrit revoke --level task", True, cancel_task(reg["app_id"], "helper"))

    def all_refused():
        for label, who, token in stopped:
            check(f"outside service refuses: {label}", "refused", who.served(token))
            check(f"cannot renew: {label}", 401, who.renew(token))
            check(f"cannot hand access on: {label}", 401, who.hand_on(backup, token)[0])

    all_refused()

    table("T4 [ACCEPTANCE]: nobody hands access to the cancelled task", "The lead",
          "Otherwise the first agent would be told yes, and count on a helper whose access never works.")

    def hand_on_refused(who, to, label):
        status, body = who.hand_on(to)
        check(f"{label}: refused", 403, status)
        check(f"{label}: the reason is said plainly", REASON, body.get("detail"))
        check(f"{label}: no token is given out", False, "access_token" in body)

    hand_on_refused(lead, helper, "to the helper again")
    hand_on_refused(lead, helper2, "to a second agent on that task")

    table("T5 [ACCEPTANCE]: everyone else carries on", "The lead, the backup and the reviewer",
          "Stopping one task must not stop the others.")
    for label, who, token in working:
        check(f"outside service serves: {label}", "served", who.served(token))
    check("lead renews", 200, lead.renew())
    lead_to_reviewer = handed("lead hands the work to the reviewer directly", lead, reviewer)
    check("outside service serves: reviewer, token from the lead", "served", reviewer.served(lead_to_reviewer))

    table("T6 [ACCEPTANCE]: the giver's task is cancelled", "Operator, then the other pair",
          "Access must also end when the agent it came from is stopped.")
    check("awrit revoke --level task", True, cancel_task(reg["app_id"], "giver"))
    check("outside service refuses: giver", "refused", giver.served())
    check("outside service refuses: receiver, token from the giver", "refused", receiver.served(giver_to_receiver))
    check("outside service serves: receiver, own token", "served", receiver.served())

    stop()
    start(restart=True)
    table("T7 [ACCEPTANCE]: after a broker restart", "The same agents; two new ones; the operator",
          "The broker forgets which agents it knew when it restarts. That must not let these back in.")
    all_refused()
    check("outside service serves: lead", "served", lead.served())
    # A restarted broker hands access on only between agents that signed up since.
    new_lead, new_helper, new_backup = agent("lead"), agent("helper"), agent("backup")
    check("a new agent on the cancelled task cannot sign up, and is told why", [403, NO_SIGN_UP], [new_helper.status, new_helper.detail])
    check("it gets no token", False, bool(new_helper.token))
    check("a new lead and a new backup sign up", [200, 200], [new_lead.status, new_backup.status])
    check("outside service serves: new backup, token from the new lead", "served",
          new_backup.served(handed("the new lead hands access to the new backup", new_lead, new_backup)))
    check("outside service still serves: backup, token from before the restart", "served", backup.served(lead_to_backup))
    check("operator now cancels the lead's task", True, cancel_task(reg["app_id"], "lead"))
    check("outside service refuses: backup, token from before the restart", "refused", backup.served(lead_to_backup))
    check("outside service serves: backup, own token", "served", backup.served())

    table("T8 [ACCEPTANCE]: the record", "Operator", "After an incident someone will ask what was stopped and who kept trying.")
    log = lambda *a: awrit("audit", "events", "--limit", "1000", *a)["events"]
    cancels = [e for e in log("--event-type", "token_revoked") if f"target=helper-{RUN}" in e["detail"]]
    check("the cancel is recorded once", "success", ", ".join(e["outcome"] for e in cancels))
    refusals = [e for e in log("--event-type", "scope_violation", "--agent-id", lead.id) if REASON in e["detail"]]
    check("the lead's two refused hand-ons are recorded under its name, with the reason", "denied, denied",
          ", ".join(e["outcome"] for e in refusals))
    check("they name the two agents that were refused", True, sorted([helper.id, helper2.id]) ==
          sorted(i for e in refusals for i in (helper.id, helper2.id) if f"target={i}" in e["detail"]))
    tried = log("--event-type", "token_revoked_access", "--agent-id", helper.id)
    check("the helper's refused tries, before and after the restart", "4 renew, 4 delegate",
          f"{sum(e['resource'] == '/v1/token/renew' for e in tried)} renew, {sum(e['resource'] == '/v1/delegate' for e in tried)} delegate")
    say("\n```")
    for e in cancels + refusals[:1] + tried[:1]:
        say(f"{e['event_type']} [{e['outcome']}] {e['detail']}")
    say("```")


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Cancelling a task also stops access handed on to its agents: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its agents, and an outside data service.  ")
    say("**What:** agents lend each other access to get work done. The operator cancels one task. Its agents must lose their own access, everything they borrowed and everything they lent out.  ")
    say("**Why:** a task is cancelled when something has gone wrong with it. If its agents kept borrowed access, the operator would believe the problem is stopped while it is still reading data.  ")
    say(f"**How to run:** `uv run --no-project tests/task-cancel-handed-on/live.py {MODE}`  ")
    say("**Expected:** the cancelled task's agents are refused everywhere, also after a restart, nobody can lend them access again, and the other tasks carry on. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes, 401 its code for refused and 403 its code for not allowed.  ")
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
    out = Path(os.environ.get("TASKCANCEL_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

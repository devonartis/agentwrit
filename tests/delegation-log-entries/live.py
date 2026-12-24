"""Live test: what the audit log says when one agent hands access to another.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/delegation-log-entries/live.py container|binary

Starts its own broker (project row18log, port 18218) and its own outside service
(port 18219), writes evidence/<mode>.md and stops what it started. The stopped
container is left in place; to delete it with its network, volume and image:
    docker compose -p row18log down --volumes --rmi local
No token, key or secret is written.
"""
import base64
import json
import os
import re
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
PORT, SERVICE_PORT = 18218, 18219
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="handoff-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row18log"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
DAY = 86400
OUT, RESULTS, PROC = [], [], None


# ---- evidence -------------------------------------------------------------

def say(line=""):
    OUT.append(line)
    print(line, flush=True)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    want, got = (str(v).replace("|", "\\|") for v in (want, got))  # a bar would end the table cell
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |")


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


def shown(entries):
    say("\n```")
    for e in entries:
        say(f"{e['id']} {e['event_type']} [{e['outcome']}] agent={e['agent_id']} task={e['task_id']}\n    {e['detail']}")
    say("```")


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


def search(kind, *filters):
    return awrit("audit", "events", "--limit", "1000", "--event-type", kind, *filters)["events"] or []


def token_id(token):
    """The ID inside a token. Anyone who holds the token can read it; it opens nothing."""
    part = token.split(".")[1]
    return json.loads(base64.urlsafe_b64decode(part + "=" * (-len(part) % 4)))["jti"]


def ids(entries):
    return [e["id"] for e in entries]


class Agent:
    def __init__(self, app_token, task):
        self.task, self.key = task, WORK / f"{secrets.token_hex(4)}.key"
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300, "orch_id": "ops",
                      "task_id": task}, {"Authorization": f"Bearer {app_token}"})
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        self.status, reg = call(BROKER + "/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"],
                                                          **sig, "requested_scope": ["read:data:*"]})
        self.id, self.token = reg.get("agent_id", ""), reg.get("access_token", "")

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
        return self.send("POST", BROKER + "/v1/token/renew", token=token)[0]

    def hand_on(self, to, token=None, **ttl):
        return self.send("POST", BROKER + "/v1/delegate", {"delegate_to": to.id, "scope": ["read:data:report"], **ttl}, token)


# ---- the stories ----------------------------------------------------------

def stories():
    table("L1 [PRECONDITION]: everyone works", "Operator, an app and its three agents, an outside service",
          "Nothing below means anything unless everyone really works first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    reg = awrit("app", "register", "--name", f"reports-{RUN}", "--scopes", "read:data:*")
    status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check("the app signs in", 200, status)
    lead, helper, clerk = (Agent(auth.get("access_token", ""), f"{name}-{RUN}") for name in ("lead", "helper", "clerk"))
    for name, a in (("lead", lead), ("helper", helper), ("clerk", clerk)):
        check(f"outside service serves: {name}", "served", a.served())

    table("L2 [ACCEPTANCE]: a day was asked for, minutes were given", "The lead, then the operator reading the log",
          "If the log hides that a request was cut short, or who made it, nobody can say afterwards what an agent was given.")
    status, first = lead.hand_on(helper, ttl=DAY)
    check("the lead hands access to the helper", 200, status)
    lent, given = first.get("access_token", ""), first.get("expires_in", 0)
    check("the helper gets less than the day asked for", True, 0 < given <= 300)
    check("outside service serves the helper with it", "served", helper.served(lent))
    made = search("delegation_created")
    mine = [e for e in made if RUN in e["detail"]]
    check("entries for one hand-off", 1, len(mine))
    check("the entry", f"delegation from {lead.id} to {helper.id} scope=[read:data:report] depth=1 requested_ttl={DAY} "
          f"ttl={given} giver_task={lead.task} receiver_task={helper.task} jti={token_id(lent)} giver_jti={token_id(lead.token)}", mine[0]["detail"])
    check("its result", "success", mine[0]["outcome"])
    shown(mine)

    table("L3 [ACCEPTANCE]: found from either side", "Operator",
          "An investigation starts with one agent. What it gave away matters as much as what it received.")
    check("search by the lead, who gave", ids(mine), ids(search("delegation_created", "--agent-id", lead.id)))
    check("search by the helper, who received", ids(mine), ids(search("delegation_created", "--agent-id", helper.id)))
    check("search by the clerk, who had no part in it", [], ids(search("delegation_created", "--agent-id", clerk.id)))

    table("L4 [ACCEPTANCE]: handed on once more, without naming a time", "The helper, then the operator",
          "Access can travel several steps. Each step must be readable, also when nobody said for how long.")
    status, second = helper.hand_on(clerk, lent)
    check("the helper hands it on to the clerk", 200, status)
    passed_on = second.get("access_token", "")
    check("outside service serves the clerk with it", "served", clerk.served(passed_on))
    by_clerk = search("delegation_created", "--agent-id", clerk.id)
    check("entries for it", 1, len(by_clerk))
    check("the entry", f"delegation from {helper.id} to {clerk.id} scope=[read:data:report] depth=2 requested_ttl=0 "
          f"ttl={second.get('expires_in')} giver_task={helper.task} receiver_task={clerk.task} jti={token_id(passed_on)} giver_jti={token_id(lent)}", by_clerk[0]["detail"])
    check("search by the helper finds what it received and what it gave", ids(mine + by_clerk),
          ids(search("delegation_created", "--agent-id", helper.id)))
    from_log = re.search(r" jti=(\w+)", by_clerk[0]["detail"]).group(1)
    check("the operator cancels just that token, by the ID in the entry", True,
          awrit("revoke", "--level", "token", "--target", from_log)["revoked"])
    check("outside service refuses the clerk with it", "refused", clerk.served(passed_on))
    check("outside service still serves the helper", "served", helper.served(lent))
    shown(by_clerk)

    table("L5 [ACCEPTANCE]: who kept trying after the task was cancelled", "Operator, the clerk, the outside service",
          "The operator cancelled the helper's task and searches for it. If the clerk's tries are missing, the danger looks over while someone is still trying.")
    status, third = helper.hand_on(clerk, lent, ttl=280)
    held = third.get("access_token", "")
    check("the helper hands access on for longer", 200, status)
    check("the operator cancels the helper's task", True,
          awrit("revoke", "--level", "task", "--app", reg["app_id"], "--target", helper.task)["revoked"])
    check("outside service refuses the helper", "refused", helper.served(lent))
    check("outside service refuses the clerk", "refused", clerk.served(held))
    check("the clerk tries to renew: refused", 401, clerk.renew(held))
    tried = search("token_revoked_access", "--task-id", helper.task)
    check("search by the cancelled task finds the try, once", [clerk.id], [e["agent_id"] for e in tried])
    check("the entry names the cancelled task", f"revoked token used | path=/v1/token/renew | jti={token_id(held)} | canceled_tasks=[{helper.task}]",
          tried[0]["detail"] if tried else None)
    check("search by the task that started the chain finds the same entry", ids(tried), ids(search("token_revoked_access", "--task-id", lead.task)))
    check("search by the clerk finds the same entry", ids(tried), ids(search("token_revoked_access", "--agent-id", clerk.id)))
    check("search by the clerk's task, which was not cancelled", [], ids(search("token_revoked_access", "--task-id", clerk.task)))
    shown(tried)

    table("L6 [ACCEPTANCE]: a task made up by the caller", "The lead with a token it gave back, then the operator",
          "If a caller could write into this list, it could put its tries under someone else's task.")
    made_up = f"payroll-{RUN}"
    check("the lead gives its token back", 204, lead.send("POST", BROKER + "/v1/token/release")[0])
    status, _ = lead.send("GET", f"{BROKER}/v1/admin/apps/x%20%7C%20canceled_tasks%3D%5B{made_up}%5D")
    check("the lead calls an address that spells out a cancelled task: refused", 401, status)
    forged = search("token_revoked_access", "--agent-id", lead.id)
    check("the try is recorded once, with the made-up words in quotes", [
        f'revoked token used | path="/v1/admin/apps/x | canceled_tasks=[{made_up}]" | jti={token_id(lead.token)}'], [e["detail"] for e in forged])
    check("search by the made-up task", [], ids(search("token_revoked_access", "--task-id", made_up)))
    shown(forged)

    stop()
    start(restart=True)
    table("L7 [ACCEPTANCE]: after a broker restart", "Operator, the clerk",
          "The log is read days later. What could be found before a restart must be found after it.")
    check("search by the lead: what it gave", ids(mine), ids(search("delegation_created", "--agent-id", lead.id)))
    check("search by the cancelled task", ids(tried), ids(search("token_revoked_access", "--task-id", helper.task)))
    check("search by the made-up task", [], ids(search("token_revoked_access", "--task-id", made_up)))
    check("the clerk tries again: refused", 401, clerk.renew(held))
    check("search by the cancelled task finds both tries", [clerk.id, clerk.id],
          [e["agent_id"] for e in search("token_revoked_access", "--task-id", helper.task)])
    everything = json.dumps(awrit("audit", "events", "--limit", "1000")["events"])
    check("tokens in the log", 0, len(re.findall(r"eyJ[\w-]+\.", everything)))


def main():
    commit = subprocess.check_output(["env", "git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# What the audit log says about a hand-off: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its three agents, and an outside data service.  ")
    say("**What:** agents lend each other access to get work done. The operator reads in the log who lent what to whom, for which tasks and for how long, then cancels one task and looks for anyone who keeps trying.  ")
    say("**Why:** after an incident the log is all there is. If it leaves out who lent the access, or hides later tries under another task's name, the operator closes the case while someone is still at the door.  ")
    say(f"**How to run:** `uv run --no-project tests/delegation-log-entries/live.py {MODE}`  ")
    say("**Expected:** one entry for each hand-off, complete and found from either agent. A search for the cancelled task finds every later try at the broker, also after a restart. Every row PASS.  ")
    say("In the tables, 200 and 204 are the broker's codes for yes and 401 its code for refused. Times (`ttl`) are in seconds; 86400 is one day.  ")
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
    out = Path(os.environ.get("HANDOFF_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

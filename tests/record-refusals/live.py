"""Live test: a refusal is on the record, with who tried, which app and why.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/record-refusals/live.py container|binary

Starts its own broker (project row16refusals, port 18210) and its own outside
service (port 18212), writes evidence/<mode>.md and stops what it started. The
stopped container is left in place. No token, key or secret is written.
"""
import base64
import hashlib
import json
import os
import secrets
import sqlite3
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
PORT, SERVICE_PORT = 18210, 18212
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="refusals-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row16refusals"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
RESERVED = "admin and app permissions cannot be in an app's limit"
OUT, RESULTS, PROC = [], [], None
SENT = [SECRET]  # everything secret this run handles; none of it may be in the log


# ---- evidence -------------------------------------------------------------

def say(line=""):
    OUT.append(line)
    print(line, flush=True)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |".replace("\n", " "))


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


def shown(entries):
    say("\nThe entries as the operator reads them:\n\n```")
    for e in entries:
        say(f"{e['event_type']} [{e.get('outcome', '')}] by {e.get('agent_id') or '(nobody)'}: {e['detail']}")
    say("```")


# ---- the broker -----------------------------------------------------------

def call(url, body=None, headers=None, method="POST"):
    data = body if body is None or isinstance(body, bytes) else json.dumps(body).encode()
    req = urllib.request.Request(url, method=method, data=data,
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


def database(sql):
    """Straight to the database file, past the broker. Returns rows."""
    if MODE == "container":
        cid = subprocess.check_output([*COMPOSE, "ps", "-q", "broker"], env=ENV, text=True).strip()
        raw = subprocess.check_output(["docker", "exec", cid, "sqlite3", "-json", "/data/data.db", sql], text=True)
        return json.loads(raw or "[]")
    db = sqlite3.connect(WORK / "data.db")
    db.row_factory = sqlite3.Row
    with db:
        rows = [dict(r) for r in db.execute(sql)]
    db.close()
    return rows


def saved_log():
    return database("SELECT * FROM audit_events ORDER BY length(id), id")


def breaks(rows):
    """The auditor's own check: numbers in a row, each entry linked to the one before, fingerprints right."""
    bad, prev = 0, "0" * 64
    for i, r in enumerate(rows, 1):
        text = "|".join(str(r[k] or "") for k in ("prev_hash", "id", "timestamp", "event_type", "agent_id",
                                                  "task_id", "orch_id", "detail", "resource", "outcome"))
        text += f"|{r['deleg_depth'] or 0}|{r['deleg_chain_hash'] or ''}|{r['bytes_transferred'] or 0}"
        bad += not (r["id"] == f"evt-{i:06d}" and r["prev_hash"] == prev and r["hash"] == hashlib.sha256(text.encode()).hexdigest())
        prev = r["hash"]
    return bad


# ---- the outside service --------------------------------------------------

class Service(BaseHTTPRequestHandler):
    """A company's data service. It knows nothing about agents: it asks the broker."""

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


def events(*filters):
    """Every entry as the operator reads it, past the 1000-per-request cap."""
    found, total = [], 1
    while len(found) < total:
        page = awrit("audit", "events", *filters, "--limit", "1000", "--offset", str(len(found)))
        found, total = found + page["events"], page["total"]
    return found


def new_since(before):
    """What was added since the log held `before` entries, without the operator's own sign-ins."""
    return [e for e in events()[before:] if e["event_type"] != "admin_auth"]


def facts(e):
    return [e["event_type"], e.get("outcome"), e.get("agent_id", ""), e["detail"]]


class App:
    def __init__(self, name):
        reg = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*,write:data:*")
        self.id = reg["app_id"]
        status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
        check(f"{name} signs in", 200, status)
        self.token = auth.get("access_token", "")
        SENT.extend([reg["client_secret"], self.token])

    def ask(self, body):
        return call(BROKER + "/v1/app/launch-tokens", body, {"Authorization": f"Bearer {self.token}"})

    def invite(self):
        _, lt = self.ask({"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300,
                          "orch_id": "ops", "task_id": f"task-{RUN}"})
        SENT.append(lt.get("launch_token", "no launch token"))
        return lt.get("launch_token", "")


class Agent:
    """An agent with its own key. sign_up can send something other than it should."""

    def __init__(self):
        self.key, self.token = WORK / f"{secrets.token_hex(4)}.key", ""

    def sign_up(self, launch_token, **instead):
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        body = {"launch_token": launch_token, "nonce": ch["nonce"], **sig, "requested_scope": ["read:data:x"], **instead}
        status, reg = call(BROKER + "/v1/register", body)
        self.token = reg.get("access_token", "")
        if self.token:
            SENT.append(self.token)
        return status, reg

    def served(self):
        f = WORK / f"{secrets.token_hex(4)}.token"
        f.write_text(self.token)
        f.chmod(0o600)
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", "GET", SERVICE + "/data", str(f)],
                                        text=True).strip()
        f.unlink()
        status, _ = call(SERVICE + "/data", headers={"Authorization": f"DPoP {self.token}", "DPoP": proof}, method="GET")
        return {200: "served", 401: "refused"}.get(status, f"HTTP {status}")


# ---- the stories ----------------------------------------------------------

def stories():
    table("R1 [PRECONDITION]: two apps that work", "Operator, two apps and their agents, an outside service",
          "Nothing below means anything unless ordinary work succeeds first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    before = len(events())
    billing, shipping = App("billing"), App("shipping")
    for name, app in (("billing", billing), ("shipping", shipping)):
        agent = Agent()
        check(f"{name}'s agent signs up", 200, agent.sign_up(app.invite())[0])
        check(f"outside service serves {name}'s agent", "served", agent.served())
    check("refusals on the record", 0, sum(e.get("outcome") == "denied" for e in new_since(before)))

    table("R2 [ACCEPTANCE]: the operator's new app is refused", "Operator",
          "Someone tries to create an app with the operator's own powers. If that leaves no trace, nobody ever asks who it was.")
    before = len(events())
    tries = [
        ("an operator permission", [f"greedy-{RUN}", "read:data:*,admin:revoke:*"], RESERVED, f"{RESERVED} scopes=[read:data:* admin:revoke:*]"),
        ("a malformed permission", [f"secret-vault-{RUN}", "readdata"], "invalid scope format", "invalid scope format scopes=[readdata]"),
        ("a bad name", ["Bad Name outcome=success", "read:data:*"], "invalid app name", "invalid app name"),
        ("a bad lifetime", [f"brief-{RUN}", "read:data:*", "--token-ttl", "5"], "invalid token TTL", "token_ttl 5 is not between 60 and 86400 seconds"),
    ]
    want = []
    for label, (name, scopes, *more), said, reason in tries:
        failed, text = awrit_refused("app", "register", "--name", name, "--scopes", scopes, *more)
        check(f"{label}: awrit says why", True, failed and "400" in text and said in text)
        written = json.dumps(name) if " " in name else name
        want.append(["app_registration_denied", "denied", "admin", f"app={written} created_by=admin reason={reason}"])
    new = new_since(before)
    check("entries, one for each try", 4, len(new))
    for (label, *_), wanted, got in zip(tries, want, new):
        check(f"{label}: the entry", wanted, facts(got))
    check("awrit finds them by type", True, len(events("--event-type", "app_registration_denied")) >= 4)
    shown(new)

    table("R3 [ACCEPTANCE]: the operator's change to an app is refused", "Operator",
          "Widening an app's limit is how it would gain power it should not have. A refused try must be visible.")
    before = len(events())
    tries = [
        ("an app permission", billing.id, ["--scopes", "app:launch-tokens:*"], "400", f"{RESERVED} scopes=[app:launch-tokens:*]"),
        ("a malformed permission", billing.id, ["--scopes", "readdata"], "400", "invalid scope format scopes=[readdata]"),
        ("a bad lifetime", billing.id, ["--token-ttl", "5"], "400", "token_ttl 5 is not between 60 and 86400 seconds"),
        ("an app that does not exist", "app-ghost-000000", ["--scopes", "read:data:*"], "404", "app not found"),
    ]
    for label, app_id, args, code, _ in tries:
        failed, text = awrit_refused("app", "update", "--id", app_id, *args)
        check(f"{label}: awrit fails with {code}", True, failed and code in text)
    new = new_since(before)
    check("entries, one for each try", 4, len(new))
    for (label, app_id, _, _, reason), got in zip(tries, new):
        check(f"{label}: the entry", ["app_update_denied", "denied", "admin", f"app_id={app_id} updated_by=admin reason={reason}"], facts(got))
    check("billing's limit is unchanged", ["read:data:*", "write:data:*"], awrit("app", "get", billing.id)["scopes"])
    shown(new)

    table("R4 [ACCEPTANCE]: agents are refused at sign-up", "Agents of both apps; operator reading the log",
          "When an agent reaches for too much, the first question is whose agent it is.")
    before = len(events())
    zeros = lambda n: base64.b64encode(bytes(n)).decode()
    tries = [
        ("too much access", billing, {"requested_scope": ["write:data:x"]}, 403, "scope violation: requested [write:data:x] exceeds allowed [read:data:*]"),
        ("an operator permission", shipping, {"requested_scope": ["admin:revoke:*"]}, 403, "scope violation: requested [admin:revoke:*] exceeds allowed [read:data:*]"),
        ("another task's name", billing, {"task_id": "someone-elses"}, 403, "agent sent an orch_id or task_id that differs from the launch token"),
        ("a missing field", shipping, {"requested_scope": []}, 400, "required field missing"),
        ("a made-up nonce", billing, {"nonce": "00" * 32}, 401, "nonce not accepted"),
        ("a key of the wrong size", shipping, {"public_key": zeros(5)}, 401, "public key not accepted"),
        ("a wrong signature", billing, {"signature": zeros(64)}, 401, "signature not accepted"),
    ]
    invitation = {app.id: app.invite() for app in (billing, shipping)}
    for label, app, instead, code, _ in tries:
        check(f"{label}: refused", code, Agent().sign_up(invitation[app.id], **instead)[0])
    late = Agent()
    again = late.sign_up(invitation[billing.id])[0]  # within the invitation's 30 seconds; checked in R5
    new = [e for e in new_since(before) if e.get("outcome") == "denied"]
    check("entries, one for each try", 7, len(new))
    for (label, app, _, _, reason), got in zip(tries, new):
        check(f"{label}: the entry", ["registration_policy_violation", "denied", f"app:{app.id}", f"{reason} app_id={app.id}"], facts(got))
        check(f"{label}: the task", f"task-{RUN}", got.get("task_id"))
    for name, app, count in (("billing", billing, 4), ("shipping", shipping, 3)):
        check(f"the operator asks for {name}'s refusals", [count, {f"app:{app.id}"}],
              [len(found := events("--agent-id", f"app:{app.id}", "--outcome", "denied")), {e["agent_id"] for e in found}])
    shown(new)

    table("R5 [ACCEPTANCE]: the invitation still works", "Billing's agent, an outside service",
          "Recording a refusal must not cost an honest agent its one invitation.")
    check("billing's agent asks again, correctly, with the same invitation", 200, again)
    check("the outside service serves it", "served", late.served())

    table("R6 [ACCEPTANCE]: an app is refused an invitation", "Two apps; operator reading the log",
          "An app the broker has no record of, holding a working token, is a sign that something was tampered with.")
    before = len(events())
    lost = App("lost")
    database(f"DELETE FROM apps WHERE app_id = '{lost.id}'")
    good = {"agent_name": "worker", "allowed_scope": ["read:data:*"], "orch_id": "ops", "task_id": "t"}
    status, body = billing.ask(b'{"agent_name": "HUNTER2')
    check("a broken request: the answer is unchanged", [400, "malformed JSON body"], [status, body.get("detail")])
    status, body = lost.ask(good)
    check("an app without a record: the answer is unchanged", [403, "app not found"], [status, body.get("detail")])
    new = [e for e in new_since(before) if e.get("outcome") == "denied"]
    check("entries, one for each try", 2, len(new))
    for label, app, reason, got in zip(("a broken request", "an app without a record"), (billing, lost),
                                       ("malformed JSON body", "app not found"), new):
        check(f"{label}: the entry", ["launch_token_denied", "denied", f"app:{app.id}",
                                      f"launch token denied for caller=app:{app.id} reason={reason}"], facts(got))
    shown(new)

    table("R7 [ACCEPTANCE]: a stranger's made-up sign-ups leave no entry", "A stranger without any credential",
          "The log should hold refusals of people and apps the broker can name.")
    before = len(events())
    check("made-up launch tokens refused, of 20", 20, sum(Agent().sign_up(secrets.token_hex(32))[0] == 401 for _ in range(20)))
    check("made-up launch token with a field missing", 400, Agent().sign_up(secrets.token_hex(32), requested_scope=[])[0])
    check("a broken sign-up", 400, call(BROKER + "/v1/register", b"{")[0])
    check("entries added by all of these", 0, len(new_since(before)))
    check("a new app without signing in", 401, call(BROKER + "/v1/admin/apps", {"name": "x", "scopes": ["admin:revoke:*"]})[0])
    check("that leaves only the entry the sign-in check always wrote", ["token_auth_failed"], [e["event_type"] for e in new_since(before)])

    table("R8 [ACCEPTANCE]: after a restart, and nothing secret", "Operator restarts; auditor reads the database",
          "A record that is lost or altered proves nothing, and one that holds a key is a leak.")
    kept = [facts(e) for e in events() if e.get("outcome") == "denied" and e["event_type"] != "admin_auth_failed"]
    stop()
    start(restart=True)
    check("refusals still there, same text", True, [facts(e) for e in events() if e.get("outcome") == "denied" and e["event_type"] != "admin_auth_failed"] == kept)
    check("refusals from this run, at least", True, len(kept) >= 17)
    rows = saved_log()
    check("auditor: breaks in the saved log", 0, breaks(rows))
    text = json.dumps(rows)
    check("secrets handled in this run", True, len(SENT) > 10 and all(len(s) > 20 for s in SENT))
    check("of those, found in the saved log", 0, sum(s in text for s in SENT))
    check("text of the broken request found in the saved log", False, "HUNTER2" in text)


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Refusals are recorded, with a name: live test, {MODE} mode\n")
    say("**Who:** an operator, three applications and their agents, an outside data service, and a stranger.  ")
    say("**What:** each of them asks for something the broker must refuse. The operator then reads the audit log to find out who tried, which application it was and why it was refused.  ")
    say("**Why:** someone who tries to give an application the operator's powers, or an agent that reaches for too much, is an early warning. If the log is silent, or says only that somebody was refused, the warning is lost and nobody knows whom to ask.  ")
    say(f"**How to run:** `uv run --no-project tests/record-refusals/live.py {MODE}`  ")
    say("**Expected:** every refusal by someone the broker can name leaves exactly one entry with the name, the application and the reason. A stranger's made-up sign-ups leave none. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes, 400 for an incomplete or wrong request, 401 for refused, 403 for not allowed and 404 for unknown.  ")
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
    out = Path(os.environ.get("REFUSALS_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

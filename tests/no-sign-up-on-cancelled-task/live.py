"""Live test: agents cannot sign up on a task the operator cancelled.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/no-sign-up-on-cancelled-task/live.py container|binary

Starts its own broker (project row91signup, port 18291) and its own outside
service (port 18293), writes evidence/<mode>.md and stops what it started. The
stopped container is left in place. No token, key or secret is written.
"""
import hashlib
import json
import os
import re
import secrets
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT, SERVICE_PORT = 18291, 18293
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="nosignup-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row91signup"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
SCOPE = "read:data:x"
TASK = f"invoices-{RUN}"  # both apps picked this name
REASON = "the launch token's task or the app that created it has been revoked"
REFUSED = [403, "forbidden", REASON, "no token"]
AGENTS, AT_ONCE = 40, 8  # agents on each task in C6, and how many sign up at the same moment
ENOUGH, MOST_ROUNDS = 50, 60  # C6 cancels tasks until this many agents got in and were refused, or gives up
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


# ---- the broker -----------------------------------------------------------

def call(url, body=None, headers=None, method="POST"):
    data = None if body is None else json.dumps(body).encode()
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


def saved_log():
    """The log straight from the database file, past the broker."""
    sql = "SELECT * FROM audit_events ORDER BY length(id), id"
    if MODE == "container":
        cid = subprocess.check_output([*COMPOSE, "ps", "-q", "broker"], env=ENV, text=True).strip()
        raw = subprocess.check_output(["docker", "exec", cid, "sqlite3", "-json", "/data/data.db", sql], text=True)
        return json.loads(raw or "[]")
    db = sqlite3.connect(WORK / "data.db")
    db.row_factory = sqlite3.Row
    rows = [dict(r) for r in db.execute(sql)]
    db.close()
    return rows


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


def counters():
    """The broker's public counters: sign-ups that worked, that failed, and agent tokens made."""
    with urllib.request.urlopen(BROKER + "/v1/metrics", timeout=10) as r:
        text = r.read().decode()

    def read(name):
        found = re.search(rf"^{re.escape(name)} (\S+)$", text, re.M)
        return int(float(found.group(1))) if found else 0
    return [read('agentwrit_registrations_total{status="success"}'), read('agentwrit_registrations_total{status="failure"}'),
            read(f'agentwrit_tokens_issued_total{{scope="{SCOPE}"}}')]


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


def events(*filters):
    return awrit("audit", "events", *filters, "--limit", "1000")["events"]


def cancel(app, task):
    return ["revoke", "--level", "task", "--app", app.id, "--target", task]


class App:
    def __init__(self, name):
        reg = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*")
        self.id = reg["app_id"]
        self.status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
        self.token = auth.get("access_token", "")
        SENT.extend([reg["client_secret"], self.token])

    def invite(self, task):
        status, lt = call(BROKER + "/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300,
                                                             "orch_id": "ops", "task_id": task},
                          {"Authorization": f"Bearer {self.token}"})
        assert status == 201, f"no invitation: {status}"
        SENT.append(lt["launch_token"])
        return lt["launch_token"]


class Agent:
    """An invited agent with its own key. It prepares its request first, so that the operator can act before it is sent."""

    def __init__(self, app, task):
        self.key, self.token, self.id = WORK / f"{secrets.token_hex(6)}.key", "", ""
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        self.request = {"launch_token": app.invite(task), "nonce": ch["nonce"], **sig, "requested_scope": [SCOPE]}

    def sign_up(self):
        self.status, answer = call(BROKER + "/v1/register", self.request)
        self.token, self.id = answer.get("access_token", ""), answer.get("agent_id", "")
        if self.token:
            SENT.append(self.token)
        self.answer = [self.status, answer.get("error_code"), answer.get("detail"), "a token" if self.token else "no token"]
        return self.status

    def refused(self):
        """Signs up and gives the whole answer."""
        self.sign_up()
        return self.answer

    def served(self):
        f = WORK / f"{secrets.token_hex(6)}.token"
        f.write_text(self.token)
        f.chmod(0o600)
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", "GET", SERVICE + "/data", str(f)],
                                        text=True).strip()
        f.unlink()
        status, _ = call(SERVICE + "/data", headers={"Authorization": f"DPoP {self.token}", "DPoP": proof}, method="GET")
        return {200: "served", 401: "refused"}.get(status, f"HTTP {status}")


def everyone(do, people):
    with ThreadPoolExecutor(AT_ONCE) as pool:
        return list(pool.map(do, people))


# ---- the stories ----------------------------------------------------------

def carry_on(billing, shipping):
    for label, app, task in (("shipping, same task name", shipping, TASK), ("billing, another task", billing, f"payroll-{RUN}")):
        agent = Agent(app, task)
        check(f"{label}: a new agent signs up", 200, agent.sign_up())
        check(f"{label}: the outside service serves it", "served", agent.served())


def rush(app):
    """The operator cancels one task after another, each while its agents are signing up, until enough got in and were refused."""
    timed = time.time()
    awrit("app", "list")
    wait = time.time() - timed  # the command signs in before it acts, so the agents are sent a little later
    got_in, refused, other, late = [], [], 0, 0
    counted, logged, named = [0, 0, 0], [0, 0, 0], True
    rounds = 0
    while rounds < MOST_ROUNDS and min(len(got_in), len(refused)) < ENOUGH:
        rounds += 1
        task = f"rush-{rounds}-{RUN}"
        agents = everyone(lambda _: Agent(app, task), range(AGENTS))
        before = counters()
        command = subprocess.Popen(["./bin/awrit", *cancel(app, task), "--json"], env=ENV, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        time.sleep(wait)
        everyone(Agent.sign_up, agents)
        command.communicate(timeout=20)
        assert command.returncode == 0, "the operator's command failed"
        counted = [c + now - then for c, now, then in zip(counted, counters(), before)]
        mine_in, mine_out = [a for a in agents if a.status == 200], [a for a in agents if a.answer == REFUSED]
        got_in, refused, other = got_in + mine_in, refused + mine_out, other + AGENTS - len(mine_in) - len(mine_out)
        # Fast or slow, the next round is sent closer to the moment the cancel acts.
        wait = max(0.0, wait + (0.01 if len(mine_in) > len(mine_out) else -0.01))
        mine = events("--task-id", task)
        of = lambda kind: [e for e in mine if e["event_type"] == kind]
        logged = [a + len(of(kind)) for a, kind in zip(logged, ("agent_registered", "token_issued", "registration_policy_violation"))]
        named = named and {e["agent_id"] for e in of("agent_registered") + of("token_issued")} == {a.id for a in mine_in}
        # Asking again tells which check refused: the last one comes after the invitation is used up.
        late += sum(everyone(lambda a: a.refused()[2] == "launch token: launch token already consumed", mine_out))
    say(f"| tasks cancelled, with {AGENTS} agents each | (any) | {rounds} | |")
    say(f"| agents that got in just before | (any) | {len(got_in)} | |")
    say(f"| agents refused with the sentence above | (any) | {len(refused)} | |")
    say(f"| of those, refused after their invitation was used up | (any) | {late} | |")
    enough = min(len(got_in), len(refused)) >= ENOUGH
    check(f"both sides have at least {ENOUGH} agents", "enough", "enough" if enough else
          f"gave up after {rounds} tasks: {len(got_in)} got in, {len(refused)} were refused. Either the cancel refuses nobody, or no cancel landed during the sign-ups")
    check("agents that got any other answer", 0, other)
    check("agents that got in, refused by the outside service", len(got_in), sum(a == "refused" for a in everyone(Agent.served, got_in)))
    check("log: agent_registered, token_issued and refusals", [len(got_in), len(got_in), len(refused)], logged)
    check("log: the successes name exactly the agents that got in", True, named)
    check("counters: sign-ups that worked, that failed, tokens made", [len(got_in), len(refused), len(got_in)], counted)
    return got_in


def stories():
    table("C1 [PRECONDITION]: two apps that picked the same task name", "Operator, two apps and their agents, an outside service",
          "Nothing below means anything unless ordinary work succeeds first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    billing, shipping = App("billing"), App("shipping")
    check("both apps sign in", [200, 200], [billing.status, shipping.status])
    first = {"billing": Agent(billing, TASK), "shipping": Agent(shipping, TASK)}
    for name, agent in first.items():
        check(f"{name}'s agent signs up", 200, agent.sign_up())
        check(f"the outside service serves it", "served", agent.served())

    table("C2 [ACCEPTANCE]: the task is cancelled before an invited agent signs up", "Operator, then an agent billing had already invited",
          "If the agent is told yes, the app counts on a worker that can do nothing, and nobody can see why.")
    invited, before = Agent(billing, TASK), counters()
    check("the operator cancels billing's task", True, awrit(*cancel(billing, TASK))["revoked"])
    check("the agent signs up: refused, and told why", REFUSED, invited.refused())
    check("it tries again: same answer, so its invitation was not used up", REFUSED, invited.refused())
    check("counters: sign-ups that worked, that failed, tokens made", [0, 2, 0], [n - b for n, b in zip(counters(), before)])
    check("billing's first agent, refused by the outside service", "refused", first["billing"].served())

    table("C3 [ACCEPTANCE]: an agent invited after the cancel", "Billing and a new agent",
          "An app that was not told about the cancel keeps inviting agents. Each of them must learn the reason.")
    check("a new agent signs up: refused, and told why", REFUSED, Agent(billing, TASK).refused())

    table("C4 [ACCEPTANCE]: everyone else carries on", "Shipping, and billing's other work",
          "Stopping one app's task must not stop another team that happens to use the same name.")
    carry_on(billing, shipping)

    stop()
    start(restart=True)
    table("C5 [ACCEPTANCE]: after a broker restart", "New agents of both apps",
          "A cancel that is forgotten at the next restart is not a cancel.")
    check("billing, cancelled task: a new agent is refused and told why", REFUSED, Agent(billing, TASK).refused())
    carry_on(billing, shipping)

    table("C6 [ACCEPTANCE]: tasks are cancelled while their agents are signing up", "Operator, billing's agents, an outside service",
          "In an emergency both happen at the same moment. Whoever slips in must still be stopped, and the log must say who did.")
    slipped_in = rush(billing)

    table("C7 [ACCEPTANCE]: a whole app is cancelled, or removed", "Operator, and invited agents of two more apps",
          "The reason has to be true in each case, and what callers already rely on must not change.")
    paused, leaving = App("paused"), App("leaving")
    of_paused, of_leaving = Agent(paused, TASK), Agent(leaving, TASK)
    awrit("revoke", "--level", "agent", "--target", f"app:{paused.id}")
    check("app cancelled: its agent is refused and told why", REFUSED, of_paused.refused())
    awrit("app", "remove", "--id", leaving.id)
    check("app removed: its agent gets the answer it always got",
          [401, "unauthorized", "launch token: the app that created it was removed", "no token"], of_leaving.refused())

    table("C8 [ACCEPTANCE]: the record", "Operator reading the log; auditor reading the database",
          "After an incident someone will ask who still tried to work on the cancelled task.")
    refusals = [e for e in events("--task-id", TASK, "--event-type", "registration_policy_violation") if e["agent_id"] == f"app:{billing.id}"]
    check("searching for the cancelled task finds billing's refused sign-ups (C2 twice, C3, C5)", 4, len(refusals))
    check("each says denied and gives the reason and the app", [["denied", f"{REASON} app_id={billing.id}"]],
          [list(x) for x in {(e["outcome"], e["detail"]) for e in refusals}])
    rows = saved_log()
    check("auditor: breaks in the saved log", 0, breaks(rows))
    text = json.dumps(rows)
    check("secrets handled in this run, more than 100", True, len(SENT) > 100 and all(len(s) > 20 for s in SENT))
    check("of those, found in the saved log", 0, sum(s in text for s in SENT))
    check("agents that slipped in during C6, still refused by the outside service", len(slipped_in),
          sum(a == "refused" for a in everyone(Agent.served, slipped_in)))
    say("\nThe cancel and the first refusal, as the operator reads them:\n\n```")
    cancels = [e for e in events("--event-type", "token_revoked") if f"target={TASK} app_id={billing.id}" in e["detail"]]
    for e in cancels + refusals[:1]:
        say(f"{e['event_type']} [{e['outcome']}] by {e.get('agent_id') or '(nobody)'}, task {e.get('task_id') or '(none)'}: {e['detail']}")
    say("```")


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# No sign-up on a cancelled task: live test, {MODE} mode\n")
    say("**Who:** an operator, applications and their agents, and an outside data service.  ")
    say("**What:** the operator cancels a task of one application. New agents then try to sign up on it, before and after a restart, and also at the very moment of the cancel. Another application has a task of the same name.  ")
    say("**Why:** before this change the broker said yes to such an agent and gave it a pass that never worked. The application believed a worker had started, and nothing told it why the work was not done.  ")
    say(f"**How to run:** `uv run --no-project tests/no-sign-up-on-cancelled-task/live.py {MODE}`  ")
    say("**Expected:** every agent of the cancelled task is turned away and told the reason, the other application notices nothing, and the log shows who was turned away. Every row with an expected value PASS.  ")
    say("In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    ThreadingHTTPServer.request_queue_size = 64  # the default, 5, turns away callers that come together
    service = ThreadingHTTPServer(("127.0.0.1", SERVICE_PORT), Service)
    threading.Thread(target=service.serve_forever, daemon=True).start()
    try:
        start()
        stories()
    finally:
        stop()
        service.shutdown()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("NOSIGNUP_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

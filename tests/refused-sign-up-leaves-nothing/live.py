"""Live test: agents sign up while the operator removes or limits their app.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/refused-sign-up-leaves-nothing/live.py container|binary

Starts its own broker (project row79refused, port 18279) and its own outside
service (port 18281), writes evidence/<mode>.md and stops what it started. The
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
PORT, SERVICE_PORT = 18279, 18281
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="refused-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row79refused"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
SCOPE = "write:data:x"  # what every agent asks for; the operator takes it away
AGENTS, AT_ONCE = 60, 8  # agents per app, and how many sign up at the same moment
APPS, ENOUGH, MOST_APPS = 20, 50, 60  # at least so many apps, on until this many agents got in and were refused, or give up
LIFETIME = 1800  # seconds an agent's token is good: longer than the longest run, so none ends by itself
STEP, FARTHEST = 0.01, 5.0  # seconds: how finely the moment is moved, and how far at most (invitations last 30)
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


def fingerprint(r):
    """The hash rule in docs/concepts.md, for a database row."""
    text = "agentwrit-audit-v2\n"
    for name in sorted(r):
        value = str(r[name] or "")
        if name != "hash" and value:
            text += f"{name}:{len(value.encode())}:{value}\n"
    return hashlib.sha256(text.encode()).hexdigest()


def breaks(rows):
    """The auditor's own check: numbers in a row, each entry linked to the one before, fingerprints right."""
    bad, prev = 0, "0" * 64
    for i, r in enumerate(rows, 1):
        bad += not (r["id"] == f"evt-{i:06d}" and r["prev_hash"] == prev and r["hash"] == fingerprint(r))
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


def added(before):
    return [now - then for now, then in zip(counters(), before)]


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


def events(*filters):
    """Every entry as the operator reads it, past the 1000-per-request cap."""
    found, total = [], 1
    while len(found) < total:
        page = awrit("audit", "events", *filters, "--limit", "1000", "--offset", str(len(found)))
        found, total = found + page["events"], page["total"]
    return found


class App:
    def __init__(self, name):
        reg = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*,write:data:*")
        self.id, self.task = reg["app_id"], f"{name}-{RUN}"
        status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
        assert status == 200, f"{name} could not sign in: {status}"
        self.token = auth["access_token"]
        SENT.extend([reg["client_secret"], self.token])

    def invite(self, scope):
        _, lt = call(BROKER + "/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": [scope], "max_ttl": LIFETIME,
                                                        "orch_id": "ops", "task_id": self.task},
                     {"Authorization": f"Bearer {self.token}"})
        SENT.append(lt["launch_token"])
        return lt["launch_token"]


class Agent:
    """An agent with its own key. It prepares its request first, so that many can be sent at one moment."""

    def __init__(self, app, scope=SCOPE):
        self.key, self.token, self.id = WORK / f"{secrets.token_hex(6)}.key", "", ""
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        self.request = {"launch_token": app.invite(scope), "nonce": ch["nonce"], **sig, "requested_scope": [scope]}

    def sign_up(self):
        self.status, self.answer = call(BROKER + "/v1/register", self.request)
        self.token, self.id = self.answer.get("access_token", ""), self.answer.get("agent_id", "")
        if self.token:
            SENT.append(self.token)
        return self.status

    def invitation_used(self):
        """Asks again with the same invitation. The broker says so if it was already used."""
        return call(BROKER + "/v1/register", self.request)[1].get("detail") == USED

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


# ---- agents sign up while the operator acts -------------------------------

class Moment:
    """When to send the agents, in seconds after the operator's command starts; below zero, before it.

    How long the command takes to act depends on the machine and on what else runs there, so every
    app corrects the guess for the next one. While whole crowds land on one side the step doubles;
    once one lands on the other side, the moment lies in between and the step halves.
    """

    def __init__(self, guess):
        self.wait, self.step, self.side, self.passed = guess, STEP, 0, False

    def learn(self, got_in, refused):
        side = 1 if got_in > refused else -1  # too many got in: send the agents later
        if got_in and refused:
            self.step, self.passed = STEP, False
        elif self.side:
            self.passed = self.passed or side != self.side
            self.step *= 0.5 if self.passed else 2
            if self.step < STEP:  # not in between after all: the machine got faster or slower
                self.step, self.passed = STEP, False
        self.side = side
        self.wait = max(-FARTHEST, min(FARTHEST, self.wait + side * self.step))


class Sum:
    """What happened over all apps of one story."""

    def __init__(self):
        self.apps, self.got_in, self.refused, self.late, self.after, self.other = [], [], [], 0, 0, 0
        self.registered = self.issued = self.denied = self.strangers = 0
        self.texts, self.answers, self.counted, self.sample = set(), set(), [0, 0, 0], []

    def enough(self):
        """Agents on both sides, and at least one app where the change came while its agents were signing up."""
        return min(len(self.got_in), len(self.refused)) >= ENOUGH and bool(self.sample)


def rush(name, operator_does, entry, moment):
    """New apps, one after another. Each has AGENTS agents signing up while the operator's command runs."""
    total = Sum()
    while len(total.apps) < APPS or (len(total.apps) < MOST_APPS and not total.enough()):
        app = App(f"{name}-{len(total.apps)}")
        agents = everyone(lambda _: Agent(app), range(AGENTS))
        before = counters()
        with ThreadPoolExecutor(1) as crowd:
            sent = crowd.submit(lambda: (time.sleep(max(0.0, moment.wait)), everyone(Agent.sign_up, agents)))
            time.sleep(max(0.0, -moment.wait))
            command = subprocess.Popen(["./bin/awrit", *operator_does(app), "--json"], env=ENV, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
            sent.result()
        command.communicate(timeout=20)
        assert command.returncode == 0, "the operator's command failed"

        # Read everything before asking again below, because that adds entries.
        counted = added(before)
        mine = [e for e in events("--task-id", app.task) if e["event_type"] != "launch_token_issued"]
        got_in, refused = [a for a in agents if a.status == 200], [a for a in agents if a.status in (401, 403)]
        print(f"  app {len(total.apps) + 1}: agents sent at {moment.wait:+.2f} s, {len(got_in)} got in, {len(refused)} refused", flush=True)
        moment.learn(len(got_in), len(refused))
        kinds = lambda t: [e for e in mine if e["event_type"] == t]
        denied = [e for e in kinds("registration_policy_violation") if e["agent_id"] == f"app:{app.id}"]
        known = {a.id for a in got_in}
        total.counted = [a + b for a, b in zip(total.counted, counted)]
        total.registered += len(kinds("agent_registered"))
        total.issued += len(kinds("token_issued"))
        total.denied += len(denied)
        total.strangers += sum(e["agent_id"] not in known for e in mine if e not in denied)
        total.texts |= {e["detail"].replace(app.id, "<app>") for e in denied}
        total.answers |= {(a.status, a.answer.get("detail")) for a in refused}
        number = lambda e: int(e["id"].removeprefix("evt-"))
        change = next(e for e in events("--event-type", entry) if f"app_id={app.id} " in e["detail"])
        total.after += sum(number(e) > number(change) for e in kinds("token_issued"))
        late = sum(everyone(Agent.invitation_used, refused))
        if len(got_in) > 1 and len(refused) > 1 and not total.sample:
            last = max(i for i, e in enumerate(mine) if e.get("outcome") == "success")
            total.sample = sorted([*mine[last - 1:last + 3], change], key=number)
        total.apps.append(app)
        total.got_in += got_in
        total.refused += refused
        total.other += len(agents) - len(got_in) - len(refused)
        total.late += late
    return total


def adds_up(t, answer, text):
    say(f"| apps used, with {AGENTS} agents each | (any) | {len(t.apps)} | |")
    say(f"| agents that got in just before | (any) | {len(t.got_in)} | |")
    say(f"| of those, with an entry logged after the operator's change | (any) | {t.after} | |")
    say(f"| agents refused | (any) | {len(t.refused)} | |")
    say(f"| of those, refused after their invitation was used up | (any) | {t.late} | |")
    check(f"at least {ENOUGH} agents on each side", "enough", "enough" if t.enough() else
          f"gave up after {len(t.apps)} apps: {len(t.got_in)} got in, {len(t.refused)} were refused. Either the change refuses nobody, or it never came while an app's agents were signing up")
    check("agents that got any other answer", 0, t.other)
    check("the answer to a refused agent", [answer], sorted(t.answers))
    check("log: agent_registered entries, one for each agent that got in", len(t.got_in), t.registered)
    check("log: token_issued entries, one for each agent that got in", len(t.got_in), t.issued)
    check("log: success entries for agents nobody has", 0, t.strangers)
    check("log: refusals that name the app, one for each refused agent", len(t.refused), t.denied)
    check("log: the text of a refusal", [text], sorted(t.texts))
    check("counters: sign-ups that worked, that failed, tokens made", [len(t.got_in), len(t.refused), len(t.got_in)], t.counted)


def shown(t):
    say("\nFrom one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:\n\n```")
    for e in t.sample:
        say(f"{e['event_type']} [{e.get('outcome', '')}] by {e.get('agent_id') or '(nobody)'}: {e['detail']}")
    say("```")


USED = ""  # what the broker says about an invitation that was already used; learned in S1


def stories():
    global USED
    table("S1 [PRECONDITION]: an app and an agent that work", "Operator, an app and its agent, an outside service",
          "Nothing below means anything unless ordinary work succeeds first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    steady = App("steady")
    agent, before = Agent(steady), counters()
    check("the agent signs up", 200, agent.sign_up())
    counted = added(before)
    check("the outside service serves it", "served", agent.served())
    first = agent.answer
    USED = call(BROKER + "/v1/register", agent.request)[1].get("detail")
    check("its invitation works once only", True, bool(USED))

    table("S2 [ACCEPTANCE]: a sign-up that succeeds leaves what it always left", "Agent; operator reading the log",
          "The fix must not cost the operator the record of the agents that really came in.")
    mine = [e for e in events("--task-id", steady.task) if e["event_type"] in ("agent_registered", "token_issued")]
    texts = [re.sub(r"(jti|sid)=[0-9a-f]{32}", r"\1=<id>", e["detail"]) for e in mine]
    check("the entries, in order", ["agent_registered", "token_issued"], [e["event_type"] for e in mine])
    check("both name the agent and say success", [[first["agent_id"], "success"]] * 2, [[e["agent_id"], e["outcome"]] for e in mine])
    check("their text", [f"Agent registered with scope [{SCOPE}] app_id={steady.id}",
                         f"Token issued, jti=<id>, ttl={LIFETIME}, sid=<id> app_id={steady.id}"], texts)
    check("counters: sign-ups that worked, that failed, tokens made", [1, 0, 1], counted)

    timed = time.time()
    awrit("app", "list")
    # Only the first guess. REFUSED_FIRST_WAIT sets a bad one, to see the test find its way back.
    guess = float(os.environ.get("REFUSED_FIRST_WAIT") or time.time() - timed)

    table("S3 [ACCEPTANCE]: an app is removed while its agents are signing up", "Operator, apps and their agents",
          "In an emergency the operator reads the log to see who came in. An agent that was refused but is logged as a success sends them after somebody who does not exist.")
    removed = rush("leaving", lambda app: ["app", "remove", "--id", app.id], "app_deregistered", Moment(guess))
    adds_up(removed, (401, "launch token: the app that created it was removed"), "launch token of a removed app app_id=<app>")
    shown(removed)

    table("S4 [ACCEPTANCE]: agents that got in just before are stopped", "Agents of the removed apps, an outside service",
          "An app is removed because it is no longer trusted. No agent of it may keep working because it was quick.")
    check("agents that got in, refused by the outside service", len(removed.got_in),
          sum(answer == "refused" for answer in everyone(Agent.served, removed.got_in)))

    table("S5 [ACCEPTANCE]: a permission is taken away while agents are signing up with it", "Operator, apps and their agents, an outside service",
          "The operator takes writing away from an app. The log has to show exactly which agents can still write.")
    narrowed = rush("limited", lambda app: ["app", "update", "--id", app.id, "--scopes", "read:data:*"], "app_updated", Moment(guess))
    adds_up(narrowed, (403, "requested scope exceeds allowed scope"),
            f"scope violation: requested [{SCOPE}] exceeds the app's current limit [read:data:*] app_id=<app>")
    check("agents that got in just before keep working, like all running agents", len(narrowed.got_in),
          sum(answer == "served" for answer in everyone(Agent.served, narrowed.got_in)))
    within = Agent(narrowed.apps[-1], "read:data:x")
    check("an agent signs up within the new limit", 200, within.sign_up())
    check("the outside service serves it", "served", within.served())
    shown(narrowed)

    table("S6 [ACCEPTANCE]: after a restart, and nothing secret", "Operator restarts; auditor reads the database",
          "A record that is lost or altered proves nothing, and one that holds a key is a leak.")
    kept = [[e["id"], e["detail"]] for e in events()]
    stop()
    start(restart=True)
    check("every entry still there, same text", True, [[e["id"], e["detail"]] for e in events()][:len(kept)] == kept)
    check("agents of the removed apps, still refused", len(removed.got_in),
          sum(answer == "refused" for answer in everyone(Agent.served, removed.got_in)))
    check("the first agent, still served", "served", agent.served())
    rows = saved_log()
    check("auditor: breaks in the saved log", 0, breaks(rows))
    text = json.dumps(rows)
    check("secrets handled in this run, more than 100", True, len(SENT) > 100 and all(len(s) > 20 for s in SENT))
    check("of those, found in the saved log", 0, sum(s in text for s in SENT))


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# A refused sign-up leaves nothing: live test, {MODE} mode\n")
    say("**Who:** an operator, applications with many agents, and an outside data service.  ")
    say("**What:** while an application's agents are signing up, the operator removes the application or takes a permission away from it. Some agents get in just before, the others are refused. We compare what each agent was told with what the log and the counters say.  ")
    say("**Why:** the log is where the operator looks to learn who came in. Before this change it could say that an agent of a removed application came in although the agent had been turned away.  ")
    say(f"**How to run:** `uv run --no-project tests/refused-sign-up-leaves-nothing/live.py {MODE}`  ")
    say("**Expected:** the numbers agree exactly: one success for each agent that got in, one refusal for each agent turned away. Every row with an expected value PASS.  ")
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
    out = Path(os.environ.get("REFUSED_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()

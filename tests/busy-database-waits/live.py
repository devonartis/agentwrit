# /// script
# requires-python = ">=3.10"
# dependencies = ["cryptography"]
# ///
"""Live test: removing an app and canceling work while the broker is busy.

Usage (repo root; ./bin/broker and ./bin/awrit built):
    uv run --no-project tests/busy-database-waits/live.py container|binary

Starts its own broker (project row80busy, port 18180) and its own outside service
(port 18182), writes evidence/<mode>.md and stops what it started.
BUSY_BEFORE names a folder with the source from before the fix, with bin/broker built
in it. Then that version is run, without B5 and B6, and the file is before-<mode>.md.
BUSY_COPIES_ONLY=1 runs only B7, for a quick comparison between versions.
No token, key or secret is written.
"""
import base64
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
from collections import Counter
from http.client import HTTPConnection
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

MODE = sys.argv[1]
HERE = Path(__file__).parent
BEFORE = os.environ.get("BUSY_BEFORE")
PORT, SERVICE_PORT = (18181, 18183) if BEFORE else (18180, 18182)
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="busydb-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row80before" if BEFORE else "row80busy"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT, "-f", str(Path(BEFORE or ".") / "docker-compose.yml")]
ROUNDS, CROWD, MAX_TRIES = 5, 8, 100
TOKENS, COPIES = 200, 20
OUT, RESULTS, PROC = [], [], None


# ---- evidence -------------------------------------------------------------

def say(line=""):
    OUT.append(line)
    print(line, flush=True)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |")


def under(label, limit, seconds):
    ok = seconds < limit
    RESULTS.append(ok)
    say(f"| {label} | under {limit} s | {seconds:.3f} s | {'PASS' if ok else 'FAIL'} |")


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


# ---- the broker -----------------------------------------------------------

def call(url, body=None, headers=None, method="POST"):
    req = urllib.request.Request(url, method=method, data=None if body is None else json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json", **(headers or {})})
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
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
        PROC = subprocess.Popen([str(Path(BEFORE or ".") / "bin/broker")], env=env,
                                stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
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


class Lock:
    """Another program holding the database for writing: the broker cannot save."""

    def __init__(self):
        if MODE == "container":
            cid = subprocess.check_output([*COMPOSE, "ps", "-q", "broker"], env=ENV, text=True).strip()
            self.p = subprocess.Popen(["docker", "exec", "-i", cid, "sqlite3", "/data/data.db"],
                                      stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
            self.p.stdin.write("BEGIN IMMEDIATE;\n.shell echo locked\n")
            self.p.stdin.flush()
            if self.p.stdout.readline().strip() != "locked":
                raise SystemExit("could not lock the database")
        else:
            self.db = sqlite3.connect(WORK / "data.db", isolation_level=None)
            self.db.execute("BEGIN IMMEDIATE")

    def release(self):
        if MODE == "container":
            self.p.communicate("ROLLBACK;\n.quit\n", timeout=20)
        else:
            self.db.execute("ROLLBACK")
            self.db.close()


# ---- the outside service --------------------------------------------------

class Service(BaseHTTPRequestHandler):
    """A company's data service. It knows nothing about agents or apps: it asks the broker."""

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

def b64(raw):
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode()


def awrit(*args):
    """The operator's tool: exit code, output, error text, seconds."""
    began = time.monotonic()
    done = subprocess.run(["./bin/awrit", *args, "--json"], env=ENV, text=True, capture_output=True)
    return done.returncode, done.stdout, done.stderr, time.monotonic() - began


def until_done(*args):
    """The operator repeats a command until it works, or gives up. Returns tries, errors seen, seconds of the last try."""
    errors, tries, code = Counter(), 0, 1
    while tries < MAX_TRIES:
        code, _, err, took = awrit(*args)
        if code != 0 and "429" in err:  # the tool signs in each time, and sign-ins are limited
            time.sleep(1)
            continue
        tries += 1
        if code == 0:
            break
        found = re.search(r"\b(5\d\d|4\d\d)\b", err)
        errors[found.group(1) if found else "other"] += 1
        time.sleep(0.2)
    return tries if code == 0 else f"gave up after {tries}", errors, took


def app(name):
    code, out, err, _ = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*")
    if code != 0:
        raise SystemExit(f"could not register {name}: {err}")
    reg = json.loads(out)
    _, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    return {"id": reg["app_id"], "token": auth.get("access_token", "")}


class Agent:
    def __init__(self, owner, task):
        self.key, self.task = Ed25519PrivateKey.generate(), f"{task}-{RUN}"
        self.pub = self.key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
        self.conn = None
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 900, "orch_id": "ops",
                      "task_id": self.task}, {"Authorization": f"Bearer {owner['token']}"})
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        self.status, reg = call(BROKER + "/v1/register", {
            "launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"], "requested_scope": ["read:data:*"],
            "public_key": base64.b64encode(self.pub).decode(),
            "signature": base64.b64encode(self.key.sign(bytes.fromhex(ch["nonce"]))).decode()})
        self.id, self.token, self.handed = reg.get("agent_id", ""), reg.get("access_token", ""), ""

    def headers(self, method, url, token):
        """Any call an agent makes carries its token and a fresh signature made with its own key."""
        head = {"typ": "dpop+jwt", "alg": "EdDSA", "jwk": {"kty": "OKP", "crv": "Ed25519", "x": b64(self.pub)}}
        body = {"jti": secrets.token_hex(16), "htm": method, "htu": url, "iat": int(time.time()),
                "ath": b64(hashlib.sha256(token.encode()).digest())}
        signed = b64(json.dumps(head).encode()) + "." + b64(json.dumps(body).encode())
        return {"Authorization": f"DPoP {token}", "DPoP": signed + "." + b64(self.key.sign(signed.encode())),
                "Content-Type": "application/json"}

    def post(self, path, body=None):
        """Keeps one connection open, as a busy agent does."""
        if self.conn is None:
            self.conn = HTTPConnection("127.0.0.1", PORT, timeout=60)
        self.conn.request("POST", path, json.dumps(body) if body else None, self.headers("POST", BROKER + path, self.token))
        r = self.conn.getresponse()
        raw = r.read()
        return r.status, json.loads(raw) if raw else {}

    def served(self, token=None):
        token = token or self.token
        status, _ = call(SERVICE + "/data", None, self.headers("GET", SERVICE + "/data", token), "GET")
        return {200: "served", 401: "refused"}.get(status, f"HTTP {status}")

    def hand_on(self, to):
        status, body = self.post("/v1/delegate", {"delegate_to": to.id, "scope": ["read:data:*"], "ttl": 280})
        if status == 200:
            to.handed = body["access_token"]
        return status


class Copier:
    """An agent that sends the same renewal many times at once, each copy correctly signed."""

    def __init__(self, agent):
        self.agent, self.gate = agent, threading.Barrier(COPIES)
        self.conns = [HTTPConnection("127.0.0.1", PORT, timeout=60) for _ in range(COPIES)]

    def send(self, conn, headers):
        conn.request("POST", "/v1/token/renew", None, headers)
        r = conn.getresponse()
        body = json.loads(r.read())
        return r.status, body.get("detail", ""), body.get("access_token", "")

    def one_token(self):
        """Returns how many copies got a new token, and the answers of the others."""
        url = BROKER + "/v1/token/renew"
        signed = [self.agent.headers("POST", url, self.agent.token) for _ in range(COPIES)]
        got = [None] * COPIES

        def copy(i):
            self.gate.wait()
            got[i] = self.send(self.conns[i], signed[i])

        threads = [threading.Thread(target=copy, args=(i,)) for i in range(COPIES)]
        for t in threads:
            t.start()
        for t in threads:
            t.join()
        won = [token for status, _, token in got if status == 200]
        self.old = self.agent.token
        if won:
            self.agent.token = won[0]
        return len(won), Counter((status, detail) for status, detail, _ in got if status != 200)


class Crowd:
    """An app's agents renewing and handing access on without a pause."""

    def __init__(self, agents):
        self.agents, self.on, self.answers = agents, True, Counter()
        self.threads = [threading.Thread(target=self.work, args=(i,)) for i in range(len(agents))]
        self.began = time.monotonic()
        for t in self.threads:
            t.start()

    def work(self, i):
        me, peer = self.agents[i], self.agents[(i + 1) % len(self.agents)]
        while self.on:
            status, body = me.post("/v1/token/renew")
            self.answers[f"renew {status}"] += 1
            if status == 200:
                me.token = body["access_token"]
            if status == 401:
                return  # shut out: the app was removed
            self.answers[f"hand on {me.hand_on(peer)}"] += 1

    def stop(self):
        self.on = False
        for t in self.threads:
            t.join()
        self.rate = sum(self.answers.values()) / (time.monotonic() - self.began)
        return self.answers


class Watch:
    """Repeats one question all the time and keeps how long each answer took."""

    def __init__(self, ask, pause=0.01):
        self.ask, self.pause, self.on, self.took, self.bad = ask, pause, True, [], 0
        self.t = threading.Thread(target=self.run)
        self.t.start()

    def run(self):
        while self.on:
            began = time.monotonic()
            self.bad += not self.ask()
            self.took.append(time.monotonic() - began)
            time.sleep(self.pause)

    def stop(self):
        self.on = False
        self.t.join()
        self.took.sort()


def server_errors(answers):
    return sum(n for k, n in answers.items() if k.split()[-1].startswith("5"))


def tries_text(errors):
    return ", ".join(f"{n} x {code}" for code, n in sorted(errors.items())) or "none"


# ---- the stories ----------------------------------------------------------

def copies(idle_agent, busy_agent, crowd):
    table(f"B7 [ACCEPTANCE]: {COPIES} copies of one renewal at the same moment", "An agent, or someone who got hold of its key",
          "A renewal swaps an old token for a new one. If copies all got a new token, one permission would quietly become many.")
    for name, agent in (("idle", idle_agent), ("busy", busy_agent)):
        load = Crowd(crowd) if name == "busy" else None
        time.sleep(0.5)
        copier, more, none, refused = Copier(agent), 0, 0, Counter()
        for _ in range(TOKENS):
            won, others = copier.one_token()
            more += won > 1
            none += won == 0
            refused += others
        if load:
            load.stop()
        check(f"broker {name}: tokens renewed more than once, of {TOKENS}", 0, more)
        check(f"broker {name}: tokens where no copy worked", 0, none)
        plain = copier.send(copier.conns[0], agent.headers("POST", BROKER + "/v1/token/renew", copier.old))
        say(f"| broker {name}: what a canceled token is told | noted | {plain[0]} {plain[1]} | |")
        check(f"broker {name}: copies refused with exactly that answer", TOKENS * (COPIES - 1), refused[plain[:2]])
        time.sleep(1)
        _, out, _, _ = awrit("audit", "events", "--event-type", "token_revoked_access", "--agent-id", agent.id, "--limit", "1")
        check(f"broker {name}: audit entries for them, and one for the check above", TOKENS * (COPIES - 1) + 1, json.loads(out)["total"])


def stories():
    table("B1 [PRECONDITION]: everyone works first", "Operator, six apps and their agents, an outside service",
          "Nothing below means anything unless everyone really works first.")
    staying = app("staying")
    good, helper = Agent(staying, "good"), Agent(staying, "helper")
    crowd = [Agent(staying, f"crowd{i}") for i in range(CROWD)]
    copiers = [Agent(staying, f"copier{i}") for i in range(2)]
    if os.environ.get("BUSY_COPIES_ONLY"):
        check("agents signed up", CROWD + 4, sum(a.status == 200 for a in [good, helper, *crowd, *copiers]))
        return copies(*copiers, crowd)
    levels = ["token", "agent", "task", "chain"]
    victims = {(level, r): Agent(staying, f"{level}{r}") for r in range(ROUNDS) for level in levels}
    leaving = []
    for r in range(ROUNDS):
        owner = app(f"leaving{r}")
        leaving.append((owner, [Agent(owner, f"l{r}-{i}") for i in range(CROWD)]))
    everyone = [good, helper, *copiers, *crowd, *victims.values(), *(a for _, agents in leaving for a in agents)]
    check("agents signed up", len(everyone), sum(a.status == 200 for a in everyone))
    check("outside service serves them all", len(everyone), sum(a.served() == "served" for a in everyone))

    service = Watch(lambda: good.served() == "served")
    health = Watch(lambda: call(BROKER + "/v1/health", method="GET")[0] == 200, 0.05)
    auditor = Watch(lambda: awrit("audit", "events", "--limit", "1000", "--outcome", "success")[0] == 0, 0.8)

    table(f"B2 [ACCEPTANCE]: remove a busy app, {ROUNDS} rounds", "Operator; the app's agents, working nonstop",
          "An app is removed when it is no longer trusted. If it can hold off its own removal by being busy, we cannot shut it out.")
    slowest, rates, total = 0, [], Counter()
    for r, (owner, agents) in enumerate(leaving, 1):
        load = Crowd(agents)
        time.sleep(1)
        tries, errors, took = until_done("app", "remove", "--id", owner["id"])
        slowest = max(slowest, took)
        time.sleep(0.3)
        total += load.stop()
        rates.append(load.rate)
        check(f"round {r}: tries until the removal worked (errors: {tries_text(errors)})", 1, tries)
        tokens = [(a, t) for a in agents for t in (a.token, a.handed) if t]
        check(f"round {r}: outside service refuses all its agents and what they handed on", len(tokens),
              sum(a.served(t) == "refused" for a, t in tokens))
    check(f"requests by these agents that failed with a server error, of {sum(total.values())}", 0, server_errors(total))
    under("slowest removal that worked, sign-in included", 3, slowest)

    table(f"B3 [ACCEPTANCE]: cancel at every level, {ROUNDS} rounds", "Operator; other agents, working nonstop",
          "In an incident the operator has seconds, and each failed try is time the wrong agent is still inside.")
    load = Crowd(crowd)
    time.sleep(0.5)
    slowest = 0
    first = Counter()
    errors_seen = {level: Counter() for level in levels}
    refused = 0
    for (level, r), agent in victims.items():
        target = {"token": json.loads(base64.urlsafe_b64decode(agent.token.split(".")[1] + "=="))["jti"],
                  "agent": agent.id, "task": agent.task, "chain": agent.id}[level]
        tries, errors, took = until_done("revoke", "--level", level, "--target", target, *(("--app", staying["id"]) if level == "task" else ()))
        first[level] += tries == 1
        errors_seen[level] += errors
        slowest = max(slowest, took)
        refused += agent.served() == "refused"
    total = load.stop()
    rates.append(load.rate)
    for level in levels:
        check(f"level {level}: cancels that worked on the first try (errors: {tries_text(errors_seen[level])})", ROUNDS, first[level])
    check("outside service refuses every canceled agent", len(victims), refused)
    check(f"requests by the other agents that failed with a server error, of {sum(total.values())}", 0, server_errors(total))
    under("slowest cancel that worked, sign-in included", 3, slowest)

    for w in (service, health, auditor):
        w.stop()
    table("B4 [ACCEPTANCE]: nobody else notices", "Outside service, health monitor and an auditor, asking all the time during B2 and B3",
          "A fix that makes removal work by making everyone wait would only move the problem.")
    check(f"good agent wrongly refused, of {len(service.took)} requests", 0, service.bad)
    under(f"longest wait for the outside service (middle value {service.took[len(service.took) // 2] * 1000:.0f} ms)", 1, service.took[-1])
    check(f"health checks not answered, of {len(health.took)}", 0, health.bad)
    under("longest wait for the health check", 1, health.took[-1])
    if auditor.bad:
        say(f"\n{auditor.bad} of {len(auditor.took)} audit searches did not finish: the tool signs in each time, and sign-ins are limited to 5 a second.")
    else:
        say(f"\nAll {len(auditor.took)} audit searches worked.")
    say(f"\nLoad: {CROWD} agents, {min(rates):.0f} to {max(rates):.0f} requests a second.")
    copies(*copiers, crowd)
    if BEFORE:
        return

    stop()
    start(restart=True)
    table("B5 [ACCEPTANCE]: after a broker restart", "Outside service", "A cancel that is forgotten at the next restart is not a cancel.")
    gone = [(a, t) for _, agents in leaving for a in agents for t in (a.token, a.handed) if t]
    check("agents of removed apps, and what they handed on, refused", len(gone), sum(a.served(t) == "refused" for a, t in gone))
    check("canceled agents refused", len(victims), sum(a.served() == "refused" for a in victims.values()))
    check("the agent left alone", "served", good.served())

    table("B6 [ACCEPTANCE]: a cancel that really cannot be saved", "Operator, while another program holds the database",
          "The operator must hear quickly that it did not work, and nobody else may be held up meanwhile.")
    lock = Lock()
    service = Watch(lambda: good.served() == "served")
    code, _, err, took = awrit("revoke", "--level", "agent", "--target", helper.id)
    check("awrit fails and says 503, not saved", True, code != 0 and "503" in err and "not saved" in err)
    under("time until the operator hears it, sign-in included", 3, took)
    check("the agent is blocked anyway", "refused", helper.served())
    time.sleep(1)
    service.stop()
    check(f"good agent wrongly refused meanwhile, of {len(service.took)} requests", 0, service.bad)
    under("longest wait for the outside service meanwhile", 1, service.took[-1])
    lock.release()
    check("the database is free: the operator repeats it, tries", 1, until_done("revoke", "--level", "agent", "--target", helper.id)[0])
    for _ in range(40):
        state = call(BROKER + "/v1/health", method="GET")[1]
        if state["status"] == "ok":
            break
        time.sleep(0.25)
    check("audit entries still waiting to be saved", 0, state["audit_unsaved_events"])
    stop()
    start(restart=True)
    check("after another restart that agent is still", "refused", helper.served())


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Removing and canceling while the broker is busy: live test, {MODE} mode{', BEFORE the fix' if BEFORE else ''}\n")
    say("**Who:** an operator, six applications and their agents, and an outside data service.  ")
    say("**What:** the operator removes applications and cancels agents while other agents keep the broker as busy as they can.  ")
    say("**Why:** an application is removed when it is no longer trusted. If being busy makes the removal fail, it can keep itself inside.  ")
    say(f"**How to run:** `{'BUSY_BEFORE=<folder with the earlier version> ' if BEFORE else ''}uv run --no-project tests/busy-database-waits/live.py {MODE}`  ")
    if BEFORE:
        say("**Expected:** FAIL rows. This is the version before the fix, under the same load, to show what was wrong.  ")
    else:
        say("**Expected:** every removal and cancel works on the first try, nobody else waits long, and a cancel that cannot be saved says so quickly. Every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')}, " + ("version before the fix (develop, fb99981)." if BEFORE else f"at commit {commit}."))
    service = ThreadingHTTPServer(("127.0.0.1", SERVICE_PORT), Service)
    threading.Thread(target=service.serve_forever, daemon=True).start()
    try:
        start()
        stories()
    finally:
        stop()
        service.shutdown()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("BUSY_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{'before-' if BEFORE else ''}{MODE}.md").write_text("\n".join(OUT) + "\n")
    os._exit(0 if all(RESULTS) else 1)  # a failed run may leave a waiting thread behind


main()
